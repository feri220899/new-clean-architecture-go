package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config menampung seluruh konfigurasi aplikasi yang dibaca dari environment,
// dikelompokkan per domain (App, Database, Redis, JWT, CORS).
type Config struct {
	App        AppConfig
	Database   DatabaseConfig
	ClickHouse ClickHouseConfig
	Redis      RedisConfig
	JWT        JWTConfig
	CORS       CORSConfig
}

// AppConfig konfigurasi umum aplikasi.
type AppConfig struct {
	Name string
	Env  string
	Port string
	// RateLimitPerMinute maksimal request per menit per IP; 0 = limiter dimatikan.
	RateLimitPerMinute int
}

// DatabaseConfig konfigurasi koneksi database (PostgreSQL atau MySQL).
type DatabaseConfig struct {
	Driver   string // "postgres" atau "mysql"
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// ClickHouseConfig konfigurasi koneksi ClickHouse (dipakai sebagai read store).
// Kosongkan CH_HOST untuk menonaktifkan — baca akan jatuh balik ke SQL.
type ClickHouseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// Enabled true bila host ClickHouse dikonfigurasi.
func (c ClickHouseConfig) Enabled() bool { return c.Host != "" }

// RedisConfig konfigurasi koneksi Redis.
type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

// JWTConfig konfigurasi token JWT.
type JWTConfig struct {
	Secret        string
	AccessMinutes int
}

// CORSConfig konfigurasi CORS.
type CORSConfig struct {
	Origins string
}

// Load membaca konfigurasi dari file .env (development) atau environment
// variables (production). Nilai fallback disediakan agar aplikasi tetap bisa
// jalan di lingkungan lokal tanpa .env.

func Load() *Config {
	_ = godotenv.Load()

	accessTTL, _ := strconv.Atoi(getEnv("JWT_ACCESS_MINUTES", "60"))
	rateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT_PER_MINUTE", "300"))

	return &Config{
		App: AppConfig{
			Name:               getEnv("APP_NAME", "new-clean-architecture"),
			Env:                getEnv("APP_ENV", "development"),
			Port:               getEnv("APP_PORT", "8080"),
			RateLimitPerMinute: rateLimit,
		},
		Database: DatabaseConfig{
			Driver:   getEnv("DB_DRIVER", "postgres"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "app"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "app_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		ClickHouse: ClickHouseConfig{
			Host:     getEnv("CH_HOST", ""),
			Port:     getEnv("CH_PORT", "9000"),
			User:     getEnv("CH_USER", "default"),
			Password: getEnv("CH_PASSWORD", ""),
			Name:     getEnv("CH_NAME", "default"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
		},
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", "secret"),
			AccessMinutes: accessTTL,
		},
		CORS: CORSConfig{
			Origins: getEnv("CORS_ORIGINS", "*"),
		},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
