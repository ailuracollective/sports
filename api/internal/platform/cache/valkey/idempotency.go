package valkey

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

// The scripts make ownership checks and state transitions indivisible.
// A stale worker cannot complete or release a newly acquired reservation.
var completeReservation = redis.NewScript(`
local raw = redis.call('GET', KEYS[1])
if not raw then return 0 end
local record = cjson.decode(raw)
if record.state ~= 'processing' or record.owner ~= ARGV[1] then return 0 end
local completed = cjson.decode(ARGV[2])
completed.fingerprint = record.fingerprint
redis.call('PSETEX', KEYS[1], ARGV[3], cjson.encode(completed))
return 1
`)

var releaseReservation = redis.NewScript(`
local raw = redis.call('GET', KEYS[1])
if not raw then return 0 end
local record = cjson.decode(raw)
if record.state ~= 'processing' or record.owner ~= ARGV[1] then return 0 end
return redis.call('DEL', KEYS[1])
`)

// Idempotency returns a namespace-scoped fail-closed idempotency store.
// It shares the underlying connection pool with the ordinary cache store.
func (s *Store) Idempotency(namespace string) (cache.IdempotencyStore, error) {
	scoped, err := s.WithNamespace(namespace)
	if err != nil {
		return nil, err
	}
	return &idempotencyStore{store: scoped.(*Store)}, nil
}

type idempotencyStore struct{ store *Store }

func (i *idempotencyStore) validate(key, owner string, ttl time.Duration) (string, error) {
	full, err := i.store.key(key)
	if err != nil {
		return "", err
	}
	if owner == "" {
		return "", fmt.Errorf("%w: empty owner", cache.ErrInvalidReservation)
	}
	if ttl < cache.MinTTL {
		return "", fmt.Errorf("%w: idempotency requires a positive ttl", cache.ErrInvalidTTL)
	}
	if i.store.state.closed.Load() {
		return "", cache.ErrClosed
	}
	return full, nil
}

func (i *idempotencyStore) Claim(ctx context.Context, key, owner, fingerprint string, ttl time.Duration) (bool, error) {
	full, err := i.validate(key, owner, ttl)
	if err != nil {
		return false, err
	}
	if fingerprint == "" {
		return false, fmt.Errorf("%w: empty fingerprint", cache.ErrInvalidReservation)
	}
	data, err := json.Marshal(cache.IdempotencyRecord{State: cache.IdempotencyProcessing, Owner: owner, Fingerprint: fingerprint})
	if err != nil {
		return false, err
	}
	opCtx, cancel := i.store.opContext(ctx)
	defer cancel()
	claimed, err := i.store.state.client.SetNX(opCtx, full, data, ttl).Result()
	if err != nil {
		return false, i.store.resultErr(ctx, "idempotency_claim", key, err)
	}
	return claimed, nil
}

func (i *idempotencyStore) Read(ctx context.Context, key string) (cache.IdempotencyRecord, error) {
	var record cache.IdempotencyRecord
	full, err := i.store.key(key)
	if err != nil {
		return record, err
	}
	if i.store.state.closed.Load() {
		return record, cache.ErrClosed
	}
	opCtx, cancel := i.store.opContext(ctx)
	defer cancel()
	raw, err := i.store.state.client.Get(opCtx, full).Bytes()
	if err != nil {
		return record, i.store.resultErr(ctx, "idempotency_read", key, err)
	}
	if err := json.Unmarshal(raw, &record); err != nil {
		return record, fmt.Errorf("cache: decode idempotency record: %w", err)
	}
	if record.State != cache.IdempotencyProcessing && record.State != cache.IdempotencyCompleted {
		return record, fmt.Errorf("%w: unexpected stored state", cache.ErrInvalidReservation)
	}
	return record, nil
}

func (i *idempotencyStore) Complete(ctx context.Context, key, owner string, response cache.IdempotencyRecord, ttl time.Duration) (bool, error) {
	full, err := i.validate(key, owner, ttl)
	if err != nil {
		return false, err
	}
	if response.Status < 100 || response.Status > 599 {
		return false, fmt.Errorf("%w: invalid response status", cache.ErrInvalidReservation)
	}
	// The owner and fingerprint of the original reservation remain authoritative.
	// The caller supplies only the response; Lua retains the original fingerprint.
	response.State = cache.IdempotencyCompleted
	response.Owner = owner
	opCtx, cancel := i.store.opContext(ctx)
	defer cancel()
	// The fingerprint must be preserved from the processing record, not trusted
	// from the caller. Lua performs the merge inside the atomic transition.
	payload, err := json.Marshal(response)
	if err != nil {
		return false, fmt.Errorf("cache: encode idempotency response: %w", err)
	}
	result, err := completeReservation.Run(opCtx, i.store.state.client, []string{full}, owner, string(payload), ttl.Milliseconds()).Int64()
	if err != nil {
		return false, i.store.resultErr(ctx, "idempotency_complete", key, err)
	}
	return result == 1, nil
}

func (i *idempotencyStore) Release(ctx context.Context, key, owner string) (bool, error) {
	full, err := i.store.key(key)
	if err != nil {
		return false, err
	}
	if owner == "" {
		return false, fmt.Errorf("%w: empty owner", cache.ErrInvalidReservation)
	}
	if i.store.state.closed.Load() {
		return false, cache.ErrClosed
	}
	opCtx, cancel := i.store.opContext(ctx)
	defer cancel()
	result, err := releaseReservation.Run(opCtx, i.store.state.client, []string{full}, owner).Int64()
	if err != nil {
		return false, i.store.resultErr(ctx, "idempotency_release", key, err)
	}
	return result == 1, nil
}
