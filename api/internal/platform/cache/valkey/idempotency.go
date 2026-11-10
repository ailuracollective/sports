package valkey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

// Idempotency returns a namespace-scoped fail-closed idempotency store.
// It shares the underlying connection pool with the ordinary cache store.
func (s *Store) Idempotency(namespace string) (cache.IdempotencyStore, error) {
	scoped, err := s.WithNamespace(namespace)
	if err != nil {
		return nil, err
	}
	view, ok := scoped.(*Store)
	if !ok {
		return nil, fmt.Errorf("cache: idempotency requires a *valkey.Store, got %T", scoped)
	}
	return &idempotencyStore{store: view}, nil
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

// Renew atomically extends an owned processing reservation without replacing its payload.
func (i *idempotencyStore) Renew(ctx context.Context, key, owner string, ttl time.Duration) (bool, error) {
	full, err := i.validate(key, owner, ttl)
	if err != nil {
		return false, err
	}
	opCtx, cancel := i.store.opContext(ctx)
	defer cancel()
	const maxAttempts = 5
	for attempt := 0; attempt < maxAttempts; attempt++ {
		renewed := false
		err := i.store.state.client.Watch(opCtx, func(tx *redis.Tx) error {
			raw, err := tx.Get(opCtx, full).Bytes()
			if errors.Is(err, redis.Nil) {
				return nil
			}
			if err != nil {
				return err
			}
			var record cache.IdempotencyRecord
			if err := json.Unmarshal(raw, &record); err != nil {
				return fmt.Errorf("%w: decode stored record: %v", cache.ErrInvalidReservation, err)
			}
			if record.State != cache.IdempotencyProcessing || record.Owner != owner {
				return nil
			}
			_, err = tx.TxPipelined(opCtx, func(pipe redis.Pipeliner) error {
				pipe.PExpire(opCtx, full, ttl)
				return nil
			})
			if err == nil {
				renewed = true
			}
			return err
		}, full)
		if errors.Is(err, redis.TxFailedErr) {
			continue
		}
		if err != nil {
			if errors.Is(err, cache.ErrInvalidReservation) {
				return false, err
			}
			return false, i.store.resultErr(ctx, "idempotency_renew", key, err)
		}
		return renewed, nil
	}
	return false, fmt.Errorf("%w: idempotency_renew transaction conflict", cache.ErrUnavailable)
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
		return record, fmt.Errorf("%w: decode stored record: %v", cache.ErrInvalidReservation, err)
	}
	if record.State != cache.IdempotencyProcessing && record.State != cache.IdempotencyCompleted {
		return record, fmt.Errorf("%w: unexpected stored state", cache.ErrInvalidReservation)
	}
	return record, nil
}

// transition uses WATCH to atomically verify ownership before updating a
// reservation. Concurrent modifications abort the transaction.
func (i *idempotencyStore) transition(ctx context.Context, key, full, owner, operation string, response *cache.IdempotencyRecord, ttl time.Duration) (bool, error) {
	opCtx, cancel := i.store.opContext(ctx)
	defer cancel()
	const maxAttempts = 5
	for attempt := 0; attempt < maxAttempts; attempt++ {
		changed := false
		err := i.store.state.client.Watch(opCtx, func(tx *redis.Tx) error {
			raw, err := tx.Get(opCtx, full).Bytes()
			if errors.Is(err, redis.Nil) {
				return nil
			}
			if err != nil {
				return err
			}
			var current cache.IdempotencyRecord
			if err := json.Unmarshal(raw, &current); err != nil {
				return fmt.Errorf("%w: decode stored record: %v", cache.ErrInvalidReservation, err)
			}
			if current.State != cache.IdempotencyProcessing || current.Owner != owner {
				return nil
			}
			_, err = tx.TxPipelined(opCtx, func(pipe redis.Pipeliner) error {
				if response == nil {
					pipe.Del(opCtx, full)
				} else {
					completed := *response
					completed.State = cache.IdempotencyCompleted
					completed.Owner = owner
					completed.Fingerprint = current.Fingerprint
					payload, err := json.Marshal(completed)
					if err != nil {
						return fmt.Errorf("%w: encode response: %v", cache.ErrInvalidReservation, err)
					}
					pipe.Set(opCtx, full, payload, ttl)
				}
				return nil
			})
			if err == nil {
				changed = true
			}
			return err
		}, full)
		if errors.Is(err, redis.TxFailedErr) {
			continue
		}
		if err != nil {
			if errors.Is(err, cache.ErrInvalidReservation) {
				return false, err
			}
			return false, i.store.resultErr(ctx, operation, key, err)
		}
		return changed, nil
	}
	return false, fmt.Errorf("%w: %s transaction conflict", cache.ErrUnavailable, operation)
}

func (i *idempotencyStore) Complete(ctx context.Context, key, owner string, response cache.IdempotencyRecord, ttl time.Duration) (bool, error) {
	full, err := i.validate(key, owner, ttl)
	if err != nil {
		return false, err
	}
	if response.Status < 100 || response.Status > 599 {
		return false, fmt.Errorf("%w: invalid response status", cache.ErrInvalidReservation)
	}
	return i.transition(ctx, key, full, owner, "idempotency_complete", &response, ttl)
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
	return i.transition(ctx, key, full, owner, "idempotency_release", nil, 0)
}
