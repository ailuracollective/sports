package web

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

// SharedLimiter is a RateLimiter whose fixed windows live in the process cache,
// so every Cloud Run instance enforces the same budget. The window starts on
// the first hit and its expiry is never extended.
type SharedLimiter struct {
	store  cache.Store
	limit  int
	window time.Duration
}

// NewSharedLimiter returns a shared limiter. The store must be a namespace view
// (WithNamespace) so the counters stay scoped to the owning feature. A
// misconfigured limiter fails closed, and every non-degraded cache error denies
// the request: a rate limit must not be bypassed by a broken cache. Outages are
// already degraded by the store's CACHE_FAIL_OPEN policy, which returns a zero
// count, so a degraded cache lets requests through.
func NewSharedLimiter(store cache.Store, cfg RateLimitConfig) *SharedLimiter {
	return &SharedLimiter{store: store, limit: cfg.Requests, window: cfg.Window}
}

// Allow implements RateLimiter.
func (l *SharedLimiter) Allow(ctx context.Context, key string) (bool, time.Duration) {
	if l.limit <= 0 || l.window <= 0 {
		return false, time.Second
	}
	count, remaining, err := l.store.Hit(ctx, key, l.window)
	if err != nil {
		return false, time.Second
	}
	if count > int64(l.limit) {
		if remaining <= 0 {
			remaining = l.window
		}
		return false, remaining
	}
	return true, 0
}
