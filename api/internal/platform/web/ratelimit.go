package web

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter admits or rejects one attempt for a key. When the attempt is
// denied, Allow reports how long the key must wait before its window resets.
type RateLimiter interface {
	Allow(ctx context.Context, key string) (bool, time.Duration)
}

// RateLimitConfig configures a fixed-window limiter.
type RateLimitConfig struct {
	// Requests is the number of requests allowed per key in each window.
	Requests int
	// Window is the length of the fixed window.
	Window time.Duration
	// Now overrides the clock; tests use it.
	Now func() time.Time
}

// Limiter is a concurrency-safe fixed-window rate limiter keyed by string.
type Limiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	now     func() time.Time
	entries map[string]windowEntry
	windows int
}

type windowEntry struct {
	start time.Time
	count int
}

// maxLimiterKeys bounds the memory held when keys are not reused, for example
// spoofed client addresses. Once full, one arbitrary entry is evicted.
const maxLimiterKeys = 100_000

// NewLimiter returns a fixed-window limiter.
func NewLimiter(cfg RateLimitConfig) *Limiter {
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &Limiter{
		limit:   cfg.Requests,
		window:  cfg.Window,
		now:     now,
		entries: make(map[string]windowEntry),
	}
}

// Allow records an attempt for key and reports whether it is allowed. When the
// attempt is denied, the duration is how long remains before the window resets.
// A limiter with a non-positive limit or window fails closed.
func (l *Limiter) Allow(_ context.Context, key string) (bool, time.Duration) {
	if l.limit <= 0 || l.window <= 0 {
		return false, time.Second
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	entry, ok := l.entries[key]
	if !ok || !now.Before(entry.start.Add(l.window)) {
		if !ok && len(l.entries) >= maxLimiterKeys {
			l.evict()
		}
		entry = windowEntry{start: now}
		l.prune(now)
	}

	if entry.count >= l.limit {
		return false, entry.start.Add(l.window).Sub(now)
	}
	entry.count++
	l.entries[key] = entry
	return true, 0
}

// evict drops one arbitrary entry to keep the map bounded.
func (l *Limiter) evict() {
	for key := range l.entries {
		delete(l.entries, key)
		return
	}
}

// prune removes expired windows occasionally so idle keys do not accumulate.
func (l *Limiter) prune(now time.Time) {
	l.windows++
	if l.windows%1024 != 0 {
		return
	}
	for key, entry := range l.entries {
		if !now.Before(entry.start.Add(l.window)) {
			delete(l.entries, key)
		}
	}
}

// RateLimit returns middleware that rejects requests whose key exceeds the
// limiter's budget with a 429 JSON:API error.
func RateLimit(limiter RateLimiter, key func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, retryAfter := limiter.Allow(c.Request.Context(), key(c))
		if !allowed {
			TooManyRequests(c, retryAfter)
			return
		}
		c.Next()
	}
}

// ClientIPKey keys a rate limit by the client address. Gin only honors
// forwarding headers from the configured TRUSTED_PROXIES, so the key is the
// direct peer unless the deployment declares its proxies.
func ClientIPKey(c *gin.Context) string {
	return "ip:" + c.ClientIP()
}

// TooManyRequests writes a 429 JSON:API error and the Retry-After header.
func TooManyRequests(c *gin.Context, retryAfter time.Duration) {
	seconds := int(math.Ceil(retryAfter.Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	c.Header("Retry-After", strconv.Itoa(seconds))
	Error(c, http.StatusTooManyRequests, "Too many requests. Try again later.", "rate_limited")
	c.Abort()
}
