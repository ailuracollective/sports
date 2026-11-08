# Idempotency service

`sports` can record and replay the HTTP outcome of an operation so a retried or
double-submitted request runs at most once. The reusable service lives in
`internal/platform/idempotency`; it depends on the provider-neutral
`cache.IdempotencyStore` contract and imports no HTTP framework, so it can be
tested without Gin. The Gin middleware that exposes it over HTTP lives in
`internal/platform/web/idempotency.go` and is described in
[Gin middleware](#gin-middleware).

The storage contract, its atomicity guarantees and its failure behavior are
documented in [Idempotency storage contract](idempotency-storage.md). This
document covers the layer above it: request identity, the decision, and which
response data is retained.

## Decisions

| Situation | Decision | Effect |
| --- | --- | --- |
| First request for the scoped key | `DecisionExecuted` | The operation runs once. Its response is retained when it is successful. |
| Same request after completion | `DecisionReplayed` | The stored status, headers and body are returned; the operation does not run. |
| Same request while the first is running | `DecisionConflict` | The operation does not run; the caller answers that the request is in progress. |
| Same scoped key, different request | `DecisionMismatch` | The operation does not run and the stored response is never replayed. |

The fingerprint is compared before the stored state, so a reused key with a
different request is always a mismatch, whether the original request is still
running or already completed.

## Request identity

`idempotency.Request` carries the request identity:

| Field | Meaning | Rules |
| --- | --- | --- |
| `Scope` | Protected endpoint, for example `teams.create`. | A cache namespace: lowercase, at most 64 bytes, starting with a letter or digit. |
| `Actor` | Authenticated principal that owns the key. | Required. 1–256 printable ASCII bytes without spaces. |
| `Key` | Idempotency key sent by the client. | 1–255 printable ASCII bytes without spaces. |
| `Method` | HTTP method. | Uppercase ASCII letters, at most 16 bytes. |
| `Route` | Canonical route pattern, for example `/api/teams/:id`. | Starts with `/`, at most 512 printable ASCII bytes. Never the concrete path. |
| `Body` | Raw request body. | At most the configured request body limit (1 MiB by default). |

Scope, actor and key select the reservation. They are hashed into
`v1-<sha256>` before reaching storage, so the raw client key is never persisted
or logged, and the same key used on another endpoint or by another actor is an
independent request. Method, route and body produce the fingerprint: the
uppercased method, the canonical route and a SHA-256 of the body, in a
length-prefixed, versioned encoding. Actor and scope are deliberately absent
from the fingerprint because they already select the reservation.

The fingerprint is deterministic across processes. Equivalent requests must
send the body byte for byte; a different JSON key order or whitespace is a
different request.

## Retention and replay

Only successful responses are retained:

- A 2xx response is stored and replayed.
- Every other status (3xx, 4xx, 5xx) releases the reservation, so a retry runs
  the operation again. Errors are either transient or cheap to recompute.
- An operation that returns an error releases the reservation and the error is
  returned unchanged.

Retained data is bounded and selected:

- The retained response body is limited to 64 KiB by default. A larger
  successful body is not stored (`Retained == false`); unsuccessful responses
  are released whatever their size.
- Only `Content-Type`, `Content-Language`, `Location` and `Link` are retained,
  as single values. Cookies, credentials, caching directives and hop-by-hop
  headers are dropped before storage.
- A retained header value is limited to 2048 bytes and must not contain control
  characters.
- The completed response is kept for the retention TTL (24 hours by default);
  the in-progress reservation uses the lease TTL (30 seconds by default).

This is a best-effort guarantee, not exactly-once execution. Once the
operation succeeds, the service never returns an error: every failure after
that point — a status outside 100-599, an oversized body, an unsafe header, a
lifecycle pre-check failure, a lost reservation or a failed `Complete` —
releases the reservation and returns `DecisionExecuted` with `Retained ==
false`, and the failure is logged. Failing the request instead would invite
the client to retry a side effect that already happened. A later retry can
execute the operation again. Likewise, a handler that panics leaves its
reservation until the lease expires.

## Errors

| Error | When |
| --- | --- |
| `ErrInvalidRequest` | Missing or malformed scope, actor, key, method or route; oversized body; nil operation. The store is not touched. |
| `ErrInvalidResponse` | A status outside 100-599, an oversized retained body or an unsafe header. A live response with these problems only degrades replay (`Retained == false`); a stored response with them fails the replay wrapped in `ErrStorage`. |
| `ErrStorage` | The reservation store failed, or the stored response can no longer be accepted. The underlying `cache.ErrMiss`, `cache.ErrUnavailable` or `ErrInvalidResponse` stays in the error chain. |

Reservation operations fail closed: the operation never runs without a
successful claim, and a claim or read failure is returned as `ErrStorage`. When
a reservation expires between `Claim` and `Read`, the service retries the claim
a bounded number of times and then reports `ErrStorage` wrapping
`cache.ErrMiss`. Release, retention and completion failures after the operation
ran are logged and do not mask its outcome.

## Wiring it

The composition root builds the lifecycle once, before requests can be served:

```go
registry := statemachine.NewRegistry()
if err := registry.Register(idempotency.Definition()); err != nil {
    return nil, err
}
registry.Freeze()
machines, err := looplab.NewService(registry)
if err != nil {
    return nil, err
}
lifecycle, err := idempotency.NewLifecycle(machines)
if err != nil {
    return nil, err
}
reservations, err := provider.Idempotency("idempotency")
if err != nil {
    return nil, err
}
service, err := idempotency.NewService(reservations, lifecycle, idempotency.Options{})
if err != nil {
    return nil, err
}
```

Then one protected request is classified with a single call:

```go
result, err := service.Execute(ctx, idempotency.Request{
    Scope:  "teams.create",
    Actor:  subject.ID,
    Key:    idempotencyKey,
    Method: request.Method,
    Route:  "/api/teams",
    Body:   body,
}, func(ctx context.Context) (idempotency.Response, error) {
    return runProtectedOperation(ctx)
})
if err != nil {
    return err // fail closed
}
switch result.Decision {
case idempotency.DecisionReplayed:
    // Answer with result.Response.Status, Headers and Body.
case idempotency.DecisionConflict:
    // Answer that the request is in progress.
case idempotency.DecisionMismatch:
    // Reject the reused key without replaying anything.
case idempotency.DecisionExecuted:
    // Answer with the response produced by runProtectedOperation.
}
```

The status codes, error documents and the Gin middleware are documented in
[Gin middleware](#gin-middleware); route selection and the OpenAPI contract
belong to the endpoint integration that opts in. Do not log the idempotency key,
the actor, the fingerprint or the request or response bodies. Decision logs
carry only the decision and the endpoint scope; failure logs carry the storage
error, which the Valkey adapter writes with the scoped digest key
(`v1-<sha256>`), never the raw client key.

## Gin middleware

`web.Idempotent` mounts the service on one protected route. It is opt-in: the
shared router never installs it, and an endpoint that does not mount it keeps
its previous behavior and needs no key. Mount it after `RequireAuth`, because
the actor is the authenticated subject:

```go
idempotent, err := web.Idempotent(service, web.IdempotencyConfig{Scope: "teams.create"})
if err != nil {
    return nil, err
}
protected.POST("/teams", idempotent, handler.Create)
```

`Scope` names the endpoint and must be a valid cache namespace; it is validated
once, when the middleware is built, so a composition error fails at startup.
`IdempotencyConfig.Actor` overrides the subject lookup for a caller that owns a
different stable principal; leave it nil for the standard wiring. A route
without a subject fails closed with a logged 500, because anonymous requests
cannot opt in.

The client sends `Idempotency-Key`. The middleware validates it with the same
rules `Request.validate` applies (1–255 printable ASCII bytes without spaces),
reads the body within `MaxRequestBodyBytes`, restores it for the handler, and
passes the canonical route (`c.FullPath()`) to the service. A missing header is
400 `idempotency_key_required`; a repeated, invalid or oversized value is 400
`invalid_idempotency_key`.

| Decision | HTTP answer |
| --- | --- |
| `DecisionExecuted` | The handler's response passes through unchanged. |
| `DecisionReplayed` | The stored status, body and allowlisted headers are written; the handler does not run. |
| `DecisionConflict` | 409 `idempotency_in_progress`. |
| `DecisionMismatch` | 422 `idempotency_key_reused`. |
| `ErrStorage` wrapping `cache.ErrUnavailable` | 503 `idempotency_unavailable`. |
| Any other service error | Logged 500 `internal_error`. |

Every error answer is a JSON:API error document written with `web.Error`, so the
API keeps one error format. The protected handler never runs for those answers.

The response is captured by teeing `gin.ResponseWriter`: the client receives the
handler's bytes as they are written, while a bounded copy is kept for the
service. A body above `MaxResponseBodyBytes` keeps one extra byte, so the
service releases it as unretainable instead of storing a truncated response. The
original writer is restored with `defer`, so a panic reaches `web.Recovery` with
the writer it expects and leaves the reservation to expire with its lease.

Only the service's allowlist is replayed: `Content-Type`, `Content-Language`,
`Location` and `Link`. Cookies, credentials, caching directives, hop-by-hop
headers and headers of the current request (`X-Request-ID`, CORS) are not stored
and never overwrite the live response.

No route mounts the middleware yet; endpoint selection belongs to the follow-up
integration.

## Options

| Option | Default | Purpose |
| --- | --- | --- |
| `LeaseTTL` | 30s | How long an in-progress reservation blocks identical requests. |
| `RetentionTTL` | 24h | How long a completed response stays replayable. |
| `MaxRequestBodyBytes` | 1 MiB | Fingerprinted body limit. |
| `MaxResponseBodyBytes` | 64 KiB | Stored response body limit. |
| `Logger` | disabled | Receives decision and failure events. |

Persistent reservations are rejected: both TTLs must be positive and expire.

## Tests

```sh
cd api
go test ./internal/platform/idempotency
go test ./internal/platform/web -run Idempotent
```

The service tests use a fake `cache.IdempotencyStore` and cover the decision
table, concurrent identical and conflicting requests, storage failures,
retention rules and log redaction. The middleware tests use `httptest` against
an assembled Gin router and cover status and body replay, safe-header
selection, concurrency, mismatch, missing and invalid keys, fail-closed
storage errors, response-writer edge cases, oversized bodies, unprotected
routes and request-context preservation.
