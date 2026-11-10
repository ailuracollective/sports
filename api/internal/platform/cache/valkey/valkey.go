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

	"golang.org/x/sync/singleflight"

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
	flights     singleflight.Group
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
