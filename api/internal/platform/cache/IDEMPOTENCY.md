# Valkey idempotency storage

This document describes the Valkey-backed idempotency storage contract.
HTTP middleware, request fingerprinting, JSON:API error responses and
OpenAPI route documentation are outside the scope of this storage layer.

## Contract and construction

`cache.IdempotencyStore` is a separate interface from `cache.Store`. The
Valkey adapter exposes `(*valkey.Store).Idempotency(namespace)`, which creates
a namespaced view sharing the existing connection pool.

Create this view once in the composition root and inject the interface into
the HTTP idempotency service. Features must not import the Valkey adapter.

```go
// In the composition root, where valkeyStore is *valkey.Store:
reservations, err := valkeyStore.Idempotency("idempotency")
if err != nil {
    return err
}

// Inject reservations (cache.IdempotencyStore) into the future
// idempotency service; do not call it directly from a Gin handler.
```

## Operations

| Method | Behavior |
| --- | --- |
| `Claim(ctx, key, owner, fingerprint, leaseTTL)` | Atomically creates a processing reservation with `SetNX`. Returns `false, nil` if the key exists. |
| `Read(ctx, key)` | Reads the processing or completed record; an absent/expired key returns `cache.ErrMiss`. |
| `Complete(ctx, key, owner, response, retentionTTL)` | Transitions a processing record to completed only if the owner matches. Preserves the original fingerprint, stores the response and replaces the lease TTL with the retention TTL. |
| `Release(ctx, key, owner)` | Deletes only a processing record owned by the caller. Completed records are never deleted by this operation. |

All keys are scoped to the namespace selected by `Idempotency`. A key and
owner must be nonempty, the fingerprint must be nonempty for `Claim`, and
the lease/retention TTL must be at least one millisecond. Persistent records
are not supported. The response status must be in the HTTP 100–599 range.

Use an unpredictable, unique owner token for each processing attempt. Do not
reuse owner tokens or expose them to clients. The HTTP idempotency service is responsible for request identity and
fingerprint construction.

## Atomicity and concurrency

`Claim` uses the typed `SetNX` operation from `go-redis/v9`.

`Complete` and `Release` use `WATCH` with `TxPipelined`. Each transaction
reads the record, checks that it is still processing and owned by the caller,
then conditionally writes or deletes it. If another client modifies the key
before commit, Valkey aborts the transaction. The adapter retries conflicts
up to five times and returns `cache.ErrUnavailable` if contention persists.

This prevents an expired or superseded owner from completing or releasing a
new owner's reservation. It does **not** make the business operation exactly
once: a handler can finish its database work before `Complete` succeeds, or
the processing lease can expire while work is still running.

## Failure behavior

Idempotency operations are always fail-closed. They do **not** honor the
ordinary cache's `CACHE_FAIL_OPEN` degradation policy. An unavailable Valkey
instance returns `cache.ErrUnavailable`; the caller must not proceed with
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
    // The service must distinguish processing, replay and mismatched payloads.
    _ = record
    return err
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
`Release(ctx, key, owner)` instead. The HTTP service will determine which
outcomes are retained or released.

## Tests

From `api/`:

```sh
make test
make lint
docker compose up -d valkey
make test-cache
```

The integration tests require `CACHE_TEST_ADDR` (configured by
`make test-cache`). They cover ownership checks, completed records,
lease expiration and reacquisition, namespace isolation, concurrent claims
and fail-closed outages.

These commands are the required verification steps; their successful execution
is not asserted by this document.
