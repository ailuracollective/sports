# HTTP idempotency middleware

## Specs

- **S1** — From issue #26: "Expose the idempotency service through a Gin
  middleware that follows the agreed HTTP response contract while preserving
  existing API behavior." The issue scope asks to "Parse and validate
  `Idempotency-Key` on protected routes", "Invoke the service before the handler
  and capture an eligible completed response for later replay", "Return
  JSON:API errors for missing keys (400), in-progress requests (409), mismatched
  fingerprints (422) and unavailable Valkey (503)", and "Replay stored status,
  body and safe response headers; preserve request context and existing logging
  conventions."
- **S2** — Existing conventions read before writing: `api/AGENTS.md`,
  `.agents/organization-conventions.md`, the shared `web` middleware
  (`RequireAuth`, `RateLimit`, `RequestID`, `RequestLogger`, `Recovery`), the
  JSON:API documents built with `web.Error` and `[DataDog/jsonapi]`, the
  `idempotency.Service` decision contract from #25 and `cache.ErrUnavailable`.
  Everything is written in English.
- **S3** — The middleware is opt-in per route and runs after `RequireAuth`. It is
  never installed globally: an endpoint that does not mount it keeps its
  previous behavior and needs no idempotency key.
- **S4** — The client sends `Idempotency-Key`. A missing header is a 400
  `idempotency_key_required`; a malformed, duplicated or oversized value is a
  400 `invalid_idempotency_key`. The key rules stay owned by the service
  (`idempotency.ValidateKey`), not copied into the HTTP layer.
- **S5** — The actor is the subject `RequireAuth` stored (`web.SubjectFrom`); a
  caller may inject another stable principal through `IdempotencyConfig.Actor`.
  A route without a subject fails closed with a logged 500: it is a wiring
  error, because anonymous requests cannot opt in.
- **S6** — The middleware reads the request body once within the service's
  fingerprint limit, restores it for the handler, and gives the service the raw
  bytes plus the canonical route (`c.FullPath()`), never the concrete path. The
  service owns the fingerprint.
- **S7** — Decisions map to the HTTP contract: an executed request passes the
  handler's response through; a replay writes the stored status, body and
  allowlisted headers without running the handler; an in-progress equivalent is
  409 `idempotency_in_progress`; a reused key with different content is 422
  `idempotency_key_reused`; `cache.ErrUnavailable` is 503
  `idempotency_unavailable`; every other storage failure is a logged 500. No
  error or replay decision reaches the protected handler.
- **S8** — Capture is a tee over `gin.ResponseWriter`: the client receives the
  handler's response unchanged while a bounded copy is kept for the service. A
  body above `Service.MaxResponseBodyBytes` keeps one extra byte, so the service
  rejects it as unretainable instead of storing a truncated response. The
  original writer is restored with `defer`, so a panicking handler reaches
  `Recovery` with the writer it expects; the lease then expires as documented.
- **S9** — The middleware preserves the request context: the handler runs on the
  original request and its context, and no new request is built. Failures and
  wiring errors are logged through the zerolog global without keys, actors,
  bodies, fingerprints or header values.
- **S10** — Tests use `httptest` against an assembled Gin router, an in-memory
  `cache.IdempotencyStore` and the real service and lifecycle: status and body
  replay, safe-header selection, concurrency, mismatch, missing and invalid
  keys, storage failures, writer edge cases (implicit status, 204, repeated
  `WriteHeader`, `WriteString`, oversized bodies), unprotected routes and
  request-context preservation.
- **S11** — Documentation in the same change: the idempotency service guide
  gains the HTTP contract, the API README states the middleware exists and no
  route opts in yet, and this record carries the tasks and log.

## Tasks

- **T1** — ODD record and Engram mirror. ✅ this record.
- **T2** — Middleware and the service accessors it needs.
  `api/internal/platform/web/idempotency.go`,
  `api/internal/platform/idempotency/{request,service}.go`. ✅ `f70a687`.
- **T3** — `httptest` coverage. `api/internal/platform/web/idempotency_test.go`.
  ✅ `f70a687`.
- **T4** — Documentation: `api/docs/idempotency-service.md` and the API README.
  ✅ `f70a687`.
- **T5** — `make format`, `make lint`, `make test` and
  `go test -race -count=5 ./internal/platform/web -run Idempotent`; RDD assess
  after the commit. ✅ verified locally; see L6.

## Log

- **L1** — Original request: the user supplied only the URL of issue #26,
  "feat: expose opt-in Gin idempotency middleware", in the
  `ailuracollective/sports` repository.
- **L2** — Authorization: the issue started as `status/needs-review`; the user
  chose "Implement and open a draft PR", so the issue moved to `status/ready`
  and `status/in-progress` before any code was written.
- **L3** — Naming: the middleware is `web.Idempotent`, matching the existing
  `RateLimit`, `RequireAuth` and `RequirePermission` constructors. It lives in
  `internal/platform/web` because the `idempotency` package deliberately imports
  no HTTP framework.
- **L4** — Routing: `Ruta: inline (trigger: none)` for T2–T4. The change is one
  cohesive behavior unit; no delegated writer applied, and the middleware is the
  only place that knows the Gin conventions it must follow.
- **L5** — Delivery: one PR. The change is a single behavior unit (middleware,
  tests and contract docs cannot land independently), so it exceeds the 400-line
  review budget as a whole; the honest slicing pass found no cohesive split and
  the PR records the overage as a `size:exception` recommendation.
- **L6** — Verification: `make format` and `make lint` pass; `make test` passes;
  `go test -race -count=5 ./internal/platform/web -run Idempotent` passes;
  focused coverage is 73.0% for the `web` package and 94.4% for
  `idempotency`. The repository-wide checks ran from the root with
  `GOCACHE=/tmp/sports-go-cache` because the harness sandbox blocks the default
  Go build cache outside the workspace; no repository file changes for that.
- **L7** — RDD: the post-commit notice reported `review_due=high_risk`; the
  branch assessment against the previous boundary
  (`assess --base-ref 60bc2a1 --committed-only`) returned `review_due=false`
  with `review_due_reason=under_budget` (medium risk, 7 paths, 1240 changed
  lines). The generic `review start` for committed work requires the negotiated
  contract plus a consent relay, so no receipt was fabricated and no human
  consent was presumed; the discrepancy is left for a human-driven RDD run.
