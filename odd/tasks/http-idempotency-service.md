# HTTP idempotency service

## Specs

- **S1** — From the request (issue #25): "Provide a reusable service that
  distinguishes first execution, completed replay, in-progress conflicts, and
  key reuse with different requests." The issue also asks for "key scoping and
  deterministic request fingerprinting, including actor identity, HTTP method,
  canonical route and request body as appropriate", "key validation,
  reservation and completion orchestration, and safe handling of storage
  errors", and a definition of "which response data are retained and replayed;
  handle bounded response sizes and safe header selection." Scope: the Go API's
  shared platform layer. Gin middleware, endpoint selection, transactions and
  domain-level deduplication are non-goals.
- **S2** — Existing conventions read before writing: Clean Architecture with
  `internal/platform/` shared infrastructure, provider-neutral contracts in
  `cache`, fail-closed idempotency storage (`cache.IdempotencyStore`, issue
  #24), the `statemachine` contract and the idempotency lifecycle helper,
  zerolog structured logs, standard-library tests, and the `make` targets.
  Everything is written in English.
- **S3** — Request identity is a `Request` value with `Scope`, `Actor`, `Key`,
  `Method`, `Route` and `Body`. `Scope` names the protected endpoint, `Actor`
  is the authenticated principal and `Key` is the client-provided idempotency
  key. The three are hashed into the storage key, so the raw client key is
  never persisted or logged and the same key on two endpoints or two actors
  never interacts. The fingerprint is SHA-256 over a version tag, the
  uppercased method, the canonical route and the body digest.
- **S4** — Decisions are first execution (`Executed`), completed replay
  (`Replayed`), in-progress conflict (`Conflict`) and key reuse with a different
  request (`Mismatch`). Fingerprint comparison runs before the state check, so
  a different request under the same scoped key is classified as a mismatch and
  never replayed.
- **S5** — Reservation orchestration uses a fresh crypto-random owner per
  attempt, a lease TTL (default 30s) and a retention TTL (default 24h). Invalid
  input and storage failures are explicit errors; the operation never runs
  without a successful claim, and a reservation that expires between claim and
  read is retried a bounded number of times.
- **S6** — Unsuccessful outcomes are explicit: only 2xx responses are retained;
  every other status releases the reservation so a retry can execute again.
  Operation errors release the reservation and are returned unchanged. After a
  successful operation, a failed `Complete` degrades replay
  (`Retained=false`) instead of returning an error that would invite a
  duplicate execution; the failure window is documented.
- **S7** — Replay data is bounded and selected: at most 1 MiB of request body
  and 64 KiB of stored response body. Only the `Content-Type`,
  `Content-Language`, `Location` and `Link` response headers are retained as
  single values; other headers (including `Set-Cookie` and `Authorization`) are
  dropped. Header values reject control characters.
- **S8** — Observability never leaks sensitive data: decisions log the decision
  and endpoint scope, failures log the wrapped storage error, and the service
  never logs actors, idempotency keys, fingerprints, request bodies, response
  bodies or response headers.
- **S9** — Tests use a fake `cache.IdempotencyStore` and the standard library:
  the decision table, concurrent identical requests, concurrent different
  requests, claim/read/complete/release failures, input and response
  validation, and log redaction.
- **S10** — Documentation in the same change: a new
  `api/docs/idempotency-service.md`, the API README section, the platform list
  in `api/AGENTS.md` and a cross-link from the storage guide. No route,
  middleware or OpenAPI change in this issue.

## Tasks

- **T1** — ODD record and Engram mirror. ✅ `bf5b05a` (Engram id 86).
- **T2** — Request identity: validation, scoping and deterministic
  fingerprint. `api/internal/platform/idempotency/request.go`,
  `errors.go`. ✅ `bf5b05a`.
- **T3** — Orchestration service: decisions, retention policy, storage error
  handling and tests. `api/internal/platform/idempotency/service.go`,
  `service_test.go`. ✅ `7bd5b9c`.
- **T4** — Documentation: service guide, README, AGENTS.md and storage guide
  cross-link. ✅ docs commit in this change.
- **T5** — `gofmt`, `go vet`, `go test ./...` and `go test -race` on the
  package; RDD assess after each commit. ✅ verified locally.

## Log

- **L1** — Original request: the user supplied only the URL of issue #25,
  "feat: implement reusable HTTP idempotency service", in the
  `ailuracollective/sports` repository.
- **L2** — Routing: `Ruta: inline (trigger: none)` for T2–T4; the change is one
  cohesive, independently testable unit and no routing trigger applied.
- **L3** — Review fix: every failure after a successful operation degrades
  replay (`Retained == false`, logged, no error), not only a failed `Complete`;
  the errors table now covers `ErrInvalidResponse` on the replay path
  (`ErrStorage` wrapping it for a corrupt stored response), and the log note
  states that failure logs name the scoped digest key, never the raw key.
