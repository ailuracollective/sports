package cache

import (
	"context"
	"errors"
	"time"
)

// ErrInvalidReservation reports an invalid owner token or record.
var ErrInvalidReservation = errors.New("cache: invalid idempotency reservation")

// IdempotencyState describes the stored request lifecycle.
type IdempotencyState string

// IdempotencyState values an IdempotencyRecord can hold.
const (
	IdempotencyProcessing IdempotencyState = "processing"
	IdempotencyCompleted  IdempotencyState = "completed"
)

// IdempotencyRecord is a stored request reservation or completed response.
// Owner must be an unpredictable per-attempt token; it is never sent to clients.
type IdempotencyRecord struct {
	State       IdempotencyState  `json:"state"`
	Owner       string            `json:"owner"`
	Fingerprint string            `json:"fingerprint"`
	Status      int               `json:"status,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Body        []byte            `json:"body,omitempty"`
}

// IdempotencyProvider constructs a namespace-scoped idempotency store.
// It is separate from Store so cache implementations without atomic
// reservation support do not have to expose this capability.
type IdempotencyProvider interface {
	Idempotency(namespace string) (IdempotencyStore, error)
}

// IdempotencyStore provides atomic, fail-closed request reservation operations.
// It is deliberately separate from Store so existing cache consumers and fakes
// do not acquire additional methods. All keys are namespace-scoped.
type IdempotencyStore interface {
	// Claim reserves an absent key for owner and returns true. A present key
	// is never modified, and returns false regardless of its state.
	Claim(ctx context.Context, key, owner, fingerprint string, ttl time.Duration) (bool, error)
	// Renew extends a processing lease only while owner still holds it. A
	// missing, completed or replaced reservation returns false.
	Renew(ctx context.Context, key, owner string, ttl time.Duration) (bool, error)
	// Read returns ErrMiss when a reservation is absent or expired.
	Read(ctx context.Context, key string) (IdempotencyRecord, error)
	// Complete replaces a processing reservation only if owner matches, and
	// starts the completed response TTL. A lost or replaced claim returns false.
	Complete(ctx context.Context, key, owner string, response IdempotencyRecord, ttl time.Duration) (bool, error)
	// Release removes a processing reservation only if owner matches.
	// Completed records cannot be released through this operation.
	Release(ctx context.Context, key, owner string) (bool, error)
}
