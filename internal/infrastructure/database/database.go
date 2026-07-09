package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-sql-driver/mysql"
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
		// DSN dibangun via net/url agar user/password ber-karakter khusus
		// (@ / % # :) ter-escape dengan benar, bukan merusak URL.
		u := url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(cfg.Database.User, cfg.Database.Password),
			Host:     net.JoinHostPort(cfg.Database.Host, cfg.Database.Port),
			Path:     "/" + cfg.Database.Name,
			RawQuery: url.Values{"sslmode": {cfg.Database.SSLMode}}.Encode(),
		}
		dsn = u.String()
	case "mysql":
		driverName = "mysql"
		// DSN dirakit lewat mysql.Config.FormatDSN agar kredensial ber-karakter
		// khusus ter-escape sesuai aturan driver.
		mc := mysql.NewConfig()
		mc.User = cfg.Database.User
		mc.Passwd = cfg.Database.Password
		mc.Net = "tcp"
		mc.Addr = net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
		mc.DBName = cfg.Database.Name
		mc.ParseTime = true
		dsn = mc.FormatDSN()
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
