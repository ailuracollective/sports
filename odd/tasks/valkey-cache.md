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

- **T1** — ODD record and Engram mirror.
- **T2** — Config: `CACHE_*` fields, validation and `.env.example`.
- **T3** — Contract: `Store`, errors, TTL rules, namespace/key validation and
  generic helpers.
- **T4** — Valkey adapter: pooled client, namespaces, JSON, TTL, `Clear`,
  `Remember` with `singleflight`, fail-open, lifecycle.
- **T5** — Composition root wiring in `function.go`.
- **T6** — `api/compose.yaml` and test command.
- **T7** — Unit and integration tests; run them against Valkey 8.1.
- **T8** — Documentation updates.
- **T9** — `make format`, `make lint`, `make test`, integration run and RDD
  review after each commit.

## Log

- **L1** — Original request (Spanish): integrate Valkey as a centralized cache
  service with a reusable abstraction, configuration, resilience, tests and
  documentation, without changing unrelated functionality or overengineering.
