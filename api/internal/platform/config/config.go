// Package config reads the API configuration from the environment.
package config

import (
	"fmt"
	"net"
	"net/mail"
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
	AllowedHeaders []string `env:"ALLOWED_HEADERS" envDefault:"Content-Type, Authorization, Idempotency-Key"`
	// TrustedProxies lists the IPs and CIDRs whose forwarding headers may set
	// the client address. Empty means the direct peer is used.
	TrustedProxies []string `env:"TRUSTED_PROXIES"`
	DatabaseURL    string   `env:"DATABASE_URL" envDefault:"file:sports.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"`
	DBMaxOpenConns int      `env:"DB_MAX_OPEN_CONNS" envDefault:"1"`
	// LogLevel is the minimum structured-log level (debug, info, warn, error).
	// LogFormat selects json for log aggregators or console for local output.
	// LogColor controls ANSI colors in console output: auto honors NO_COLOR,
	// always colors even when it is set, and never disables colors. JSON is
	// never colored. web.NewLogger validates all three at startup.
	LogLevel  string `env:"LOG_LEVEL" envDefault:"info"`
	LogFormat string `env:"LOG_FORMAT" envDefault:"json"`
	LogColor  string `env:"LOG_COLOR" envDefault:"auto"`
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
	// PasswordResetTTL is the lifetime of an emailed password reset token.
	PasswordResetTTL time.Duration `env:"PASSWORD_RESET_TTL" envDefault:"30m"`
	// WebURL is the public URL of the web app. Password reset emails link to
	// <WebURL>/reset-password with the token in the query string.
	WebURL string `env:"WEB_URL" envDefault:"http://localhost:3000"`
	// AdminEmails lists existing account addresses promoted to the admin role
	// at startup. Addresses without an account are logged and skipped: granting
	// admin on registration would let whoever registers an address first take
	// the role.
	AdminEmails []string `env:"ADMIN_EMAILS"`
	// Mail delivery for password reset emails. MAIL_ADAPTER is "logger", the
	// default, to record each message instead of sending it — the development
	// delivery — or "smtp" to deliver over SMTP, which requires SMTP_HOST.
	SMTPHost     string `env:"SMTP_HOST"`
	SMTPPort     int    `env:"SMTP_PORT" envDefault:"587"`
	SMTPUsername string `env:"SMTP_USERNAME"`
	SMTPPassword string `env:"SMTP_PASSWORD"`
	// SMTPTLS requires STARTTLS. Disable it only for a local mail catcher.
	SMTPTLS     bool   `env:"SMTP_TLS" envDefault:"true"`
	MailAdapter string `env:"MAIL_ADAPTER" envDefault:"logger"`
	// MailFrom is the sender of password reset emails; naming is mail-level,
	// not SMTP-level, because the logger adapter issues it too.
	MailFrom string `env:"MAIL_FROM" envDefault:"no-reply@sports.local"`
	// MailWorkerToken is the shared secret Cloud Scheduler presents to
	// POST /internal/mail/process. Empty leaves the endpoint unmounted, so a
	// deployment cannot expose an unauthenticated worker by accident; a
	// configured token must be at least 32 bytes. The lease must outlast one
	// batch so an active delivery is not reclaimed; the batch, backoff base and
	// maximum and the jitter bound the retry policy.
	MailWorkerToken       string        `env:"MAIL_WORKER_TOKEN"`
	MailWorkerLease       time.Duration `env:"MAIL_WORKER_LEASE" envDefault:"5m"`
	MailWorkerBatch       int           `env:"MAIL_WORKER_BATCH" envDefault:"20"`
	MailWorkerBackoffBase time.Duration `env:"MAIL_WORKER_BACKOFF_BASE" envDefault:"30s"`
	MailWorkerBackoffMax  time.Duration `env:"MAIL_WORKER_BACKOFF_MAX" envDefault:"1h"`
	MailWorkerJitter      float64       `env:"MAIL_WORKER_JITTER" envDefault:"0.2"`
	// Valkey cache connection. CacheFailOpen degrades an unavailable cache to
	// misses and no-ops instead of failing requests; it never hides invalid
	// keys, serialization errors or use after close. CacheDefaultTTL applies
	// when an operation passes a zero TTL. CacheNamespace isolates this API's
	// keys from other applications sharing the server.
	CacheHost        string        `env:"CACHE_HOST" envDefault:"localhost"`
	CachePort        int           `env:"CACHE_PORT" envDefault:"6379"`
	CachePassword    string        `env:"CACHE_PASSWORD"`
	CacheDB          int           `env:"CACHE_DB" envDefault:"0"`
	CacheNamespace   string        `env:"CACHE_NAMESPACE" envDefault:"sports"`
	CacheDefaultTTL  time.Duration `env:"CACHE_DEFAULT_TTL" envDefault:"5m"`
	CacheTimeout     time.Duration `env:"CACHE_TIMEOUT" envDefault:"500ms"`
	CacheDialTimeout time.Duration `env:"CACHE_DIAL_TIMEOUT" envDefault:"2s"`
	CacheFailOpen    bool          `env:"CACHE_FAIL_OPEN" envDefault:"true"`
	// Disk (GCP Compute Engine) adapter. The endpoint points at a local
	// emulator such as floci-gcp or at real GCP. Empty disables the probe.
	DiskEndpoint string `env:"DISK_ENDPOINT" envDefault:"http://localhost:4588"`
	DiskProject  string `env:"DISK_PROJECT" envDefault:"floci-local"`
	// Private object storage for athlete photos and team crests. An empty
	// bucket disables uploads; the API still serves empty photo URLs. Credentials
	// is the service-account JSON used to sign short-lived URLs.
	MediaBucket          string        `env:"MEDIA_BUCKET"`
	MediaCredentialsFile string        `env:"MEDIA_CREDENTIALS_FILE"`
	MediaEndpoint        string        `env:"MEDIA_ENDPOINT"`
	MediaSignedURLTTL    time.Duration `env:"MEDIA_SIGNED_URL_TTL" envDefault:"1h"`
	MediaMaxBytes        int64         `env:"MEDIA_MAX_BYTES" envDefault:"2097152"`
	// Sentry (error reporting) endpoint. The health probe pings it when set;
	// empty disables the probe. Defaults to the local GlitchTip container.
	SentryEndpoint string `env:"SENTRY_ENDPOINT" envDefault:"http://localhost:8000"`
	// LogAdapter selects the application logger backend: "terminal" (the
	// default, Gin's terminal writer for local development) or "sentry"
	// (production, requires SENTRY_DSN).
	LogAdapter string `env:"LOG_ADAPTER" envDefault:"terminal"`
	// SentryDSN is the Sentry project DSN. Required when LOG_ADAPTER=sentry.
	SentryDSN         string `env:"SENTRY_DSN"`
	SentryEnvironment string `env:"SENTRY_ENVIRONMENT"`
	SentryRelease     string `env:"SENTRY_RELEASE"`
	// Idempotency for the protected administration mutations. The lease bounds
	// how long an in-progress request blocks a duplicate; the retention TTL
	// bounds how long a completed response can be replayed. The byte limits
	// bound the fingerprinted request body and the retained response body.
	// The defaults mirror the idempotency service constants; config_test keeps
	// both in sync.
	IdempotencyLeaseTTL             time.Duration `env:"IDEMPOTENCY_LEASE_TTL" envDefault:"30s"`
	IdempotencyRetentionTTL         time.Duration `env:"IDEMPOTENCY_RETENTION_TTL" envDefault:"24h"`
	IdempotencyMaxRequestBodyBytes  int           `env:"IDEMPOTENCY_MAX_REQUEST_BODY_BYTES" envDefault:"1048576"`
	IdempotencyMaxResponseBodyBytes int           `env:"IDEMPOTENCY_MAX_RESPONSE_BODY_BYTES" envDefault:"65536"`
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
	if cfg.DBMaxOpenConns <= 0 {
		return Config{}, fmt.Errorf("DB_MAX_OPEN_CONNS must be positive, got %d", cfg.DBMaxOpenConns)
	}
	// SQLite serializes writers; more than one connection invites SQLITE_BUSY.
	if cfg.DBMaxOpenConns > 1 {
		return Config{}, fmt.Errorf("DB_MAX_OPEN_CONNS must be 1 for SQLite, got %d", cfg.DBMaxOpenConns)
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
	if cfg.PasswordResetTTL <= 0 {
		return Config{}, fmt.Errorf("PASSWORD_RESET_TTL must be positive, got %s", cfg.PasswordResetTTL)
	}
	if strings.TrimSpace(cfg.WebURL) == "" {
		return Config{}, fmt.Errorf("WEB_URL must not be empty")
	}
	if cfg.SMTPHost != "" {
		if cfg.SMTPPort < 1 || cfg.SMTPPort > 65535 {
			return Config{}, fmt.Errorf("SMTP_PORT must be between 1 and 65535, got %d", cfg.SMTPPort)
		}
		if _, err := mail.ParseAddress(cfg.MailFrom); err != nil {
			return Config{}, fmt.Errorf("MAIL_FROM must be a valid email address: %w", err)
		}
	}
	if cfg.MailWorkerLease <= 0 {
		return Config{}, fmt.Errorf("MAIL_WORKER_LEASE must be positive, got %s", cfg.MailWorkerLease)
	}
	if cfg.MailWorkerBatch <= 0 {
		return Config{}, fmt.Errorf("MAIL_WORKER_BATCH must be positive, got %d", cfg.MailWorkerBatch)
	}
	if cfg.MailWorkerBackoffBase <= 0 {
		return Config{}, fmt.Errorf("MAIL_WORKER_BACKOFF_BASE must be positive, got %s", cfg.MailWorkerBackoffBase)
	}
	if cfg.MailWorkerBackoffMax < cfg.MailWorkerBackoffBase {
		return Config{}, fmt.Errorf("MAIL_WORKER_BACKOFF_MAX %s is shorter than MAIL_WORKER_BACKOFF_BASE %s", cfg.MailWorkerBackoffMax, cfg.MailWorkerBackoffBase)
	}
	if cfg.MailWorkerJitter < 0 || cfg.MailWorkerJitter >= 1 {
		return Config{}, fmt.Errorf("MAIL_WORKER_JITTER must be in [0, 1), got %v", cfg.MailWorkerJitter)
	}
	cfg.CacheHost = strings.TrimSpace(cfg.CacheHost)
	if cfg.CacheHost == "" {
		return Config{}, fmt.Errorf("CACHE_HOST must not be empty")
	}
	if cfg.CachePort < 1 || cfg.CachePort > 65535 {
		return Config{}, fmt.Errorf("CACHE_PORT must be between 1 and 65535, got %d", cfg.CachePort)
	}
	if cfg.CacheDB < 0 {
		return Config{}, fmt.Errorf("CACHE_DB must not be negative, got %d", cfg.CacheDB)
	}
	cfg.CacheNamespace = strings.TrimSpace(cfg.CacheNamespace)
	if cfg.CacheNamespace == "" {
		return Config{}, fmt.Errorf("CACHE_NAMESPACE must not be empty")
	}
	if cfg.CacheDefaultTTL <= 0 {
		return Config{}, fmt.Errorf("CACHE_DEFAULT_TTL must be positive, got %s", cfg.CacheDefaultTTL)
	}
	if cfg.CacheTimeout <= 0 {
		return Config{}, fmt.Errorf("CACHE_TIMEOUT must be positive, got %s", cfg.CacheTimeout)
	}
	if cfg.CacheDialTimeout <= 0 {
		return Config{}, fmt.Errorf("CACHE_DIAL_TIMEOUT must be positive, got %s", cfg.CacheDialTimeout)
	}
	if cfg.IdempotencyLeaseTTL <= 0 {
		return Config{}, fmt.Errorf("IDEMPOTENCY_LEASE_TTL must be positive, got %s", cfg.IdempotencyLeaseTTL)
	}
	if cfg.IdempotencyRetentionTTL <= 0 {
		return Config{}, fmt.Errorf("IDEMPOTENCY_RETENTION_TTL must be positive, got %s", cfg.IdempotencyRetentionTTL)
	}
	if cfg.IdempotencyMaxRequestBodyBytes <= 0 {
		return Config{}, fmt.Errorf("IDEMPOTENCY_MAX_REQUEST_BODY_BYTES must be positive, got %d", cfg.IdempotencyMaxRequestBodyBytes)
	}
	if cfg.IdempotencyMaxResponseBodyBytes <= 0 {
		return Config{}, fmt.Errorf("IDEMPOTENCY_MAX_RESPONSE_BODY_BYTES must be positive, got %d", cfg.IdempotencyMaxResponseBodyBytes)
	}
	cfg.MediaBucket = strings.TrimSpace(cfg.MediaBucket)
	cfg.MediaCredentialsFile = strings.TrimSpace(cfg.MediaCredentialsFile)
	cfg.MediaEndpoint = strings.TrimSpace(cfg.MediaEndpoint)
	if cfg.MediaBucket != "" {
		if cfg.MediaCredentialsFile == "" {
			return Config{}, fmt.Errorf("MEDIA_CREDENTIALS_FILE is required when MEDIA_BUCKET is set")
		}
		if cfg.MediaSignedURLTTL <= 0 {
			return Config{}, fmt.Errorf("MEDIA_SIGNED_URL_TTL must be positive, got %s", cfg.MediaSignedURLTTL)
		}
		if cfg.MediaMaxBytes <= 0 {
			return Config{}, fmt.Errorf("MEDIA_MAX_BYTES must be positive, got %d", cfg.MediaMaxBytes)
		}
	}

	cfg.AllowedOrigins = trimList(cfg.AllowedOrigins)
	cfg.AllowedMethods = trimList(cfg.AllowedMethods)
	cfg.AllowedHeaders = trimList(cfg.AllowedHeaders)
	cfg.TrustedProxies = trimList(cfg.TrustedProxies)

	admins, err := normalizeEmails(cfg.AdminEmails)
	if err != nil {
		return Config{}, err
	}
	cfg.AdminEmails = admins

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

// normalizeEmails lowercases, trims and deduplicates configured addresses. An
// invalid entry fails startup so a typo does not silently promote nobody.
func normalizeEmails(emails []string) ([]string, error) {
	out := make([]string, 0, len(emails))
	seen := make(map[string]bool, len(emails))
	for _, email := range trimList(emails) {
		email = strings.ToLower(email)
		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email {
			return nil, fmt.Errorf("ADMIN_EMAILS entry %q is not a valid email address", email)
		}
		if seen[email] {
			continue
		}
		seen[email] = true
		out = append(out, email)
	}
	return out, nil
}
