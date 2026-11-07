// Package valkey implements the cache.Store contract on top of a Valkey
// server. Valkey speaks the Redis protocol, so the adapter uses the maintained
// go-redis client, pinned to a release that still supports Go 1.25.
package valkey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

const (
	// scanBatch is a hint for SCAN; smaller batches keep each round trip short.
	scanBatch = int64(500)
	// unavailableLogInterval bounds how often one store reports an outage so a
	// stream of failed requests cannot flood the log.
	unavailableLogInterval = 30 * time.Second
)

// Options configures a Valkey-backed Store.
type Options struct {
	Host        string
	Port        int
	Password    string
	DB          int
	Namespace   string
	DefaultTTL  time.Duration
	Timeout     time.Duration
	DialTimeout time.Duration
	FailOpen    bool
	Logger      *zerolog.Logger
}

// Store is the Valkey implementation of cache.Store. A Store shares its client,
// timeouts and singleflight group with views created by WithNamespace.
type Store struct {
	state  *state
	prefix string
}

type state struct {
	client      *redis.Client
	defaultTTL  time.Duration
	timeout     time.Duration
	dialTimeout time.Duration
	failOpen    bool
	logger      zerolog.Logger
	flights     flightGroup
	closed      atomic.Bool
	closeOnce   sync.Once
	closeErr    error

	logMu     sync.Mutex
	lastLogAt time.Time
}

// Open builds a Store. It does not contact the server: the pool connects on the
// first operation, so an unreachable Valkey never prevents startup.
func Open(options Options) (*Store, error) {
	host := strings.TrimSpace(options.Host)
	if host == "" {
		return nil, errors.New("cache: CACHE_HOST must not be empty")
	}
	if options.Port < 1 || options.Port > 65535 {
		return nil, fmt.Errorf("cache: CACHE_PORT must be between 1 and 65535, got %d", options.Port)
	}
	if options.DB < 0 {
		return nil, fmt.Errorf("cache: CACHE_DB must not be negative, got %d", options.DB)
	}
	if err := cache.ValidateNamespace(options.Namespace); err != nil {
		return nil, fmt.Errorf("cache: CACHE_NAMESPACE: %w", err)
	}
	if options.DefaultTTL < cache.MinTTL {
		return nil, fmt.Errorf("cache: CACHE_DEFAULT_TTL must be at least %s, got %s", cache.MinTTL, options.DefaultTTL)
	}
	if options.Timeout <= 0 {
		return nil, fmt.Errorf("cache: CACHE_TIMEOUT must be positive, got %s", options.Timeout)
	}
	if options.DialTimeout <= 0 {
		return nil, fmt.Errorf("cache: CACHE_DIAL_TIMEOUT must be positive, got %s", options.DialTimeout)
	}

	logger := zerolog.Nop()
	if options.Logger != nil {
		logger = *options.Logger
	}
	client := redis.NewClient(&redis.Options{
		Addr:                  net.JoinHostPort(host, strconv.Itoa(options.Port)),
		Password:              options.Password,
		DB:                    options.DB,
		DialTimeout:           options.DialTimeout,
		ReadTimeout:           options.Timeout,
		WriteTimeout:          options.Timeout,
		PoolTimeout:           options.Timeout,
		ContextTimeoutEnabled: true,
		MaxRetries:            1,
		MinRetryBackoff:       20 * time.Millisecond,
		MaxRetryBackoff:       100 * time.Millisecond,
	})

	return &Store{
		prefix: options.Namespace + ":",
		state: &state{
			client:      client,
			defaultTTL:  options.DefaultTTL,
			timeout:     options.Timeout,
			dialTimeout: options.DialTimeout,
			failOpen:    options.FailOpen,
			logger:      logger,
		},
	}, nil
}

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

	value, err := s.state.flights.Do(full, func() (any, error) {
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
// client, timeouts and singleflight group.
func (s *Store) WithNamespace(namespace string) (cache.Store, error) {
	parent := strings.TrimSuffix(s.prefix, ":")
	full, err := cache.JoinNamespace(parent, namespace)
	if err != nil {
		return nil, err
	}
	return &Store{state: s.state, prefix: full + ":"}, nil
}

// Ping implements cache.Store. It never degrades: health checks must see the
// real connection state.
func (s *Store) Ping(ctx context.Context) error {
	if s.state.closed.Load() {
		return cache.ErrClosed
	}
	timeout := max(s.state.timeout, s.state.dialTimeout)
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := s.state.client.Ping(opCtx).Err(); err != nil {
		return s.resultErr(ctx, "ping", "", err)
	}
	return nil
}

// Close implements cache.Store. Every view shares the same pool, so closing any
// view closes the connection for the whole group.
func (s *Store) Close() error {
	s.state.closeOnce.Do(func() {
		s.state.closed.Store(true)
		s.state.closeErr = s.state.client.Close()
	})
	return s.state.closeErr
}

func (s *Store) key(key string) (string, error) {
	if err := cache.ValidateKey(key); err != nil {
		return "", err
	}
	return s.prefix + key, nil
}

func (s *Store) opContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.state.timeout)
}

func (s *Store) read(ctx context.Context, op, key, full string) ([]byte, error) {
	opCtx, cancel := s.opContext(ctx)
	defer cancel()
	raw, err := s.state.client.Get(opCtx, full).Bytes()
	if err != nil {
		return nil, s.readError(ctx, op, key, err)
	}
	return raw, nil
}

func (s *Store) setBytes(ctx context.Context, op, key, full string, data []byte, ttl time.Duration) error {
	opCtx, cancel := s.opContext(ctx)
	defer cancel()
	expiration := time.Duration(0)
	if ttl != cache.NoExpiration {
		expiration = ttl
	}
	if err := s.state.client.Set(opCtx, full, data, expiration).Err(); err != nil {
		return s.writeError(ctx, op, key, err)
	}
	return nil
}

// readError classifies a read failure and applies fail-open: an outage becomes
// ErrMiss, while a caller cancellation, invalid key or programming error is
// returned unchanged.
func (s *Store) readError(ctx context.Context, op, key string, err error) error {
	err = s.resultErr(ctx, op, key, err)
	if errors.Is(err, cache.ErrMiss) {
		return err
	}
	if s.degrade(op, err) {
		return cache.ErrMiss
	}
	return err
}

// writeError classifies a write failure and applies fail-open: an outage
// becomes a no-op, while programming and lifecycle errors are returned.
func (s *Store) writeError(ctx context.Context, op, key string, err error) error {
	err = s.resultErr(ctx, op, key, err)
	if s.degrade(op, err) {
		return nil
	}
	return err
}

func (s *Store) degrade(op string, err error) bool {
	if !s.state.failOpen || !cache.IsUnavailable(err) {
		return false
	}
	s.report(op, err)
	return true
}

func (s *Store) report(op string, err error) {
	s.state.logMu.Lock()
	if time.Since(s.state.lastLogAt) < unavailableLogInterval {
		s.state.logMu.Unlock()
		return
	}
	s.state.lastLogAt = time.Now()
	s.state.logMu.Unlock()

	s.state.logger.Warn().
		Err(err).
		Str("cache_op", op).
		Msg("cache unavailable; degraded")
}

// resultErr maps a client error to the cache error vocabulary. A caller
// cancellation stays a context error; every other non-miss failure is an
// outage so fail-open can decide whether to degrade it.
func (s *Store) resultErr(ctx context.Context, op, key string, err error) error {
	if errors.Is(err, redis.Nil) {
		return cache.ErrMiss
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		if key == "" {
			return fmt.Errorf("cache: %s: %w", op, ctxErr)
		}
		return fmt.Errorf("cache: %s %q: %w", op, key, ctxErr)
	}
	if key == "" {
		return fmt.Errorf("%w: %s: %w", cache.ErrUnavailable, op, err)
	}
	return fmt.Errorf("%w: %s %q: %w", cache.ErrUnavailable, op, key, err)
}

func decode(key string, raw []byte, dst any) error {
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("cache: decode %q: %w", key, err)
	}
	return nil
}

func validateDestination(dst any) error {
	value := reflect.ValueOf(dst)
	if !value.IsValid() || value.Kind() != reflect.Pointer || value.IsNil() {
		return fmt.Errorf("%w: must be a non-nil pointer", cache.ErrInvalidDestination)
	}
	return nil
}
