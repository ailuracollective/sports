package valkey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

// Get implements cache.Store.
func (s *Store) Get(ctx context.Context, key string, dst any) error {
	if err := validateDestination(dst); err != nil {
		return err
	}
	full, err := s.key(key)
	if err != nil {
		return err
	}
	if s.state.closed.Load() {
		return cache.ErrClosed
	}
	raw, err := s.read(ctx, "get", key, full)
	if err != nil {
		return err
	}
	return decode(key, raw, dst)
}

// Set implements cache.Store.
func (s *Store) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	full, err := s.key(key)
	if err != nil {
		return err
	}
	resolved, err := cache.ResolveTTL(ttl, s.state.defaultTTL)
	if err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache: encode %q: %w", key, err)
	}
	if s.state.closed.Load() {
		return cache.ErrClosed
	}
	return s.setBytes(ctx, "set", key, full, data, resolved)
}

// Delete implements cache.Store.
func (s *Store) Delete(ctx context.Context, key string) (bool, error) {
	full, err := s.key(key)
	if err != nil {
		return false, err
	}
	if s.state.closed.Load() {
		return false, cache.ErrClosed
	}
	opCtx, cancel := s.opContext(ctx)
	defer cancel()
	deleted, err := s.state.client.Del(opCtx, full).Result()
	if err != nil {
		if err := s.writeError(ctx, "delete", key, err); err != nil {
			return false, err
		}
		return false, nil
	}
	return deleted > 0, nil
}

// Exists implements cache.Store.
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	full, err := s.key(key)
	if err != nil {
		return false, err
	}
	if s.state.closed.Load() {
		return false, cache.ErrClosed
	}
	opCtx, cancel := s.opContext(ctx)
	defer cancel()
	count, err := s.state.client.Exists(opCtx, full).Result()
	if err != nil {
		err = s.readError(ctx, "exists", key, err)
		if errors.Is(err, cache.ErrMiss) {
			return false, nil
		}
		return false, err
	}
	return count > 0, nil
}

// Expire implements cache.Store. A missing key or a PERSIST that changes
// nothing reports false without an error.
func (s *Store) Expire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	full, err := s.key(key)
	if err != nil {
		return false, err
	}
	resolved, err := cache.ResolveTTL(ttl, s.state.defaultTTL)
	if err != nil {
		return false, err
	}
	if s.state.closed.Load() {
		return false, cache.ErrClosed
	}

	opCtx, cancel := s.opContext(ctx)
	defer cancel()
	var updated bool
	if resolved == cache.NoExpiration {
		updated, err = s.state.client.Persist(opCtx, full).Result()
	} else {
		updated, err = s.state.client.PExpire(opCtx, full, resolved).Result()
	}
	if err != nil {
		if err := s.writeError(ctx, "expire", key, err); err != nil {
			return false, err
		}
		return false, nil
	}
	return updated, nil
}

// TTL implements cache.Store. It uses PTTL so sub-second TTLs are preserved.
func (s *Store) TTL(ctx context.Context, key string) (time.Duration, error) {
	full, err := s.key(key)
	if err != nil {
		return 0, err
	}
	if s.state.closed.Load() {
		return 0, cache.ErrClosed
	}
	opCtx, cancel := s.opContext(ctx)
	defer cancel()
	remaining, err := s.state.client.PTTL(opCtx, full).Result()
	if err != nil {
		return 0, s.readError(ctx, "ttl", key, err)
	}
	switch remaining {
	case -1:
		return cache.NoExpiration, nil
	case -2:
		return 0, cache.ErrMiss
	default:
		if remaining < 0 {
			return 0, cache.ErrMiss
		}
		return remaining, nil
	}
}

// Clear implements cache.Store. It scans the store's prefix and unlinks keys in
// batches; it never issues FLUSHDB or FLUSHALL. Keys written concurrently may
// or may not be removed, so Clear is a best-effort namespace reset.
func (s *Store) Clear(ctx context.Context) (int64, error) {
	if s.state.closed.Load() {
		return 0, cache.ErrClosed
	}
	if !strings.HasSuffix(s.prefix, ":") || s.prefix == ":" {
		return 0, fmt.Errorf("cache: refusing to clear invalid namespace prefix %q", s.prefix)
	}

	pattern := s.prefix + "*"
	var cursor uint64
	var deleted int64
	for {
		opCtx, cancel := s.opContext(ctx)
		keys, next, err := s.state.client.Scan(opCtx, cursor, pattern, scanBatch).Result()
		cancel()
		if err != nil {
			err = s.resultErr(ctx, "clear", "", err)
			if s.degrade("clear", err) {
				return deleted, nil
			}
			return deleted, err
		}

		if len(keys) > 0 {
			opCtx, cancel := s.opContext(ctx)
			count, err := s.state.client.Unlink(opCtx, keys...).Result()
			cancel()
			if err != nil {
				err = s.resultErr(ctx, "clear", "", err)
				if s.degrade("clear", err) {
					return deleted, nil
				}
				return deleted, err
			}
			deleted += count
		}

		if next == 0 {
			return deleted, nil
		}
		cursor = next
	}
}

// Remember implements cache.Store. The first caller to miss loads the value;
// concurrent callers wait for that load and decode the same bytes into their own
// destinations.
func (s *Store) Remember(ctx context.Context, key string, ttl time.Duration, load func(context.Context) (any, error), dst any) error {
	if load == nil {
		return fmt.Errorf("cache: remember %q: nil loader", key)
	}
	if err := validateDestination(dst); err != nil {
		return err
	}
	full, err := s.key(key)
	if err != nil {
		return err
	}
	resolved, err := cache.ResolveTTL(ttl, s.state.defaultTTL)
	if err != nil {
		return err
	}
	if s.state.closed.Load() {
		return cache.ErrClosed
	}

	raw, err := s.read(ctx, "remember", key, full)
	if err == nil {
		return decode(key, raw, dst)
	}
	if !errors.Is(err, cache.ErrMiss) {
		return err
	}

	value, err, _ := s.state.flights.Do(full, func() (any, error) {
		// Another caller may have filled the key between the first read and
		// this flight starting.
		raw, err := s.read(ctx, "remember", key, full)
		if err == nil {
			return raw, nil
		}
		if !errors.Is(err, cache.ErrMiss) {
			return nil, err
		}

		loaded, err := load(ctx)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(loaded)
		if err != nil {
			return nil, fmt.Errorf("cache: encode %q: %w", key, err)
		}
		if err := s.setBytes(ctx, "remember", key, full, encoded, resolved); err != nil {
			return nil, err
		}
		return encoded, nil
	})
	if err != nil {
		return err
	}
	raw, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cache: remember %q: no value produced", key)
	}
	return decode(key, raw, dst)
}

// Hit implements cache.Store. INCR, EXPIRE NX and PTTL run in one transaction
// so the counter and its window are created atomically; a concurrent hit on a
// new counter may lose one expiry, which only shortens the first window.
func (s *Store) Hit(ctx context.Context, key string, ttl time.Duration) (int64, time.Duration, error) {
	full, err := s.key(key)
	if err != nil {
		return 0, 0, err
	}
	resolved, err := cache.ResolveTTL(ttl, s.state.defaultTTL)
	if err != nil {
		return 0, 0, err
	}
	if resolved == cache.NoExpiration {
		return 0, 0, fmt.Errorf("%w: hit %q: counters require a positive ttl", cache.ErrInvalidTTL, key)
	}
	if s.state.closed.Load() {
		return 0, 0, cache.ErrClosed
	}

	opCtx, cancel := s.opContext(ctx)
	defer cancel()
	pipe := s.state.client.TxPipeline()
	incr := pipe.Incr(opCtx, full)
	pipe.ExpireNX(opCtx, full, resolved)
	pttl := pipe.PTTL(opCtx, full)
	if _, err := pipe.Exec(opCtx); err != nil {
		err = s.resultErr(ctx, "hit", key, err)
		if s.degrade("hit", err) {
			return 0, 0, nil
		}
		return 0, 0, err
	}
	remaining := pttl.Val()
	if remaining < 0 {
		remaining = resolved
	}
	return incr.Val(), remaining, nil
}

// WithNamespace implements cache.Store. The returned view shares the parent's
