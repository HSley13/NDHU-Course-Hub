// Package config loads environment variables into a typed Config struct.
// It reads from .env in development and from real env vars in production.
package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application.
// Every field comes from an environment variable.
type Config struct {
	Port        string
	Env         string // "development" or "production"
	DB          DatabaseConfig
	JWTSecret   string
	JWTExpiry   time.Duration
	FrontendURL string
	UploadDir   string // where uploaded photos and videos are stored
}

// DatabaseConfig holds PostgreSQL connection details.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// DSN builds a PostgreSQL connection string from the config fields.
// Example output: "postgres://postgres:postgres@localhost:5432/ndhu_student_hub?sslmode=disable"
func (db DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		db.User, db.Password, db.Host, db.Port, db.Name, db.SSLMode,
	)
}

// DefaultJWTSecret is the development fallback. main refuses to start
// with it when ENV=production.
const DefaultJWTSecret = "dev-secret-change-me"

// Load reads environment variables and returns a filled Config.
// In development it loads from .env first; missing vars fall back to defaults.
func Load() (*Config, error) {
	// Attempt to load .env — ignore error if file doesn't exist (production)
	_ = godotenv.Load()

	jwtExpiry, err := time.ParseDuration(getEnv("JWT_EXPIRY", "24h"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRY: %w", err)
	}

	return &Config{
		Port: getEnv("PORT", "8080"),
		Env:  getEnv("ENV", "development"),
		DB: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "ndhu_student_hub"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWTSecret:   getEnv("JWT_SECRET", DefaultJWTSecret),
		JWTExpiry:   jwtExpiry,
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"),
		UploadDir:   getEnv("UPLOAD_DIR", "uploads"),
	}, nil
}

// getEnv returns the env var value, or fallback if unset/empty.
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
