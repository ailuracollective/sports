package config

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("ALLOWED_ORIGIN", "https://example.com, https://other.example")
	t.Setenv("ALLOWED_METHODS", "")
	t.Setenv("ALLOWED_HEADERS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := len(cfg.AllowedOrigins), 2; got != want {
		t.Fatalf("AllowedOrigins len = %d, want %d", got, want)
	}
	if got := cfg.AllowedOrigins[1]; got != "https://other.example" {
		t.Errorf("AllowedOrigins[1] = %q, want trimmed value", got)
	}
	if got, want := cfg.AllowedMethods, []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"}; !slices.Equal(got, want) {
		t.Errorf("AllowedMethods = %v, want %v", got, want)
	}
	if got, want := cfg.AllowedHeaders, []string{"Content-Type", "Authorization", "Idempotency-Key"}; !slices.Equal(got, want) {
		t.Errorf("AllowedHeaders = %v, want %v", got, want)
	}
	if cfg.DatabaseURL == "" {
		t.Error("DatabaseURL is empty, want a default DSN")
	}
	if got := cfg.DBMaxOpenConns; got != 1 {
		t.Errorf("DBMaxOpenConns = %d, want 1", got)
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("TrustedProxies = %v, want empty by default", cfg.TrustedProxies)
	}
	if got := cfg.LogLevel; got != "info" {
		t.Errorf("LogLevel = %q, want %q", got, "info")
	}
	if got := cfg.LogFormat; got != "json" {
		t.Errorf("LogFormat = %q, want %q", got, "json")
	}
	if got := cfg.LogColor; got != "auto" {
		t.Errorf("LogColor = %q, want %q", got, "auto")
	}
	if got := cfg.CacheHost; got != "localhost" {
		t.Errorf("CacheHost = %q, want %q", got, "localhost")
	}
	if got := cfg.CachePort; got != 6379 {
		t.Errorf("CachePort = %d, want 6379", got)
	}
	if got := cfg.CacheNamespace; got != "sports" {
		t.Errorf("CacheNamespace = %q, want %q", got, "sports")
	}
	if got := cfg.CacheDefaultTTL; got != 5*time.Minute {
		t.Errorf("CacheDefaultTTL = %s, want %s", got, 5*time.Minute)
	}
	if got := cfg.CacheTimeout; got != 500*time.Millisecond {
		t.Errorf("CacheTimeout = %s, want %s", got, 500*time.Millisecond)
	}
	if got := cfg.CacheDialTimeout; got != 2*time.Second {
		t.Errorf("CacheDialTimeout = %s, want %s", got, 2*time.Second)
	}
	if !cfg.CacheFailOpen {
		t.Error("CacheFailOpen = false, want true by default")
	}
}

func TestLoadLogSettings(t *testing.T) {
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "console")
	t.Setenv("LOG_COLOR", "always")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := cfg.LogLevel; got != "debug" {
		t.Errorf("LogLevel = %q, want %q", got, "debug")
	}
	if got := cfg.LogFormat; got != "console" {
		t.Errorf("LogFormat = %q, want %q", got, "console")
	}
	if got := cfg.LogColor; got != "always" {
		t.Errorf("LogColor = %q, want %q", got, "always")
	}
}

func TestLoadTrustedProxies(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 192.168.1.1, 2001:db8::/32")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := []string{"10.0.0.0/8", "192.168.1.1", "2001:db8::/32"}
	if !slices.Equal(cfg.TrustedProxies, want) {
		t.Errorf("TrustedProxies = %v, want %v", cfg.TrustedProxies, want)
	}
}

func TestLoadDBMaxOpenConns(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "8")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := cfg.DBMaxOpenConns; got != 8 {
		t.Errorf("DBMaxOpenConns = %d, want 8", got)
	}
}

func TestLoadInvalidDBMaxOpenConns(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "many")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want an error for a non-numeric pool size")
	}
}

func TestLoadNegativeDBMaxOpenConns(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "-1")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want an error for a negative pool size")
	}
}

func TestLoadJWTSettings(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("s", MinJWTSecretLength))
	t.Setenv("JWT_ISSUER", "sports-test")
	t.Setenv("JWT_TTL", "15m")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.JWTSecret, strings.Repeat("s", MinJWTSecretLength); got != want {
		t.Errorf("JWTSecret = %q, want %q", got, want)
	}
	if got, want := cfg.JWTIssuer, "sports-test"; got != want {
		t.Errorf("JWTIssuer = %q, want %q", got, want)
	}
	if got, want := cfg.JWTTTL, 15*time.Minute; got != want {
		t.Errorf("JWTTTL = %s, want %s", got, want)
	}
}

func TestLoadJWTDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(cfg.JWTSecret) < MinJWTSecretLength {
		t.Errorf("JWTSecret length = %d, want at least %d", len(cfg.JWTSecret), MinJWTSecretLength)
	}
	if got, want := cfg.JWTIssuer, "sports-api"; got != want {
		t.Errorf("JWTIssuer = %q, want %q", got, want)
	}
	if got, want := cfg.JWTTTL, time.Hour; got != want {
		t.Errorf("JWTTTL = %s, want %s", got, want)
	}
	if got, want := cfg.RefreshTTL, 720*time.Hour; got != want {
		t.Errorf("RefreshTTL = %s, want %s", got, want)
	}
}

func TestLoadRefreshTTL(t *testing.T) {
	t.Setenv("REFRESH_TTL", "48h")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := cfg.RefreshTTL, 48*time.Hour; got != want {
		t.Errorf("RefreshTTL = %s, want %s", got, want)
	}
}

func TestLoadRateLimitSettings(t *testing.T) {
	t.Setenv("RATE_LIMIT_REQUESTS", "3")
	t.Setenv("RATE_LIMIT_WINDOW", "30s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.RateLimitRequests, 3; got != want {
		t.Errorf("RateLimitRequests = %d, want %d", got, want)
	}
	if got, want := cfg.RateLimitWindow, 30*time.Second; got != want {
		t.Errorf("RateLimitWindow = %s, want %s", got, want)
	}
}

func TestLoadRateLimitDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.RateLimitRequests, 10; got != want {
		t.Errorf("RateLimitRequests = %d, want %d", got, want)
	}
	if got, want := cfg.RateLimitWindow, time.Minute; got != want {
		t.Errorf("RateLimitWindow = %s, want %s", got, want)
	}
}

func TestLoadRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{name: "short secret", env: map[string]string{"JWT_SECRET": "too-short"}},
		{name: "empty issuer", env: map[string]string{"JWT_ISSUER": " "}},
		{name: "invalid TTL", env: map[string]string{"JWT_TTL": "soon"}},
		{name: "negative TTL", env: map[string]string{"JWT_TTL": "-1h"}},
		{name: "invalid refresh TTL", env: map[string]string{"REFRESH_TTL": "soon"}},
		{name: "zero refresh TTL", env: map[string]string{"REFRESH_TTL": "0s"}},
		{name: "zero rate limit", env: map[string]string{"RATE_LIMIT_REQUESTS": "0"}},
		{name: "negative rate limit", env: map[string]string{"RATE_LIMIT_REQUESTS": "-1"}},
		{name: "invalid rate limit window", env: map[string]string{"RATE_LIMIT_WINDOW": "soon"}},
		{name: "zero rate limit window", env: map[string]string{"RATE_LIMIT_WINDOW": "0s"}},
		{name: "invalid trusted proxy", env: map[string]string{"TRUSTED_PROXIES": "not-a-proxy"}},
		{name: "zero idempotency lease", env: map[string]string{"IDEMPOTENCY_LEASE_TTL": "0s"}},
		{name: "negative idempotency lease", env: map[string]string{"IDEMPOTENCY_LEASE_TTL": "-1s"}},
		{name: "invalid idempotency retention", env: map[string]string{"IDEMPOTENCY_RETENTION_TTL": "soon"}},
		{name: "zero idempotency retention", env: map[string]string{"IDEMPOTENCY_RETENTION_TTL": "0s"}},
		{name: "zero idempotency request limit", env: map[string]string{"IDEMPOTENCY_MAX_REQUEST_BODY_BYTES": "0"}},
		{name: "negative idempotency request limit", env: map[string]string{"IDEMPOTENCY_MAX_REQUEST_BODY_BYTES": "-1"}},
		{name: "zero idempotency response limit", env: map[string]string{"IDEMPOTENCY_MAX_RESPONSE_BODY_BYTES": "0"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			if _, err := Load(); err == nil {
				t.Fatal("Load() error = nil, want an error")
			}
		})
	}
}
