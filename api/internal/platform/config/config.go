// Package config reads the API configuration from the environment.
package config

import (
	"fmt"
	"strings"

	"github.com/caarlos0/env/v11"
)

// Config is the process configuration. CORS values are already split and
// trimmed lists, with defaults applied. The tags are read by caarlos0/env.
type Config struct {
	AllowedOrigins []string `env:"ALLOWED_ORIGIN" envDefault:"*"`
	AllowedMethods []string `env:"ALLOWED_METHODS" envDefault:"GET, POST, PATCH, DELETE, OPTIONS"`
	AllowedHeaders []string `env:"ALLOWED_HEADERS" envDefault:"Content-Type, Authorization"`
	DatabaseURL    string   `env:"DATABASE_URL" envDefault:"file:sports.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"`
	DBMaxOpenConns int      `env:"DB_MAX_OPEN_CONNS" envDefault:"1"`
}

// Load reads .env (if present) and the environment, applying defaults. It
// reports an error when a value does not match its field type, so a
// misconfiguration stops the process at startup instead of silently falling
// back to a default.
func Load() (Config, error) {
	loadEnv()

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}
	if cfg.DBMaxOpenConns < 0 {
		return Config{}, fmt.Errorf("DB_MAX_OPEN_CONNS must not be negative, got %d", cfg.DBMaxOpenConns)
	}

	cfg.AllowedOrigins = trimList(cfg.AllowedOrigins)
	cfg.AllowedMethods = trimList(cfg.AllowedMethods)
	cfg.AllowedHeaders = trimList(cfg.AllowedHeaders)
	return cfg, nil
}

// trimList trims each item and drops blanks, so comma-separated values may use
// spaces after the separator or a trailing separator.
func trimList(items []string) []string {
	out := items[:0]
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}
