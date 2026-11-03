// Package config reads the API configuration from the environment.
package config

import (
	"os"
	"strconv"
	"strings"
)

// Config is the process configuration. CORS values are already split and
// trimmed lists, with defaults applied.
type Config struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
	DatabaseURL    string
	DBMaxOpenConns int
}

// Load reads .env (if present) and the environment, applying defaults.
func Load() Config {
	loadEnv()
	return Config{
		AllowedOrigins: list(env("ALLOWED_ORIGIN", "*")),
		AllowedMethods: list(env("ALLOWED_METHODS", "GET, POST, OPTIONS")),
		AllowedHeaders: list(env("ALLOWED_HEADERS", "Content-Type, Authorization")),
		DatabaseURL:    env("DATABASE_URL", "file:sports.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"),
		DBMaxOpenConns: envInt("DB_MAX_OPEN_CONNS", 1),
	}
}

// env returns key's value, or fallback when unset or empty.
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// envInt returns key's value as an int, or fallback when unset or invalid.
func envInt(key string, fallback int) int {
	v, err := strconv.Atoi(env(key, ""))
	if err != nil || v < 0 {
		return fallback
	}
	return v
}

// list splits a comma-separated value, dropping blanks.
func list(value string) []string {
	items := strings.Split(value, ",")
	out := items[:0]
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}
