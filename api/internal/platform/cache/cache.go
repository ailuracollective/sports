// Package cache defines the cache contract shared by the API slices and the
// helpers that keep call sites type-safe.
//
// Business code depends on Store, never on the Valkey client. The Valkey
// implementation lives in the cache/valkey subpackage so the provider can be
// replaced without touching features. Values are serialized as JSON.
package cache

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// TTL sentinels accepted by Set, Expire and Remember.
const (
	// DefaultTTL asks the store to use its configured default TTL.
	DefaultTTL time.Duration = 0
	// NoExpiration stores a key until it is deleted or evicted.
	NoExpiration time.Duration = -1
)

// MinTTL is the shortest meaningful TTL: Redis and Valkey expire keys with
// millisecond precision, so a smaller value would silently mean "no expiry".
const MinTTL = time.Millisecond

// Limits keep accidental keys and namespaces bounded.
const (
	// MaxKeyLength bounds a key in bytes.
	MaxKeyLength = 512
	// MaxNamespaceLength bounds one namespace segment in bytes.
	MaxNamespaceLength = 64
)

var (
	// ErrMiss reports that the key does not exist or has expired. It is the
	// normal result of a cache lookup, not a failure.
	ErrMiss = errors.New("cache: key not found")
	// ErrUnavailable reports that the cache could not serve the operation
	// because of a connection, timeout, pool or server failure.
	ErrUnavailable = errors.New("cache: unavailable")
	// ErrClosed reports a use after Close. It is a lifecycle bug, not an
	// outage, so fail-open policies must not hide it.
	ErrClosed = errors.New("cache: closed")
	// ErrInvalidKey reports an empty, oversized or control-character key.
	ErrInvalidKey = errors.New("cache: invalid key")
	// ErrInvalidTTL reports a TTL the server cannot represent.
	ErrInvalidTTL = errors.New("cache: invalid ttl")
	// ErrInvalidNamespace reports a namespace that is empty, too long or
	// contains characters outside the allowed set.
	ErrInvalidNamespace = errors.New("cache: invalid namespace")
	// ErrInvalidDestination reports a Get/Remember destination that is not a
	// non-nil pointer.
	ErrInvalidDestination = errors.New("cache: invalid destination")
)

// Store is the cache contract consumed by the API. Implementations manage
// their own connection pool and lifecycle; a Store must be safe for concurrent
// use by multiple goroutines.
//
// A key is scoped to the store's namespace. Implementations must never delete
// data outside that namespace, and Clear must never use FLUSHDB or FLUSHALL.
type Store interface {
	// Get decodes the value stored at key into dst, which must be a non-nil
	// pointer. It returns ErrMiss when the key does not exist.
	Get(ctx context.Context, key string, dst any) error
	// Set stores value as JSON at key. A zero ttl uses the configured default;
	// NoExpiration stores without expiry; a positive ttl overrides the default.
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	// Delete removes key and reports whether it existed.
	Delete(ctx context.Context, key string) (bool, error)
	// Exists reports whether key exists.
	Exists(ctx context.Context, key string) (bool, error)
	// Expire sets a new TTL on key and reports whether the expiry changed
	// (false for a missing key or when removing an expiry that was already
	// absent). A zero ttl uses the configured default; NoExpiration removes
	// the expiry.
	Expire(ctx context.Context, key string, ttl time.Duration) (bool, error)
	// TTL returns the remaining lifetime of key, NoExpiration for a persistent
	// key or ErrMiss when the key does not exist.
	TTL(ctx context.Context, key string) (time.Duration, error)
	// Clear removes every key in the store's namespace and returns how many
	// were removed. It never touches keys outside the namespace.
	Clear(ctx context.Context) (int64, error)
	// Remember returns the cached value at key, or calls load once, stores its
	// result and decodes it into dst. Concurrent calls for the same key share
	// one load. A loader error is propagated and nothing is stored.
	Remember(ctx context.Context, key string, ttl time.Duration, load func(context.Context) (any, error), dst any) error
	// Hit atomically increments the integer counter at key: a missing key is
	// created with ttl, an existing counter keeps its current ttl. It reports
	// the new count and the key's remaining lifetime. Counters live outside the
	// JSON value space, so they are never written through Set or read through
	// Get. A zero count with a nil error only happens when a fail-open policy
	// degraded an outage; consumers must treat it as "no data, allow".
	Hit(ctx context.Context, key string, ttl time.Duration) (int64, time.Duration, error)
	// WithNamespace returns a view that prefixes every key with namespace,
	// scoping Clear to that subtree. The view shares the parent's connection.
	WithNamespace(namespace string) (Store, error)
	// Ping checks that the cache is reachable.
	Ping(ctx context.Context) error
	// Close releases the connection pool. It is safe to call more than once.
	Close() error
}

// Get reads a value from store into T. It is the typed convenience wrapper
// around Store.Get for call sites that know the stored type.
func Get[T any](ctx context.Context, store Store, key string) (T, error) {
	var value T
	err := store.Get(ctx, key, &value)
	return value, err
}

// Remember returns the cached value at key, or calls load to produce it, caches
// the result and returns it. It is the typed convenience wrapper around
// Store.Remember.
func Remember[T any](ctx context.Context, store Store, key string, ttl time.Duration, load func(context.Context) (T, error)) (T, error) {
	var value T
	err := store.Remember(ctx, key, ttl, func(ctx context.Context) (any, error) {
		return load(ctx)
	}, &value)
	return value, err
}

// ResolveTTL applies the contract rules to an operation TTL: zero selects the
// default, NoExpiration is preserved and a positive value must be at least one
// millisecond. The default itself must also be at least one millisecond.
func ResolveTTL(ttl, defaultTTL time.Duration) (time.Duration, error) {
	switch {
	case ttl == DefaultTTL:
		if defaultTTL < MinTTL {
			return 0, fmt.Errorf("%w: default %s is below %s", ErrInvalidTTL, defaultTTL, MinTTL)
		}
		return defaultTTL, nil
	case ttl == NoExpiration:
		return NoExpiration, nil
	case ttl > 0 && ttl < MinTTL:
		return 0, fmt.Errorf("%w: %s is below %s", ErrInvalidTTL, ttl, MinTTL)
	case ttl > 0:
		return ttl, nil
	default:
		return 0, fmt.Errorf("%w: %s", ErrInvalidTTL, ttl)
	}
}

// ValidateNamespace checks one namespace segment. Namespaces are lowercase,
// start with a letter or digit and may contain letters, digits, dots, hyphens
// and underscores. A colon is reserved as the separator between segments.
func ValidateNamespace(namespace string) error {
	if namespace == "" {
		return fmt.Errorf("%w: empty", ErrInvalidNamespace)
	}
	if len(namespace) > MaxNamespaceLength {
		return fmt.Errorf("%w: %q is longer than %d bytes", ErrInvalidNamespace, namespace, MaxNamespaceLength)
	}
	if !namespacePattern.MatchString(namespace) {
		return fmt.Errorf("%w: %q must match %s", ErrInvalidNamespace, namespace, namespacePattern)
	}
	return nil
}

// ValidateNamespacePath checks a colon-separated namespace path, validating
// every segment. Store.WithNamespace builds nested views with it.
func ValidateNamespacePath(path string) error {
	if path == "" {
		return fmt.Errorf("%w: empty", ErrInvalidNamespace)
	}
	for _, segment := range strings.Split(path, ":") {
		if err := ValidateNamespace(segment); err != nil {
			return err
		}
	}
	return nil
}

// JoinNamespace appends a validated child segment to a validated parent path.
func JoinNamespace(parent, child string) (string, error) {
	if err := ValidateNamespacePath(parent); err != nil {
		return "", err
	}
	if err := ValidateNamespace(child); err != nil {
		return "", err
	}
	return parent + ":" + child, nil
}

// ValidateKey checks a key before it reaches the cache: it must be non-empty,
// at most MaxKeyLength bytes and free of ASCII control characters. A rejected
// key is a programming error, not a cache outage.
func ValidateKey(key string) error {
	if key == "" {
		return fmt.Errorf("%w: empty", ErrInvalidKey)
	}
	if len(key) > MaxKeyLength {
		return fmt.Errorf("%w: %q is longer than %d bytes", ErrInvalidKey, key, MaxKeyLength)
	}
	for _, r := range key {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%w: %q contains a control character", ErrInvalidKey, key)
		}
	}
	return nil
}

var namespacePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// IsUnavailable reports whether err is an outage that a fail-open policy may
// degrade. Invalid keys, invalid TTLs, serialization failures and use after
// close are deliberately excluded.
func IsUnavailable(err error) bool {
	return errors.Is(err, ErrUnavailable)
}
