package idempotency

import "errors"

var (
	// ErrInvalidRequest reports a request the service cannot scope or
	// fingerprint: a missing or malformed scope, actor, key, method or route, or
	// a body above the configured limit. It is a caller or client error, not a
	// storage outage.
	ErrInvalidRequest = errors.New("idempotency: invalid request")
	// ErrInvalidResponse reports a response the retention policy cannot accept:
	// a status outside 100-599, a body above the configured limit or an unsafe
	// header value. A live response with these flaws only degrades replay
	// (Retained == false, never an error); a stored response with them fails
	// the replay wrapped in ErrStorage.
	ErrInvalidResponse = errors.New("idempotency: invalid response")
	// ErrStorage reports that the reservation store failed, or that the stored
	// response can no longer be accepted. The underlying cache error (for
	// example cache.ErrUnavailable, cache.ErrMiss or ErrInvalidResponse) stays
	// in the chain so callers can classify the failure.
	ErrStorage = errors.New("idempotency: storage")
)
