package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config menampung seluruh konfigurasi aplikasi yang dibaca dari environment,
// dikelompokkan per domain (App, Database, Redis, JWT, CORS).
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	CORS     CORSConfig
}

// AppConfig konfigurasi umum aplikasi.
type AppConfig struct {
	Env  string
	Port string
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

	return &Config{
		App: AppConfig{
			Env:  getEnv("APP_ENV", "development"),
			Port: getEnv("APP_PORT", "8080"),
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
