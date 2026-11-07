# Valkey cache service

## Specs

- **S1** — From the request: "Integrar Valkey como servicio de caché
  centralizado en el sistema, proporcionando una abstracción reutilizable que
  permita almacenar, recuperar, actualizar y eliminar datos de manera
  eficiente." Scope: the Go API (`api/`). The web app is unchanged.
- **S2** — Existing conventions analyzed before writing: Go 1.25, Gin,
  Clean Architecture vertical slices, `internal/platform` for shared
  infrastructure, `caarlos0/env` configuration with startup validation,
  zerolog structured logs, Bun/SQLite, `make` targets and standard-library
  tests. There is no cache abstraction, no Docker Compose file and no metrics
  backend. The API deploys to Cloud Run, so Valkey is an external managed
  service in production.
- **S3** — Contract: `internal/platform/cache.Store` with `get`, `set`,
  `delete`, `exists`, `expire`, `ttl`, `clear`, `remember`, `ping`,
  `with namespace` and `close`. The contract has no Valkey imports; business
  slices depend on it, never on the client library. JSON is the serialization
  format and typed helpers (`cache.Get[T]`, `cache.Remember[T]`) keep call
  sites type-safe.
- **S4** — Keys are `namespace:key`, where the configured root namespace
  (`CACHE_NAMESPACE`, default `sports`) plus optional child namespaces isolate
  features. `Clear` scans only the store's own prefix and uses batched
  `UNLINK`; `FLUSHDB`/`FLUSHALL` are never used. Keys and namespaces are
  validated so a programming mistake cannot escape the namespace.
- **S5** — TTLs: `0` applies `CACHE_DEFAULT_TTL`, `cache.NoExpiration` stores
  without expiry and a positive value overrides the default per operation.
  Sub-millisecond TTLs are rejected. `TTL` uses millisecond precision and
  reports `NoExpiration` for persistent keys and `ErrMiss` for absent ones.
- **S6** — Errors are classified: `ErrMiss` (absent key), `ErrUnavailable`
  (connection, timeout, pool or server failure), `ErrClosed` (use after close),
  `ErrInvalidKey`, `ErrInvalidTTL` and ordinary wrapped errors for
  serialization/programming mistakes. Fail-open degrades only
  `ErrUnavailable`; it never hides invalid keys, bad destinations, encoding
  errors or use after close.
- **S7** — Resilience: one pooled client per process (never per operation),
  dial/read/write/operation timeouts, bounded retries and controlled
  reconnection from the client. `CACHE_FAIL_OPEN` (default `true`) logs
  degraded operations at a bounded rate and lets reads behave as misses and
  writes as no-ops; `false` propagates `ErrUnavailable`. `Remember` deduplicates
  concurrent loads per key with `singleflight` and re-checks the cache before
  loading.
- **S8** — Infrastructure: `api/compose.yaml` runs the official
  `valkey/valkey:8.1-alpine` image with a health check, no persistence (a cache
  is ephemeral), a loopback-only published port and a development password.
  Host, port, password, database and the rest are configured through
  `CACHE_*` environment variables.
- **S9** — Tests: pure unit tests for validation/helpers, adapter unit tests
  for degradation and lifecycle, and integration tests against a real Valkey
  instance (`CACHE_TEST_ADDR`, skipped when unset) covering CRUD, JSON types,
  TTL/expiry, namespaces, `Clear` isolation, `Remember`, concurrency,
  unavailability and reconnection.
- **S10** — Documentation in the same change: API README (architecture,
  requirements, env vars, Valkey configuration, usage examples, local/Docker
  run, tests), `.env.example`, API agent guide and the root README note.
  No HTTP endpoint changes, so the OpenAPI contract is unchanged.

## Tasks

- **T1** — ODD record and Engram mirror. ✅ `62b5d9c`.
- **T2** — Config: `CACHE_*` fields, validation and `.env.example`.
  ✅ Config in `62b5d9c`, example in `2118e72`.
- **T3** — Contract: `Store`, errors, TTL rules, namespace/key validation and
  generic helpers. ✅ `62b5d9c`.
- **T4** — Valkey adapter: pooled client, namespaces, JSON, TTL, `Clear`,
  `Remember` with `singleflight`, fail-open, lifecycle. ✅ `e61c394`.
- **T5** — Composition root wiring in `function.go`. ✅ `2118e72`.
- **T6** — `api/compose.yaml` and test command. ✅ `2118e72`.
- **T7** — Unit and integration tests; run them against Valkey 8.1.
  ✅ Unit `e61c394`, integration `65e2183`.
- **T8** — Documentation updates. ✅ final docs commit.
- **T9** — `make format`, `make lint`, `make test`, integration run and RDD
  review after each commit. ✅ verified below.

## Log

- **L1** — Original request (Spanish): integrate Valkey as a centralized cache
  service with a reusable abstraction, configuration, resilience, tests and
  documentation, without changing unrelated functionality or overengineering.
- **L2** — Implementation decisions:
  - `go-redis` v9.22.0 instead of the official `valkey-go` client. Both speak
    RESP, but `valkey-go.NewClient` dials synchronously and returns a client
    with an error when the server is down, which conflicts with the requirement
    that an unavailable cache not block startup. `go-redis` v9.23 requires Go
    1.26, so v9.22.0 is the last release compatible with the module's Go 1.25
    directive. The pin is documented in `api/AGENTS.md`.
  - Small in-adapter `flightGroup` instead of `golang.org/x/sync/singleflight`:
    the selected `x/sync` version already in the graph requires Go 1.26, and
    the cache needs only a per-key leader/waiters primitive. It is unit-tested
    and run under `-race`.
  - The cache is a `internal/platform` concern, not a feature slice: the
    contract is injected, the adapter is the only place that imports the
    client, and the composition root owns one process-wide pool.
  - No production endpoint uses the cache yet. Caching a live endpoint would
    change existing behavior and is outside this task; the contract, adapter,
    configuration and wiring are ready for the slice that adopts it.
- **L3** — Verification (2026-11-07):
  - `make format`, `make lint` and `make test` from the repo root: pass.
  - `make test-cache CACHE_TEST_ADDR=127.0.0.1:6390
    CACHE_TEST_PASSWORD=sports-test CACHE_TEST_DB=15`: pass against a real
    Valkey 8.1.1 server.
  - `go test -race ./internal/platform/cache/...` with the same Valkey:
    pass.
  - Integration suite covers JSON types, TTL/expiry, namespaces and `Clear`
    isolation, `Remember` with concurrent singleflight, concurrent operations,
    forced connection loss/reconnection and decode mismatches.
  - `actionlint` validates `.github/workflows/api.yml`; the compose YAML parses.
  - RDD: contract/config, adapter and integration commits assessed
    `under_budget`; the wiring/CI commit was reviewed under the
    `review-risk`, `review-resilience`, `review-readability` and
    `review-reliability` lenses with no findings, with the user granting review
    consent for the shell change.
- **L4** — Limitations:
  - The adapter targets a single plaintext RESP endpoint. Cluster, Sentinel and
    TLS are not implemented; a managed service that mandates them needs adapter
    support first.
  - The API has no metrics backend, so cache observability is structured logs
    only (rate-limited fail-open warnings); `/api/health` deliberately keeps its
    existing static contract.
  - The new CI service-container step was validated with `actionlint` and the
    same suite ran locally, but GitHub-hosted CI was not executed from this
    environment.
  - The compose file runs only Valkey; the API still runs through `make dev`.
    The project has no API Dockerfile and Cloud Run functions are deployed
    separately, so adding an API container would be unrelated scope.
