// Package config reads the API configuration from the environment.
package config

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

// MinJWTSecretLength is the shortest accepted signing secret. HS256 keys
// shorter than 256 bits weaken the signature.
const MinJWTSecretLength = 32

// Config is the process configuration. CORS values are already split and
// trimmed lists, with defaults applied. The tags are read by caarlos0/env.
type Config struct {
	AllowedOrigins []string `env:"ALLOWED_ORIGIN" envDefault:"*"`
	AllowedMethods []string `env:"ALLOWED_METHODS" envDefault:"GET, POST, PATCH, DELETE, OPTIONS"`
	AllowedHeaders []string `env:"ALLOWED_HEADERS" envDefault:"Content-Type, Authorization"`
	// TrustedProxies lists the IPs and CIDRs whose forwarding headers may set
	// the client address. Empty means the direct peer is used.
	TrustedProxies []string `env:"TRUSTED_PROXIES"`
	DatabaseURL    string   `env:"DATABASE_URL" envDefault:"file:sports.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"`
	DBMaxOpenConns int      `env:"DB_MAX_OPEN_CONNS" envDefault:"1"`
	// JWTSecret signs access tokens. The default is for local development only:
	// set a random secret of at least 32 bytes in every deployed environment.
	JWTSecret string        `env:"JWT_SECRET" envDefault:"dev-only-insecure-secret-change-me"`
	JWTIssuer string        `env:"JWT_ISSUER" envDefault:"sports-api"`
	JWTTTL    time.Duration `env:"JWT_TTL" envDefault:"1h"`
	// RefreshTTL is the lifetime of a refresh token, which is also the maximum
	// age of a login session.
	RefreshTTL time.Duration `env:"REFRESH_TTL" envDefault:"720h"`
	// Rate limiting for the auth endpoints: requests allowed per key and
	// window. The window uses Go duration syntax, for example 1m.
	RateLimitRequests int           `env:"RATE_LIMIT_REQUESTS" envDefault:"10"`
	RateLimitWindow   time.Duration `env:"RATE_LIMIT_WINDOW" envDefault:"1m"`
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
	if len(cfg.JWTSecret) < MinJWTSecretLength {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least %d bytes, got %d", MinJWTSecretLength, len(cfg.JWTSecret))
	}
	if strings.TrimSpace(cfg.JWTIssuer) == "" {
		return Config{}, fmt.Errorf("JWT_ISSUER must not be empty")
	}
	if cfg.JWTTTL <= 0 {
		return Config{}, fmt.Errorf("JWT_TTL must be positive, got %s", cfg.JWTTTL)
	}
	if cfg.RefreshTTL <= 0 {
		return Config{}, fmt.Errorf("REFRESH_TTL must be positive, got %s", cfg.RefreshTTL)
	}
	if cfg.RateLimitRequests <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_REQUESTS must be positive, got %d", cfg.RateLimitRequests)
	}
	if cfg.RateLimitWindow <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_WINDOW must be positive, got %s", cfg.RateLimitWindow)
	}

	cfg.AllowedOrigins = trimList(cfg.AllowedOrigins)
	cfg.AllowedMethods = trimList(cfg.AllowedMethods)
	cfg.AllowedHeaders = trimList(cfg.AllowedHeaders)
	cfg.TrustedProxies = trimList(cfg.TrustedProxies)

	for _, proxy := range cfg.TrustedProxies {
		if net.ParseIP(proxy) != nil {
			continue
		}
		if _, _, err := net.ParseCIDR(proxy); err != nil {
			return Config{}, fmt.Errorf("TRUSTED_PROXIES entry %q is not an IP address or CIDR", proxy)
		}
	}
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
