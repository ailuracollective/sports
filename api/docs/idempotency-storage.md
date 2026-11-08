# Idempotency storage contract

This document describes the provider-neutral idempotency storage contract.
HTTP middleware, request fingerprinting, JSON:API error responses and
OpenAPI route documentation are outside the scope of this storage layer.

## Contract and construction

`cache.IdempotencyStore` is a separate interface from `cache.Store`.
`cache.IdempotencyProvider` is the provider-neutral factory for obtaining a
namespace-scoped store. Consumers depend only on `cache.IdempotencyStore`.
The composition root is
responsible for constructing the selected storage adapter, applying the
namespace and injecting the resulting interface into the idempotency service.
Application services and handlers must not import a storage provider.

A consumer receives the interface through dependency injection:

```go
type Service struct {
    reservations cache.IdempotencyStore
}

func NewService(reservations cache.IdempotencyStore) *Service {
    return &Service{reservations: reservations}
}
```

The composition root may receive a `cache.IdempotencyProvider` to create the
scoped store without depending on a concrete provider:

```go
func BuildReservations(provider cache.IdempotencyProvider) (cache.IdempotencyStore, error) {
    return provider.Idempotency("idempotency")
}
```

The adapter-specific initialization belongs in the composition root, not in
the consuming service.

## Lifecycle validation

The reusable `idempotency.Definition()` registers `processing → completed`
via the existing `statemachine.Registry`. The application layer can use
`idempotency.Lifecycle.CanComplete(record.State)` to validate the transition
before invoking `cache.IdempotencyStore.Complete`. The FSM is an in-memory
pre-check; the storage adapter must still verify the persisted state and owner
atomically. A claim creates `processing`; release or expiry removes the record,
so neither is modeled as a persisted FSM transition. The reusable
[Idempotency service](idempotency-service.md) wires this pre-check into request
orchestration.

## Operations

| Method | Behavior |
| --- | --- |
| `Claim(ctx, key, owner, fingerprint, leaseTTL)` | Atomically creates a processing reservation. Returns `false, nil` if the key exists. |
| `Read(ctx, key)` | Reads the processing or completed record; an absent/expired key returns `cache.ErrMiss`. |
| `Complete(ctx, key, owner, response, retentionTTL)` | Transitions a processing record to completed only if the owner matches. Preserves the original fingerprint, stores the response and replaces the lease TTL with the retention TTL. |
| `Release(ctx, key, owner)` | Deletes only a processing record owned by the caller. Completed records are never deleted by this operation. |

All keys are scoped to the namespace configured by the composition root. A key and
owner must be nonempty, the fingerprint must be nonempty for `Claim`, and
the lease/retention TTL must be at least one millisecond. Persistent records
are not supported. The response status must be in the HTTP 100–599 range.

Use an unpredictable, unique owner token for each processing attempt. Do not
reuse owner tokens or expose them to clients. The HTTP idempotency service is responsible for request identity and
fingerprint construction.

## Atomicity and concurrency

`Claim` must allow at most one successful owner for a key during its lease.
`Complete` and `Release` must verify ownership and processing state
atomically, so an expired or superseded owner cannot modify another owner's
reservation. The implementation may retry concurrency conflicts, but must
report an error when it cannot safely complete the operation.

This contract does **not** make the business operation exactly once: a
handler can finish its database work before `Complete` succeeds, or the
processing lease can expire while work is still running.

## Failure behavior

Idempotency operations are always fail-closed. They do **not** honor the
ordinary cache's `CACHE_FAIL_OPEN` degradation policy. An unavailable storage
provider returns `cache.ErrUnavailable`; the caller must not proceed with
the protected operation as if the claim succeeded.

Invalid keys, TTLs, owners, stored records and lifecycle errors remain
visible to callers. A missing record returns `cache.ErrMiss`, while an
ownership mismatch returns `false, nil`.

Do not log owner tokens, fingerprints, raw request bodies or stored response
bodies. A completed response can contain sensitive data; retention and access
control must be chosen accordingly.

## Example: storage lifecycle

```go
ctx := context.Background()
owner := "unique-random-token-for-this-attempt"
key := "request-scope-digest"
fingerprint := "canonical-request-digest"

claimed, err := reservations.Claim(ctx, key, owner, fingerprint, 30*time.Second)
if err != nil {
    return err // fail closed
}
if !claimed {
    record, err := reservations.Read(ctx, key)
    if err != nil {
        return err // fail closed; cache.ErrMiss means the lease already expired
    }
    if record.Fingerprint != fingerprint {
        // Same key, different payload: reject instead of replaying.
        return fmt.Errorf("idempotency: fingerprint mismatch")
    }
    switch record.State {
    case cache.IdempotencyCompleted:
        // Replay record.Status, record.Headers and record.Body.
        return nil
    case cache.IdempotencyProcessing:
        // The original attempt is still running: retry later or answer 409.
        return fmt.Errorf("idempotency: request in progress")
    default:
        return fmt.Errorf("idempotency: unknown record state %q", record.State)
    }
}

// After the protected handler has produced a response:
saved, err := reservations.Complete(ctx, key, owner, cache.IdempotencyRecord{
    Status: 201,
    Headers: map[string]string{"Content-Type": "application/vnd.api+json"},
    Body: []byte(`{"data":{"type":"teams","id":"123"}}`),
}, 24*time.Hour)
if err != nil {
    return err
}
if !saved {
    // The reservation expired or changed owner; never overwrite its successor.
}
```

For a handler failure where no response should be retained, call
`Release(ctx, key, owner)` instead. The reusable [Idempotency
service](idempotency-service.md) applies the policy: 2xx responses are retained,
every other outcome is released.

## Tests

From `api/`:

```sh
make test
make lint
docker compose up -d valkey
make test-cache
```

The Valkey adapter's integration tests require `CACHE_TEST_ADDR` (configured by
`make test-cache`). They cover ownership checks, completed records,
lease expiration and reacquisition, namespace isolation, concurrent claims
and fail-closed outages.

These commands are the required verification steps; their successful execution
is not asserted by this document.
