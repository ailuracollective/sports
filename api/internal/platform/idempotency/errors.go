package idempotency

import "errors"

var (
	// ErrInvalidRequest reports a request the service cannot scope or
	// fingerprint: a missing or malformed scope, actor, key, method or route, or
	// a body above the configured limit. It is a caller or client error, not a
	// storage outage.
	ErrInvalidRequest = errors.New("idempotency: invalid request")
	// ErrInvalidResponse reports an operation response that cannot be stored: a
	// status outside 100-599, a body above the configured limit or an unsafe
	// header value.
	ErrInvalidResponse = errors.New("idempotency: invalid response")
	// ErrStorage reports that the reservation store failed. The underlying
	// cache error (for example cache.ErrUnavailable or cache.ErrMiss) stays in
	// the chain so callers can classify the failure.
	ErrStorage = errors.New("idempotency: storage")
)
