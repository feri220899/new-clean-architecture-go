package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/newapp/backend/internal/config"
)

// dialect menampung perbedaan antar driver database (nama driver database/sql,
// bentuk DSN, placeholder parameter, dan DDL tabel pencatat migration).
type dialect struct {
	driverName         string
	dsn                func(cfg *config.Config) string
	placeholder        string // "$1" untuk postgres, "?" untuk mysql
	migrationsTableDDL string
}

var dialects = map[string]dialect{
	"postgres": {
		driverName:  "pgx",
		placeholder: "$1",
		dsn: func(cfg *config.Config) string {
			// DSN dibangun via net/url agar user/password ber-karakter khusus
			// (@ / % # :) ter-escape dengan benar, bukan merusak URL.
			u := url.URL{
				Scheme:   "postgres",
				User:     url.UserPassword(cfg.Database.User, cfg.Database.Password),
				Host:     net.JoinHostPort(cfg.Database.Host, cfg.Database.Port),
				Path:     "/" + cfg.Database.Name,
				RawQuery: url.Values{"sslmode": {cfg.Database.SSLMode}}.Encode(),
			}
			return u.String()
		},
		migrationsTableDDL: `
			CREATE TABLE IF NOT EXISTS schema_migrations (
				version    VARCHAR(255) PRIMARY KEY,
				applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
			)`,
	},
	"mysql": {
		driverName:  "mysql",
		placeholder: "?",
		dsn: func(cfg *config.Config) string {
			// DSN dirakit lewat mysql.Config.FormatDSN agar kredensial ber-karakter
			// khusus ter-escape sesuai aturan driver. MultiStatements=true agar satu
			// file .sql berisi banyak statement bisa dieksekusi sekaligus;
			// ParseTime=true agar kolom DATETIME ter-scan rapi.
			mc := mysql.NewConfig()
			mc.User = cfg.Database.User
			mc.Passwd = cfg.Database.Password
			mc.Net = "tcp"
			mc.Addr = net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
			mc.DBName = cfg.Database.Name
			mc.ParseTime = true
			mc.MultiStatements = true
			return mc.FormatDSN()
		},
		migrationsTableDDL: `
			CREATE TABLE IF NOT EXISTS schema_migrations (
				version    VARCHAR(255) PRIMARY KEY,
				applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
			)`,
	},
}

func main() {
	cfg := config.Load()
	direction := "up"
	if len(os.Args) > 1 {
		direction = strings.ToLower(os.Args[1])
	}

	switch direction {
	case "help", "-h", "--help":
		printUsage(os.Stdout, strings.ToLower(cfg.Database.Driver))
		return
	case "up", "down":
		// ok
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", direction)
		printUsage(os.Stderr, strings.ToLower(cfg.Database.Driver))
		os.Exit(1)
	}

	dia, ok := dialects[strings.ToLower(cfg.Database.Driver)]
	if !ok {
		fatalf("unsupported DB_DRIVER %q (gunakan \"postgres\" atau \"mysql\")", cfg.Database.Driver)
	}

	ctx := context.Background()

	db, err := sql.Open(dia.driverName, dia.dsn(cfg))
	if err != nil {
		fatalf("failed to open %s: %v", cfg.Database.Driver, err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		fatalf("failed to ping %s: %v", cfg.Database.Driver, err)
	}

	if _, err := db.ExecContext(ctx, dia.migrationsTableDDL); err != nil {
		fatalf("failed to prepare migrations table: %v", err)
	}

	dir := filepath.Join("migrations", strings.ToLower(cfg.Database.Driver))
	fmt.Printf("driver=%s dir=%s\n", cfg.Database.Driver, dir)

	if direction == "up" {
		if err := migrateUp(ctx, db, dia, dir); err != nil {
			fatalf("migrate up failed: %v", err)
		}
		return
	}
	if err := migrateDown(ctx, db, dia, dir); err != nil {
		fatalf("migrate down failed: %v", err)
	}
}

// migrateUp menjalankan seluruh file *.up.sql yang belum tercatat, urut versi.
func migrateUp(ctx context.Context, db *sql.DB, dia dialect, dir string) error {
	versions, err := listVersions(dir, "up")
	if err != nil {
		return err
	}
	applied, err := appliedVersions(ctx, db)
	if err != nil {
		return err
	}

	ran := 0
	for _, v := range versions {
		if applied[v.version] {
			continue
		}
		sqlBytes, err := os.ReadFile(v.path)
		if err != nil {
			return fmt.Errorf("read %s: %w", v.path, err)
		}
		if err := runInTx(ctx, db, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(sqlBytes)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES ("+dia.placeholder+")", v.version)
			return err
		}); err != nil {
			return fmt.Errorf("apply %s: %w", v.version, err)
		}
		fmt.Printf("✔ applied %s\n", v.version)
		ran++
	}

	if ran == 0 {
		fmt.Println("nothing to migrate, database up to date")
	} else {
		fmt.Printf("done, %d migration(s) applied\n", ran)
	}
	return nil
}

// migrateDown me-rollback satu versi terakhir yang tercatat.
func migrateDown(ctx context.Context, db *sql.DB, dia dialect, dir string) error {
	versions, err := listVersions(dir, "down")
	if err != nil {
		return err
	}
	applied, err := appliedVersions(ctx, db)
	if err != nil {
		return err
	}

	for i := len(versions) - 1; i >= 0; i-- {
		v := versions[i]
		if !applied[v.version] {
			continue
		}
		sqlBytes, err := os.ReadFile(v.path)
		if err != nil {
			return fmt.Errorf("read %s: %w", v.path, err)
		}
		if err := runInTx(ctx, db, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(sqlBytes)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version = "+dia.placeholder, v.version)
			return err
		}); err != nil {
			return fmt.Errorf("rollback %s: %w", v.version, err)
		}
		fmt.Printf("✔ rolled back %s\n", v.version)
		return nil
	}

	fmt.Println("nothing to rollback")
	return nil
}

type migrationFile struct {
	version string
	path    string
}

// listVersions mengumpulkan file migration dengan suffix .<direction>.sql di dir,
// diurutkan berdasarkan nama file (prefix nomor menentukan urutan).
func listVersions(dir, direction string) ([]migrationFile, error) {
	suffix := "." + direction + ".sql"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations dir %s: %w", dir, err)
	}

	var files []migrationFile
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), suffix) {
			continue
		}
		files = append(files, migrationFile{
			version: strings.TrimSuffix(e.Name(), suffix),
			path:    filepath.Join(dir, e.Name()),
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].version < files[j].version
	})
	return files, nil
}

// appliedVersions membaca daftar versi yang sudah tercatat di schema_migrations.
func appliedVersions(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

// runInTx menjalankan fn dalam satu transaksi, commit bila sukses.
// Catatan: pada MySQL, statement DDL memicu implicit commit sehingga rollback
// DDL tidak dijamin — ini keterbatasan MySQL, bukan bug tool.
func runInTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// printUsage menampilkan bantuan penggunaan tool migration.
func printUsage(w *os.File, driver string) {
	fmt.Fprintf(w, `Migration runner — mendukung PostgreSQL & MySQL (pilih via DB_DRIVER di .env)

Usage:
  go run ./cmd/migration [command]

Commands:
  up             Jalankan semua migration yang belum diterapkan (default)
  down           Rollback satu migration terakhir yang tercatat
  help, -h       Tampilkan bantuan ini

Environment (.env):
  DB_DRIVER      "postgres" (default) atau "mysql"  (aktif: %q)

File SQL dibaca dari migrations/<driver>/, mis. migrations/%s/000001_init.up.sql
`, driver, driver)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
