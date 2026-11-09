package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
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

func TestLoadIdempotencySettings(t *testing.T) {
	t.Setenv("IDEMPOTENCY_LEASE_TTL", "45s")
	t.Setenv("IDEMPOTENCY_RETENTION_TTL", "2h")
	t.Setenv("IDEMPOTENCY_MAX_REQUEST_BODY_BYTES", "2048")
	t.Setenv("IDEMPOTENCY_MAX_RESPONSE_BODY_BYTES", "1024")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.IdempotencyLeaseTTL, 45*time.Second; got != want {
		t.Errorf("IdempotencyLeaseTTL = %s, want %s", got, want)
	}
	if got, want := cfg.IdempotencyRetentionTTL, 2*time.Hour; got != want {
		t.Errorf("IdempotencyRetentionTTL = %s, want %s", got, want)
	}
	if got, want := cfg.IdempotencyMaxRequestBodyBytes, 2048; got != want {
		t.Errorf("IdempotencyMaxRequestBodyBytes = %d, want %d", got, want)
	}
	if got, want := cfg.IdempotencyMaxResponseBodyBytes, 1024; got != want {
		t.Errorf("IdempotencyMaxResponseBodyBytes = %d, want %d", got, want)
	}
}

func TestLoadIdempotencyDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// The environment defaults mirror the service constants so an omitted
	// variable never changes the documented behavior.
	if got, want := cfg.IdempotencyLeaseTTL, idempotency.DefaultLeaseTTL; got != want {
		t.Errorf("IdempotencyLeaseTTL = %s, want the service default %s", got, want)
	}
	if got, want := cfg.IdempotencyRetentionTTL, idempotency.DefaultRetentionTTL; got != want {
		t.Errorf("IdempotencyRetentionTTL = %s, want the service default %s", got, want)
	}
	if got, want := cfg.IdempotencyMaxRequestBodyBytes, idempotency.DefaultMaxRequestBodyBytes; got != want {
		t.Errorf("IdempotencyMaxRequestBodyBytes = %d, want the service default %d", got, want)
	}
	if got, want := cfg.IdempotencyMaxResponseBodyBytes, idempotency.DefaultMaxResponseBodyBytes; got != want {
		t.Errorf("IdempotencyMaxResponseBodyBytes = %d, want the service default %d", got, want)
	}
}

func TestLoadPasswordResetDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.PasswordResetTTL, 30*time.Minute; got != want {
		t.Errorf("PasswordResetTTL = %s, want %s", got, want)
	}
	if got, want := cfg.WebURL, "http://localhost:3000"; got != want {
		t.Errorf("WebURL = %q, want %q", got, want)
	}
	if cfg.SMTPHost != "" {
		t.Errorf("SMTPHost = %q, want empty so development needs no SMTP server", cfg.SMTPHost)
	}
	if got, want := cfg.SMTPPort, 587; got != want {
		t.Errorf("SMTPPort = %d, want %d", got, want)
	}
	if !cfg.SMTPTLS {
		t.Error("SMTPTLS = false, want STARTTLS required by default")
	}
}

func TestLoadSMTP(t *testing.T) {
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "2525")
	t.Setenv("SMTP_USERNAME", "mailer")
	t.Setenv("SMTP_PASSWORD", "secret")
	t.Setenv("MAIL_FROM", "Sports <no-reply@example.com>")
	t.Setenv("SMTP_TLS", "false")
	t.Setenv("WEB_URL", "https://sports.example/")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.SMTPHost, "smtp.example.com"; got != want {
		t.Errorf("SMTPHost = %q, want %q", got, want)
	}
	if got, want := cfg.SMTPPort, 2525; got != want {
		t.Errorf("SMTPPort = %d, want %d", got, want)
	}
	if got, want := cfg.MailFrom, "Sports <no-reply@example.com>"; got != want {
		t.Errorf("MailFrom = %q, want %q", got, want)
	}
	if cfg.SMTPTLS {
		t.Error("SMTPTLS = true, want the configured false")
	}
	if got, want := cfg.WebURL, "https://sports.example/"; got != want {
		t.Errorf("WebURL = %q, want %q", got, want)
	}
}

func TestLoadRejectsInvalidPasswordResetSettings(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{name: "invalid reset TTL", env: map[string]string{"PASSWORD_RESET_TTL": "soon"}},
		{name: "zero reset TTL", env: map[string]string{"PASSWORD_RESET_TTL": "0s"}},
		{name: "empty web URL", env: map[string]string{"WEB_URL": " "}},
		{name: "invalid SMTP port", env: map[string]string{"SMTP_HOST": "smtp.example.com", "SMTP_PORT": "0"}},
		{name: "invalid MAIL_FROM", env: map[string]string{"SMTP_HOST": "smtp.example.com", "MAIL_FROM": "nope"}},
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

func TestLoadCacheSettings(t *testing.T) {
	t.Setenv("CACHE_HOST", " valkey.internal ")
	t.Setenv("CACHE_PORT", "6380")
	t.Setenv("CACHE_PASSWORD", "secret")
	t.Setenv("CACHE_DB", "3")
	t.Setenv("CACHE_NAMESPACE", " sports-staging ")
	t.Setenv("CACHE_DEFAULT_TTL", "90s")
	t.Setenv("CACHE_TIMEOUT", "250ms")
	t.Setenv("CACHE_DIAL_TIMEOUT", "5s")
	t.Setenv("CACHE_FAIL_OPEN", "false")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.CacheHost, "valkey.internal"; got != want {
		t.Errorf("CacheHost = %q, want %q", got, want)
	}
	if got, want := cfg.CachePort, 6380; got != want {
		t.Errorf("CachePort = %d, want %d", got, want)
	}
	if got, want := cfg.CachePassword, "secret"; got != want {
		t.Errorf("CachePassword = %q, want %q", got, want)
	}
	if got, want := cfg.CacheDB, 3; got != want {
		t.Errorf("CacheDB = %d, want %d", got, want)
	}
	if got, want := cfg.CacheNamespace, "sports-staging"; got != want {
		t.Errorf("CacheNamespace = %q, want %q", got, want)
	}
	if got, want := cfg.CacheDefaultTTL, 90*time.Second; got != want {
		t.Errorf("CacheDefaultTTL = %s, want %s", got, want)
	}
	if got, want := cfg.CacheTimeout, 250*time.Millisecond; got != want {
		t.Errorf("CacheTimeout = %s, want %s", got, want)
	}
	if got, want := cfg.CacheDialTimeout, 5*time.Second; got != want {
		t.Errorf("CacheDialTimeout = %s, want %s", got, want)
	}
	if cfg.CacheFailOpen {
		t.Error("CacheFailOpen = true, want the configured false")
	}
}

func TestLoadRejectsInvalidCacheSettings(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{name: "empty host", env: map[string]string{"CACHE_HOST": " "}},
		{name: "invalid port", env: map[string]string{"CACHE_PORT": "70000"}},
		{name: "non-numeric port", env: map[string]string{"CACHE_PORT": "cache"}},
		{name: "negative DB", env: map[string]string{"CACHE_DB": "-1"}},
		{name: "empty namespace", env: map[string]string{"CACHE_NAMESPACE": " "}},
		{name: "invalid default TTL", env: map[string]string{"CACHE_DEFAULT_TTL": "soon"}},
		{name: "zero default TTL", env: map[string]string{"CACHE_DEFAULT_TTL": "0s"}},
		{name: "invalid timeout", env: map[string]string{"CACHE_TIMEOUT": "soon"}},
		{name: "zero timeout", env: map[string]string{"CACHE_TIMEOUT": "0s"}},
		{name: "invalid dial timeout", env: map[string]string{"CACHE_DIAL_TIMEOUT": "soon"}},
		{name: "zero dial timeout", env: map[string]string{"CACHE_DIAL_TIMEOUT": "0s"}},
		{name: "invalid fail open", env: map[string]string{"CACHE_FAIL_OPEN": "sometimes"}},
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

func TestLoadAdminEmails(t *testing.T) {
	t.Setenv("ADMIN_EMAILS", " Admin@Example.com, ops@example.com ,admin@example.com,")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := []string{"admin@example.com", "ops@example.com"}
	if !slices.Equal(cfg.AdminEmails, want) {
		t.Errorf("AdminEmails = %v, want %v", cfg.AdminEmails, want)
	}
}

func TestLoadRejectsInvalidAdminEmail(t *testing.T) {
	t.Setenv("ADMIN_EMAILS", "not-an-email")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want an error for an invalid ADMIN_EMAILS entry")
	}
}

func TestLoadEnv(t *testing.T) {
	dir := t.TempDir()
	content := "# comment\n\nENGTEST_A=\"x y\"\nENGTEST_B='q'\nexport ENGTEST_C=1\nENGTEST_D=\nENGTEST_E=keep\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENGTEST_E", "existing")
	t.Chdir(dir)

	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	for key, want := range map[string]string{
		"ENGTEST_A": "x y",
		"ENGTEST_B": "q",
		"ENGTEST_C": "1",
		"ENGTEST_D": "",
		"ENGTEST_E": "existing",
	} {
		if got := os.Getenv(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestLoadMailWorkerSettings(t *testing.T) {
	t.Setenv("MAIL_WORKER_TOKEN", strings.Repeat("w", 32))
	t.Setenv("MAIL_WORKER_LEASE", "5m")
	t.Setenv("MAIL_WORKER_BATCH", "7")
	t.Setenv("MAIL_WORKER_BACKOFF_BASE", "45s")
	t.Setenv("MAIL_WORKER_BACKOFF_MAX", "2h")
	t.Setenv("MAIL_WORKER_JITTER", "0.4")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.MailWorkerToken, strings.Repeat("w", 32); got != want {
		t.Errorf("MailWorkerToken length = %d, want %d", len(got), len(want))
	}
	if got, want := cfg.MailWorkerLease, 5*time.Minute; got != want {
		t.Errorf("MailWorkerLease = %s, want %s", got, want)
	}
	if got, want := cfg.MailWorkerBatch, 7; got != want {
		t.Errorf("MailWorkerBatch = %d, want %d", got, want)
	}
	if got, want := cfg.MailWorkerBackoffBase, 45*time.Second; got != want {
		t.Errorf("MailWorkerBackoffBase = %s, want %s", got, want)
	}
	if got, want := cfg.MailWorkerBackoffMax, 2*time.Hour; got != want {
		t.Errorf("MailWorkerBackoffMax = %s, want %s", got, want)
	}
	if got, want := cfg.MailWorkerJitter, 0.4; got != want {
		t.Errorf("MailWorkerJitter = %v, want %v", got, want)
	}
}

func TestLoadMailWorkerDefaults(t *testing.T) {
	t.Setenv("MAIL_WORKER_TOKEN", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.MailWorkerToken != "" {
		t.Errorf("MailWorkerToken = %q, want empty so the endpoint is unmounted", cfg.MailWorkerToken)
	}
	if got, want := cfg.MailWorkerLease, 5*time.Minute; got != want {
		t.Errorf("MailWorkerLease = %s, want %s", got, want)
	}
	if got, want := cfg.MailWorkerBatch, 20; got != want {
		t.Errorf("MailWorkerBatch = %d, want %d", got, want)
	}
	if got, want := cfg.MailWorkerBackoffBase, 30*time.Second; got != want {
		t.Errorf("MailWorkerBackoffBase = %s, want %s", got, want)
	}
	if got, want := cfg.MailWorkerBackoffMax, time.Hour; got != want {
		t.Errorf("MailWorkerBackoffMax = %s, want %s", got, want)
	}
	if got, want := cfg.MailWorkerJitter, 0.2; got != want {
		t.Errorf("MailWorkerJitter = %v, want %v", got, want)
	}
}

func TestLoadRejectsInvalidMailWorkerSettings(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{name: "zero lease", env: map[string]string{"MAIL_WORKER_LEASE": "0s"}},
		{name: "negative lease", env: map[string]string{"MAIL_WORKER_LEASE": "-1m"}},
		{name: "zero batch", env: map[string]string{"MAIL_WORKER_BATCH": "0"}},
		{name: "negative batch", env: map[string]string{"MAIL_WORKER_BATCH": "-1"}},
		{name: "zero backoff base", env: map[string]string{"MAIL_WORKER_BACKOFF_BASE": "0s"}},
		{name: "max shorter than base", env: map[string]string{
			"MAIL_WORKER_BACKOFF_BASE": "2m",
			"MAIL_WORKER_BACKOFF_MAX":  "1m",
		}},
		{name: "negative jitter", env: map[string]string{"MAIL_WORKER_JITTER": "-0.1"}},
		{name: "full jitter", env: map[string]string{"MAIL_WORKER_JITTER": "1"}},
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
