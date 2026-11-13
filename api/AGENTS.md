# API — agent guide

Go 1.26 HTTP API deployed as Cloud Run functions (Gin + Functions Framework).
Setup, endpoints and configuration: see `README.md` in this folder.

## Rules

- Everything in English.
- Clean Architecture, vertical slices under `internal/<domain>/`:
  - `domain/` — entities, errors and pure rules. No infrastructure imports.
  - `usecase/` — use cases. Imports `domain` plus the shared `apperr` error
    vocabulary; declares the ports it consumes.
  - `adapter/` — HTTP handlers, repositories, clients. May import `usecase`.
  - `internal/platform/` — shared contracts and infrastructure: `apperr`
    (error vocabulary), `cache` (contract + Valkey adapter), `config`
    (env/.env), `idempotency` (request decisions and replay), `mail` (contract
    + SMTP, logger and in-memory test adapters), `mail/outbox` (hybrid dispatch
    and the durable SQLite outbox), `mail/outbox/processor` (retry-safe worker
    for the outbox), `query` (paging, sorting and filter values),
    `database` (Bun on SQLite), `disk` (provider-neutral GCP persistent disk
    contract, in-memory test adapter and `disk/gcp` Compute REST adapter),
    `objectstore` (private media contract, signed URL validation and in-memory
    test adapter) and `objectstore/gcs` (signed URL and metadata adapter),
    `media` (generic file metadata: polymorphic owner, collection, signed URL
    resources and SQLite store) and `imageinfo` (header-only image checks),
    `logger` (provider-neutral application logger: terminal, Sentry and
    in-memory adapters), `statemachine` (provider-neutral FSM contract) and
    `web` (Gin middleware, CORS, JSON:API and structured logging).
  - `internal/docs` and `internal/health` — leaf slices (contract reference
    and liveness) with a plain `Register`.
  - `function.go` — composition root; the only file that knows every slice.
- A feature never imports another feature's internals.
- The composition root registers one Cloud Run function in `init()` with
  `functions.HTTP("Health", r.ServeHTTP)`; each feature mounts its routes
  through `Register` and runs any startup side effect through `Bootstrap`.
- Configuration comes from the environment with defaults, declared with `env`
  struct tags and parsed by [caarlos0/env](https://github.com/caarlos0/env).
  `.env` is loaded from the working directory and real environment variables
  win. Invalid values fail at startup instead of falling back to a default.
- Keep `caarlos0/env/v11` at v11.4.1: v11.4.2 requires Go 1.26 and the module
  declares `go 1.26.10`.
- CORS values are comma-separated: `ALLOWED_ORIGIN`, `ALLOWED_METHODS`,
  `ALLOWED_HEADERS`.
- Logs are structured with zerolog. `web.NewLogger` configures the global
  logger and level once from `LOG_LEVEL`/`LOG_FORMAT`; request code logs
  through `github.com/rs/zerolog/log`, not the standard `log` package (startup
  fatal errors are the exception). `web.RequestID` reuses or generates
  `X-Request-ID` and `web.RequestLogger` writes one line per request, with 4xx
  at warn and 5xx at error. Console output is colorized according to
  `LOG_COLOR` (`auto` honors `NO_COLOR`, `always`, `never`); `make dev` forces
  colors. Never log query strings or `Authorization` headers, which can carry
  tokens.
- Collection endpoints parse their query with `web.ParseList`: declare the
  allowed sort fields in `ListConfig.Sort` and the searchable text fields in
  `ListConfig.Filters`, and pass `list.Page`, `list.Sort` and `list.Filters` to
  the use case unchanged. Do not parse query parameters by hand, and do not
  accept a parameter the operation does not document. Filters are
  case-insensitive contains matches; repositories own the field-to-column map,
  like they do for sorting. Every page is written with `web.PageLinks` and
  `web.PageMeta(total)`, so `links` and `meta.total` describe the same request.
- Responses are JSON:API documents built with
  [DataDog/jsonapi](https://github.com/DataDog/jsonapi). Tag resources with
  `jsonapi:"primary,<type>"`, `jsonapi:"attribute"`, `jsonapi:"relationship"`
  or `jsonapi:"meta"`, and write them with `web.JSONAPI(c, status, resource)`,
  passing `jsonapi.MarshalOption` values when the document needs links, meta,
  includes or sparse fieldsets. Errors are `jsonapi.Error` / `[]jsonapi.Error`.
  Do not add a second JSON:API library.
- HTTP input validation uses the shared Gin engine configured by
  `web.ConfigureValidator` with JSON tag names. Extend it with
  `web.RegisterRule` from a feature-owned `validation.go`: each rule owns its
  tag, validator, public message and optional protocol error (`ErrorSpec`), so
  a new rule must not add branches to a central translator. Generic rules
  (`clientid`, `documentid`, `minbytes`, `maxbytes`) live in
  `internal/platform/web`; the auth adapter owns `accessname`. Rules register
  once before `ConfigureValidator`, never per request, and duplicate tags fail.
  Request structs carry `binding` tags; bodies implementing `NormalizeRequest`
  are normalized before validation. Keep request schemas out of handler files:
  the auth slice has `internal/auth/adapter/requests/auth.go` and `access.go`,
  with feature rules in `rules.go`, and handlers import those types.
- JSON:API resource bodies go through `web.BindJSONAPI` (decode, normalize,
  validate). PATCH bodies decode with `web.DecodeJSONAPI`, check the document id
  with `web.CheckDocumentID`, then call `web.ValidateJSONAPI`, so `400
  missing_id`/`409 id_mismatch` keep precedence over attribute errors.
  Relationship documents use `web.DecodeToMany` and `:id` parameters use
  `web.PathID`. Do not call `Decode`/`ShouldBind*` directly from handlers when
  these helpers fit. Validation failures are written with
  `web.RequestValidationError` so every endpoint keeps the JSON:API
  `invalid_attribute` format and source pointers.
- Structural HTTP rules belong in `binding` tags; domain/usecase stay
  authoritative for invariants and business rules. Do not query repositories or
  services from a validator. Login keeps `401 invalid_credentials` for every
  credential failure and a missing reset token keeps `400
  invalid_reset_token`; both are intentional contract exceptions.
- The API contract is hand-maintained in `internal/docs/openapi.yaml`, embedded
  and served at `GET /api/openapi.yaml`; `GET /api/docs` renders it with Scalar.
  Update the document in the same change as the endpoint and keep `paths` in
  sync with the routes registered in `function.go`. It is not generated.
- Scalar is loaded from jsDelivr and pinned by `scalarVersion` in
  `internal/docs/docs.go`; bump it deliberately and re-check `/api/docs`.
- Persistence uses [Bun](https://bun.uptrace.dev) on SQLite
  (`modernc.org/sqlite`, pure Go). Get a connection with
  `database.Open(cfg.DatabaseURL, cfg.DBMaxOpenConns)`; models are Bun structs
  with `bun` tags. Keep `modernc.org/sqlite` at v1.59.0 (v1.60+ needs Go 1.26).
- Collection ordering goes through `database.OrderBy`, which returns the raw
  `ORDER BY` expression for bun's **`OrderExpr`**. Never pass it to `Order`:
  `Order` splits at the first space and quotes the first token as an
  identifier, so `LOWER(name) ASC` becomes `"LOWER(name)" ASC` and the database
  fails with `no such column`. A sort column must reach SQL as an expression.
- Open the DB once per process and share the `*bun.DB` (it is the pool). Never
  open/close per request. Pool size comes from `DB_MAX_OPEN_CONNS` (default 1,
  SQLite single writer).
- Applied migrations are immutable: Bun records them by file name and never
  re-runs one. If a migration already ran, change the schema with a new,
  idempotent migration instead of editing it (see `20260106000000`, which
  repairs a column that an edited `20260104` never added).
- Authorization uses named permissions: every admin route wraps
  `web.RequirePermission(checker, "resource.action")`, roles group permissions,
  and accounts may also hold direct grants. The built-in `user` and `admin`
  roles cannot be renamed or deleted. Do not reintroduce Casbin or a
  `users.role` column.
- Keep `gin-contrib/cors` at v1.7.8: later versions require Go 1.26 and the
  module declares `go 1.26.10`.
- Keep `github.com/go-playground/validator/v10` at v10.30.3, the version Gin
  already selects; bump Gin and validator together and rerun the validation
  tests.
- Cache access goes through `internal/platform/cache.Store`. Features accept
  the interface from the composition root and never import
  `internal/platform/cache/valkey` or `github.com/redis/go-redis`. The
  composition root opens one store per process and injects it.
- Keys are scoped by a namespace: use `WithNamespace("<feature>")` instead of
  building prefixes by hand. Never call `FLUSHDB` or `FLUSHALL`; `Clear` must
  only remove keys under the store's own prefix.
- Cache values are JSON. Use `cache.Get[T]` and `cache.Remember[T]` for typed
  access, `cache.DefaultTTL` for the configured default and
  `cache.NoExpiration` for persistent keys. `CACHE_FAIL_OPEN` may degrade only
  `cache.ErrUnavailable`; never swallow invalid keys, TTLs, destinations,
  serialization errors or `cache.ErrClosed`. The composition root injects the
  store into `auth.Register`, which scopes it with `WithNamespace("auth")` and
  feeds `web.SharedLimiter`: rate-limit windows are shared counters, so every
  instance enforces the same budget. The shared limiter fails closed on any
  non-degraded cache error; a degraded outage returns a zero count and lets the
  request through.
- The mail outbox worker (`mail/outbox/processor`) is mounted at
  `POST /internal/mail/process` only when `MAIL_WORKER_TOKEN` is set, and the
  token is compared in constant time. The route is deliberately outside
  `/api/`, so it stays out of the public OpenAPI contract; keep it protected and
  never log the token, recipients or message content.
- Keep `github.com/redis/go-redis/v9` at v9.22.0: v9.23 requires Go 1.26 and
  the module declares `go 1.26.10`. Valkey is RESP-compatible; the adapter is
  the only place that knows the client.
- Cache integration tests need a real Valkey and are skipped without
  `CACHE_TEST_ADDR`; run `make test-cache` after
  `docker compose up -d valkey`.

## File size and responsibility boundaries

- **Hard limit: every Go source file, including `*_test.go`, must be 500 lines or fewer.** Count physical lines, including comments and blank lines. Do not add to an existing file if the change would exceed this limit. Revive's `file-length-limit` rule (`max = 500` in `revive.toml`) enforces it via `make lint` locally and in CI (`.github/workflows/ci_api.yml`, `revive` step, which runs only when API changes are affected).
- If a file exceeds 500 lines, split it into two or more cohesive files as part of the change. Split by feature, route scope, behavior, or responsibility; never split at an arbitrary line number solely to satisfy the limit.
- Prefer multiple files in the same Go package when only file size is the problem. Introduce a new package/directory only when it provides a meaningful responsibility or dependency boundary; avoid needless packages and import cycles.
- For large route registrations, split by actual route scope (for example, `routes/auth.go` and `routes/admin.go` when separate route packages are justified, or `routes_auth.go` and `routes_admin.go` within the existing package). Preserve the public routes, middleware order, permissions, and idempotency configuration.
- Apply the same principle to handlers, repositories, services, configuration, and tests. Keep related tests close to the behavior they verify; do not retain redundant tests simply to fill a file.
- Do not introduce generic `utils`, `common`, `actions`, `commands`, `contracts`, or other folders without a demonstrated responsibility in this repository.
- During refactors, preserve observable behavior and update imports, documentation, and tests. Run `gofmt`, `go vet ./...`, `go run github.com/mgechev/revive@v1.17.1 -config revive.toml ./...`, and `go test ./...` when the environment permits.

## Commands (from `api/`)

```bash
make dev        # build + run on :8080 with live reload (Air)
make build      # bin/sports-api
make test       # go test ./... (cache integration skips)
make test-cache # cache unit + integration tests against real Valkey
make lint       # go vet + revive ./... (revive.toml: 500-line limit)
make format     # gofmt -l -w .
```

`make dev` uses Air (`.air.toml`) and rebuilds on `.go`/`.env` changes. Air is
dev-only: `go install github.com/air-verse/air@latest` once.

`gofmt`, `go vet` and revive must pass. Unit tests use only the standard library; HTTP
behavior is tested with `httptest` against the assembled router. Cache
integration tests import the adapter's go-redis client and run only when
`CACHE_TEST_ADDR` is set.
