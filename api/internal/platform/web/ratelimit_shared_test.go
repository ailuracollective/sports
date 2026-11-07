package web

import (
	"context"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

// fakeStore is a minimal cache.Store: only Hit works, so the shared limiter is
// exercised against the contract it actually consumes.
type fakeStore struct {
	err       error
	count     int64
	remaining time.Duration
}

func (f *fakeStore) Hit(context.Context, string, time.Duration) (int64, time.Duration, error) {
	if f.err != nil {
		return 0, 0, f.err
	}
	f.count++
	return f.count, f.remaining, nil
}

func (f *fakeStore) Get(context.Context, string, any) error { return cache.ErrUnavailable }
func (f *fakeStore) Set(context.Context, string, any, time.Duration) error {
	return cache.ErrUnavailable
}
func (f *fakeStore) Delete(context.Context, string) (bool, error) { return false, cache.ErrUnavailable }
func (f *fakeStore) Exists(context.Context, string) (bool, error) { return false, cache.ErrUnavailable }
func (f *fakeStore) Expire(context.Context, string, time.Duration) (bool, error) {
	return false, cache.ErrUnavailable
}
func (f *fakeStore) TTL(context.Context, string) (time.Duration, error) {
	return 0, cache.ErrUnavailable
}
func (f *fakeStore) Clear(context.Context) (int64, error) { return 0, cache.ErrUnavailable }
func (f *fakeStore) Remember(context.Context, string, time.Duration, func(context.Context) (any, error), any) error {
	return cache.ErrUnavailable
}
func (f *fakeStore) WithNamespace(string) (cache.Store, error) { return nil, cache.ErrUnavailable }
func (f *fakeStore) Ping(context.Context) error                { return cache.ErrUnavailable }
func (f *fakeStore) Close() error                              { return nil }

func newFakeStore() *fakeStore {
	return &fakeStore{remaining: time.Minute}
}

func TestSharedLimiterFixedWindow(t *testing.T) {
	store := newFakeStore()
	limiter := NewSharedLimiter(store, RateLimitConfig{Requests: 2, Window: time.Minute})

	for i := 0; i < 2; i++ {
		if allowed, retryAfter := limiter.Allow(context.Background(), "ip:1"); !allowed || retryAfter != 0 {
			t.Fatalf("request %d: allowed = %v, retryAfter = %s; want allowed, 0", i+1, allowed, retryAfter)
		}
	}

	store.remaining = time.Second
	allowed, retryAfter := limiter.Allow(context.Background(), "ip:1")
	if allowed {
		t.Fatal("request over the limit was allowed")
	}
	if retryAfter <= 0 {
		t.Fatalf("retryAfter = %s, want the window remaining time", retryAfter)
	}
}

func TestSharedLimiterFailsClosedOnErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "unavailable with fail-open disabled", err: cache.ErrUnavailable},
		{name: "closed store", err: cache.ErrClosed},
		{name: "invalid key", err: cache.ErrInvalidKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limiter := NewSharedLimiter(&fakeStore{err: tt.err}, RateLimitConfig{Requests: 5, Window: time.Minute})
			if allowed, retryAfter := limiter.Allow(context.Background(), "ip:1"); allowed || retryAfter <= 0 {
				t.Errorf("allowed = %v, retryAfter = %s; want denied with a retry hint", allowed, retryAfter)
			}
		})
	}
}

func TestSharedLimiterFailsClosedWhenMisconfigured(t *testing.T) {
	store := newFakeStore()
	if allowed, _ := NewSharedLimiter(store, RateLimitConfig{Requests: 0, Window: time.Minute}).Allow(context.Background(), "ip:1"); allowed {
		t.Error("misconfigured limiter allowed a request")
	}
	if allowed, _ := NewSharedLimiter(store, RateLimitConfig{Requests: 5, Window: 0}).Allow(context.Background(), "ip:1"); allowed {
		t.Error("windowless limiter allowed a request")
	}
}
