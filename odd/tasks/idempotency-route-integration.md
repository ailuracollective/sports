# Idempotency route integration

## Specs

- **S1** — From issue #27: "Deliver a documented, verified idempotency capability
  on a narrowly selected set of suitable Sports API routes." Scope: "Review
  current routes and identify a minimal, justified initial opt-in set; do not
  enable globally", "Wire configuration and middleware at the existing
  composition root", "Update `internal/docs/openapi.yaml` for each protected
  operation and the `Idempotency-Key` contract", "Document TTL, key generation,
  replay semantics, failure handling, single-instance deployment assumption and
  future scale-out considerations", and "Run assembled-router and real-Valkey
  integration tests; report evidence in the PR".
- **S2** — Acceptance: protected endpoints are explicitly identified and
  unrelated endpoints unchanged; OpenAPI documents the required header and the
  400/409/422/503 outcomes for each protected operation; configuration is
  validated at startup and documented; end-to-end tests verify duplicate
  replay, mismatch, concurrent conflict, expiry and Valkey outage; the docs
  state best-effort idempotency, lack of atomicity with SQLite, the
  response-storage failure window and the dependency on Valkey persistence;
  existing tests and API behavior keep passing.
- **S3** — Conventions read before writing: `api/AGENTS.md`,
  `.agents/organization-conventions.md`, the existing `web.Idempotent`
  middleware, the `idempotency.Service` contract, the auth/admin route
  registration in `internal/auth/auth.go`, the composition root
  `api/function.go`, `internal/platform/config/` and the hand-maintained
  `internal/docs/openapi.yaml`. Everything is written in English.
- **S4** — Route selection is evidence-based, not inferred from HTTP verbs.
  Only authenticated routes can opt in, because `RequireAuth` must run first
  and supply the actor. A route where a successful response revokes the
  credential used to call it cannot replay: the retry fails authentication
  before the middleware runs. Requests that are unauthenticated cannot opt in.
  Routes whose handler already replaces state (PUT sync, PATCH merge) are
  naturally idempotent and keep working without a key.
- **S5** — The initial opt-in set is exactly four administration mutations:
  `POST /api/admin/permissions`, `POST /api/admin/roles`,
  `DELETE /api/admin/permissions/{id}` and `DELETE /api/admin/roles/{id}`.
  The middleware runs after `RequireAuth` and `RequirePermission`, so an
  unauthorised caller gets the existing 403 without needing a key, and only an
  authorised side effect claims a reservation.
- **S6** — Scopes name the protected operation (`admin.permissions.create`,
  `admin.roles.create`, `admin.permissions.delete`, `admin.roles.delete`). They
  are validated by `cache.ValidateNamespace` when the middleware is built, so a
  composition mistake fails at startup.
- **S7** — The composition root builds the state-machine registry, the
  idempotency lifecycle and the service once, from the process-wide Valkey
  store (`Idempotency("idempotency")`). Configuration is validated by
  `config.Load` and passed to `idempotency.Options`.
- **S8** — OpenAPI documents `Idempotency-Key` as required on the four
  operations and the 400 (`idempotency_key_required`,
  `invalid_idempotency_key`), 409 (`idempotency_in_progress`), 422
  (`idempotency_key_reused`) and 503 (`idempotency_unavailable`) outcomes.
  The 409/422 descriptions keep the handler-specific outcome the operation
  already had.
- **S9** — Documentation covers TTL and key generation, replay semantics,
  failure handling, the single-instance operating assumption, future
  scale-out, and the explicit limits: best effort, no atomicity with SQLite,
  the response-storage failure window and the dependency on Valkey persistence.
- **S10** — Tests: configuration validation; an assembled-router real-Valkey
  integration test through `auth.Register` that proves replay, mismatch,
  concurrent conflict, expiry and outage; and the existing `web` middleware
  suite keeps passing. The integration test skips unless `CACHE_TEST_ADDR` is
  set, matching the cache integration convention. CI runs it with the Valkey
  service container.
- **S11** — The `DELETE` routes carry the resource id in the path, and the
  middleware fingerprints the canonical route and the body, not path
  parameters. A client must use a distinct key per resource; the limitation is
  documented in the service guide and the OpenAPI header description instead
  of being silently assumed.

## Tasks

- **T1** — ODD record and Engram mirror. ✅ this record.
- **T2** — Configuration fields and startup validation.
  `api/internal/platform/config/config.go`, `config_test.go`. ✅ `dac1668`.
- **T3** — Composition-root wiring: Valkey reservations, lifecycle, service,
  and the `auth.Register` dependency. `api/function.go`,
  `api/internal/auth/auth.go`. ✅ `dac1668`.
- **T4** — Mount the middleware on the four routes and add assembled-router
  real-Valkey integration coverage. `api/idempotency_integration_test.go`
  (package `function`, over `buildRouter`). ✅ `dac1668`.
- **T5** — OpenAPI contract. `api/internal/docs/openapi.yaml`. ✅ `f6f682f`.
- **T6** — Documentation: `api/.env.example` (`dac1668`), `api/README.md`,
  `api/docs/idempotency-service.md`, this record. ✅ `f6f682f`.
- **T7** — CI runs the assembled-router integration tests against the Valkey
  service container. `.github/workflows/ci_api.yml`. ✅ `dac1668`.
- **T8** — Verification: `make format`, `make lint`, `make test`, real-Valkey
  integration runs and focused `-race` runs. ✅ see L6.
- **T9** — RDD assess after each commit. ✅ see L7.

## Log

- **L1** — Original request: the user supplied only the URL of issue #27,
  "feat: integrate and document opt-in idempotency in Sports API", in the
  `ailuracollective/sports` repository. The issue was `status/needs-review`.
- **L2** — Authorization: the user chose "Implement and open a draft PR" and
  confirmed the recommended four-route opt-in set. The issue moved to
  `status/ready` and `status/in-progress` before any code was written.
- **L3** — Route evidence: `internal/auth/auth.go:129-163` lists every
  mutating route. `Logout` (`internal/auth/auth.go:137`) revokes the token, so
  a retry fails `RequireAuth` before replay; `ChangePassword`
  (`internal/auth/auth.go:138`) revokes every session, same problem.
  `Register`, `Login`, `Refresh`, `ForgotPassword` and `ResetPassword` are
  unauthenticated, so they have no subject to scope a key. The `PUT` sync
  routes (`auth.go:146,148,162`) and `PATCH` updates replace state and are
  already repeatable. The two `POST` creates and the two `DELETE` routes have
  a side effect whose retry changes the answer (duplicate-name conflict or
  404), and the caller's token survives the call.
- **L4** — Routing: `Ruta: inline (trigger: none)` for T2–T7. The behaviour
  unit is cohesive and the writer already owns the Gin, config and composition
  conventions it must follow; no delegated writer applied.
- **L5** — Delivery: one draft PR. The change is one deliverable unit
  (behaviour, tests and the public contract cannot land meaningfully apart);
  the honest slicing pass split it into `feat` (756 lines) and `docs`
  (305 lines), still above the 400-line review budget as a whole, so the PR
  recommends `size:exception` rather than deleting tests or docs to fit.
- **L6** — Verification: `make format`, `make lint` and `make test` pass from
  the repository root. The real-store runs used the RESP-compatible server on
  `127.0.0.1:6379` (DB 15, no password; the compose file's development
  password is not configured on this local server):
  `CACHE_TEST_ADDR=127.0.0.1:6379 CACHE_TEST_DB=15 go test ./... -count=1`
  passed every package, and
  `CACHE_TEST_ADDR=127.0.0.1:6379 CACHE_TEST_DB=15 go test . -run
  'TestIntegration.*Idempot' -race -count=3` passed in 31.3s. Without
  `CACHE_TEST_ADDR` the new integration tests skip, matching the cache
  convention; CI now runs them with the Valkey service container.
- **L7** — RDD: the post-commit notice reported `review_due=high_risk` after
  every commit. Assessing the slice against the pre-change boundary
  (`review assess --base-ref cb951f1 --committed-only`; the branch was rebased
  onto main's squash `9f5fe34`, which carries content-identical middleware)
  returned `review_due=true` with `review_due_reason=high_risk`: 11 paths, 1235
  changed lines, signals `hot_path` (`api/internal/auth/auth.go`) and
  `shell_source` (`.github/workflows/ci_api.yml`). `review start` without
  `--contract` cannot produce a completable review, and the negotiated contract
  form requires `--consent relay`, which is a human decision. No agent identity
  was passed, no consent was presumed and no receipt was fabricated; the review
  is left for a human-driven RDD run.
- **L8** — Caveat surfaced by the DELETE integration: the middleware
  fingerprints the canonical route, so `{id}` is not part of the request
  identity and a key reused across two resources would replay the first
  response. Rather than change the middleware contract from a sibling
  sub-issue inside this one, the limitation is documented in the service guide
  and the OpenAPI parameter, and clients must use a key per resource (S11).
- **L9** — Runbook: the integration tests need a real server
  (`CACHE_TEST_ADDR`, optional `CACHE_TEST_PASSWORD`/`CACHE_TEST_DB`); the
  documented `make test-cache` covers the cache packages and the new route
  tests run with `go test . -run TestIntegration`.
