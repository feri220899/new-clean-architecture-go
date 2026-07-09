package database

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/newapp/backend/internal/config"
)

// DB membungkus *sql.DB beserta nama driver aktif sehingga kode repository bisa
// bekerja lintas PostgreSQL & MySQL. Query ditulis dengan placeholder '?' lalu
// diterjemahkan lewat Rebind sesuai driver.
type DB struct {
	*sql.DB
	driver string
}

// New membuat koneksi database sesuai cfg.Database.Driver ("postgres" | "mysql")
// dan memastikan koneksi hidup lewat Ping sebelum dikembalikan.
func New(cfg *config.Config) (*DB, error) {
	driver := strings.ToLower(cfg.Database.Driver)

	var driverName, dsn string
	switch driver {
	case "postgres":
		driverName = "pgx"
		dsn = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=%s",
			cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name, cfg.Database.SSLMode,
		)
	case "mysql":
		driverName = "mysql"
		dsn = fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?parseTime=true",
			cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name,
		)
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER %q (gunakan \"postgres\" atau \"mysql\")", cfg.Database.Driver)
	}

	sqlDB, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", driver, err)
	}
	if err := sqlDB.PingContext(context.Background()); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("failed to ping %s: %w", driver, err)
	}
	return &DB{DB: sqlDB, driver: driver}, nil
}

// Rebind menerjemahkan placeholder '?' ke gaya driver aktif. MySQL memakai '?'
// apa adanya; PostgreSQL diubah menjadi $1, $2, ... sesuai urutan.
func (db *DB) Rebind(query string) string {
	if db.driver != "postgres" {
		return query
	}
	var b strings.Builder
	n := 0
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}
