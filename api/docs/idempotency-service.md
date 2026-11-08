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
reservation until the lease expires. The middleware detaches the request
context with `context.WithoutCancel` before calling the service, so a client
that hangs up mid-request cannot cancel the store calls: the response of a
handler that completed is still retained and a retry replays it.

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

No route mounts the middleware by default. The routes that opt in are listed
in [Protected routes in Sports](#protected-routes-in-sports).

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

`api/idempotency_integration_test.go` assembles the production graph
(`buildRouter`) over an isolated SQLite database and a real Valkey store. It
signs in an administrator, then exercises the protected routes for replay,
mismatch, concurrent conflict, expiry and outage. It is skipped unless
`CACHE_TEST_ADDR` is set:

```sh
cd api
docker compose up -d valkey
CACHE_TEST_ADDR=127.0.0.1:6379 CACHE_TEST_PASSWORD=sports-dev CACHE_TEST_DB=15 \
  go test . -run TestIntegration -count=1 -v
```

## Protected routes in Sports

Four administration mutations mount `web.Idempotent`, each with its own scope:

| Operation | Scope | Handler |
| --- | --- | --- |
| `POST /api/admin/permissions` | `admin.permissions.create` | `AccessHandler.CreatePermission` |
| `POST /api/admin/roles` | `admin.roles.create` | `AccessHandler.CreateRole` |
| `DELETE /api/admin/permissions/{id}` | `admin.permissions.delete` | `AccessHandler.DeletePermission` |
| `DELETE /api/admin/roles/{id}` | `admin.roles.delete` | `AccessHandler.DeleteRole` |

The middleware runs after `RequireAuth` and after `RequirePermission`: an
unauthenticated caller still gets `401`, an unauthorised one still gets `403`,
and neither needs a key. Only an authorised side effect claims a reservation.

### Why these four

The selection came from the handlers' side effects, not from HTTP verbs:

- A `POST` create would answer `409` on retry (duplicate name, or duplicate
  client-generated id). Replaying the stored `201` keeps a double submit
  indistinguishable from one submit.
- A `DELETE` would answer `404` on retry after the first success. Replaying the
  stored `204` keeps a retry successful.
- `POST /api/auth/logout` and `POST /api/auth/password/change` revoke the
  credential used to call them, so a retry fails `RequireAuth` before the
  middleware could replay. They are not eligible.
- `POST /api/auth/register`, `login`, `refresh`, `password/forgot` and
  `password/reset` are unauthenticated, so there is no actor to scope a key to.
- The `PUT` sync routes (`/users/{id}/roles`, `/users/{id}/permissions`,
  `/roles/{id}/permissions`) replace the whole set and the `PATCH` routes merge
  attributes: a repeat already produces the same state, so requiring a key
  would only break existing clients.
- All `GET` routes stay unchanged.

### Configuration

`config.Load` parses and validates the four `IDEMPOTENCY_*` variables before
the service is built; a non-positive TTL or size limit stops startup. The
composition root maps them to `idempotency.Options` in `function.go`, and the
environment defaults mirror the package constants:

| Variable | Default | Maps to |
| --- | --- | --- |
| `IDEMPOTENCY_LEASE_TTL` | `30s` | `Options.LeaseTTL` |
| `IDEMPOTENCY_RETENTION_TTL` | `24h` | `Options.RetentionTTL` |
| `IDEMPOTENCY_MAX_REQUEST_BODY_BYTES` | `1048576` | `Options.MaxRequestBodyBytes` |
| `IDEMPOTENCY_MAX_RESPONSE_BODY_BYTES` | `65536` | `Options.MaxResponseBodyBytes` |

The environment defaults mirror the `idempotency.Default*` constants; the
config test keeps both in sync. Production always passes the parsed values,
while a zero `Options` field selects the service default for tests that build
the service directly.

### Keys, TTL and replay

The client generates the key and must resend the same value for every retry of
the same logical request; the middleware never invents one. The key is hashed
with the scope and the authenticated actor before storage, so the same key on
another endpoint or by another actor is independent. The fingerprint covers
the method, the canonical route and the body bytes: a retry must resend the
body byte for byte, and JSON key order or whitespace changes are a different
request.

A retained response is replayable for `IDEMPOTENCY_RETENTION_TTL`; an
in-progress claim blocks duplicates for `IDEMPOTENCY_LEASE_TTL`. When the
retention TTL elapses the operation can run again, so retention bounds the
retry window, not the business uniqueness.

The two `DELETE` routes have no body, and their identity is the canonical route
(`/api/admin/permissions/:id`), so two deletes that differ only by `{id}` are
indistinguishable to the fingerprint. A client must use a distinct key for each
resource: reusing a key across two ids replays the first response and leaves
the second resource untouched. Mismatch detection covers the body, so it cannot
catch a different `{id}`.

### Failure handling

The route fails closed:

| Situation | Answer |
| --- | --- |
| Missing key | `400 idempotency_key_required` |
| Invalid key | `400 invalid_idempotency_key` |
| Identical request still running | `409 idempotency_in_progress` |
| Key reused for different content | `422 idempotency_key_reused` |
| Valkey unavailable | `503 idempotency_unavailable`, handler did not run |
| Any other storage failure | `500 internal_error`, handler did not run |

The operation runs only after a successful claim. Failures after the handler
succeeded never turn the successful response into an error: the reservation is
released, the response passes through with `Retained == false`, and the client
may retry later. `CACHE_FAIL_OPEN` does not apply here: idempotency always
fails closed on an unavailable store.

### Limits and operating assumptions

- **Best effort, not exactly-once.** Idempotency narrows a retry window; it
  does not make a side effect transactional.
- **No atomicity with SQLite.** The business write and the Valkey response are
  separate commits. A crash between the SQLite commit and the Valkey completion
  leaves the side effect applied but unreplayable: the client's retry runs the
  handler again and gets the duplicate-name `409` (or a second delete `404`).
  That is the documented response-storage failure window.
- **Valkey persistence.** Replay depends on the reservation surviving in
  Valkey for the retention TTL. Run Valkey with the persistence and eviction
  policy the deployment needs; a restart that loses reservations only shortens
  the replay window, it never replays the wrong response.
- **One backend instance is the operating assumption.** SQLite is local to an
  instance; a response replayed by a different instance could describe a row
  that instance's database does not share. Keep one API instance while this
  assumption holds.
- **Future scale-out.** Before running multiple instances, move the business
  database to a shared store (and confirm one logical writer per resource), then
  the Valkey reservation is already shared across instances because every
  instance points at the same server and namespace. The key, scope and
  fingerprint are process-independent, so the decision logic needs no change.

