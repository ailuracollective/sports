# API

Go 1.26 HTTP API deployed as Cloud Run functions through the Functions
Framework. Gin handles routing and CORS.

## Requirements

- Go 1.26+
- Air for live reload: `go install github.com/air-verse/air@latest`
- A Valkey 8+ server for the cache. Docker with Compose is the easiest local
  option; production points `CACHE_*` at a managed instance.

## Commands

From `api/`:

```bash
make dev        # build and run on :8080 with live reload (Air)
make build      # go build -o bin/sports-api ./cmd/local
make test       # go test ./... (integration tests skip without CACHE_TEST_ADDR)
make test-cache # cache unit + integration tests against a real Valkey
make lint       # go vet + revive ./... (revive.toml: 500-line limit)
make format     # gofmt -l -w .
make sonar      # SonarQube analysis (needs SONAR_TOKEN and Docker)
```

They also work from the repo root: `make dev-api`, `make -C api test`, etc.

`make dev` runs [Air](https://github.com/air-verse/air) with `.air.toml`: it
rebuilds and restarts the server when a `.go`, `.env` or `.yaml` file changes.
Air is a dev-only tool; `build`, `test`, `lint` and CI do not need it.

## Configuration

Configuration is read from the environment with defaults, declared as `env`
struct tags in `internal/platform/config` and parsed with
[caarlos0/env](https://github.com/caarlos0/env). The API loads `.env` from the
working directory; variables already set in the environment take precedence.
Copy `.env.example` to `.env` to change local values. Invalid values (for
example a non-numeric `DB_MAX_OPEN_CONNS`) stop the process at startup instead
of falling back to a default.

| Variable          | Default                     | Meaning                          |
| ----------------- | --------------------------- | -------------------------------- |
| `ALLOWED_ORIGIN`  | `*`                         | CORS origins, comma-separated    |
| `ALLOWED_METHODS` | `GET, POST, PATCH, DELETE, OPTIONS` | CORS methods, comma-separated |
| `ALLOWED_HEADERS` | `Content-Type, Authorization, Idempotency-Key` | CORS headers, comma-separated  |
| `TRUSTED_PROXIES` | empty                       | Proxy IPs/CIDRs allowed to set client IP headers |
| `DATABASE_URL`    | `file:sports.db?...`        | SQLite DSN (Bun)                 |
| `DB_MAX_OPEN_CONNS` | `1`                       | Max open DB connections (pool)   |
| `JWT_SECRET`      | development-only value      | HS256 signing secret, 32+ bytes  |
| `JWT_ISSUER`      | `sports-api`                | `iss` claim of issued tokens     |
| `JWT_TTL`         | `1h`                        | Access-token lifetime            |
| `REFRESH_TTL`     | `720h`                      | Refresh-token/session lifetime   |
| `RATE_LIMIT_REQUESTS` | `10`                    | Auth attempts allowed per key and window |
| `RATE_LIMIT_WINDOW` | `1m`                      | Fixed rate-limit window          |
| `PASSWORD_RESET_TTL` | `30m`                    | Lifetime of an emailed reset token |
| `WEB_URL`         | `http://localhost:3000`     | Web app URL used in reset links  |
| `ADMIN_EMAILS`    | empty                       | Existing accounts assigned the `admin` role at startup |
| `MAIL_ADAPTER`    | `logger`                    | Delivery adapter: `logger` or `smtp` |
| `SMTP_HOST`       | empty                       | SMTP server (`MAIL_ADAPTER=smtp` requires it) |
| `SMTP_PORT`       | `587`                       | SMTP port                        |
| `SMTP_USERNAME`   | empty                       | SMTP user; empty disables SMTP auth |
| `SMTP_PASSWORD`   | empty                       | SMTP password                    |
| `MAIL_FROM`       | `no-reply@sports.local`     | Sender address, for both adapters |
| `SMTP_TLS`        | `true`                      | Require STARTTLS                 |
| `MAIL_WORKER_TOKEN` | empty                     | Bearer secret for the outbox worker; empty disables the endpoint (32+ bytes) |
| `MAIL_WORKER_LEASE` | `5m`                      | How long a claimed job may stay `sending` before it is recovered |
| `MAIL_WORKER_BATCH` | `20`                      | Jobs one worker invocation claims |
| `MAIL_WORKER_BACKOFF_BASE` | `30s`              | First retry delay; doubles per attempt |
| `MAIL_WORKER_BACKOFF_MAX` | `1h`                | Cap of the retry delay |
| `MAIL_WORKER_JITTER` | `0.2`                    | Random spread applied to the retry delay |
| `CACHE_HOST`      | `localhost`                 | Valkey host                      |
| `CACHE_PORT`      | `6379`                      | Valkey port                      |
| `CACHE_PASSWORD`  | empty                       | Valkey password; empty sends no AUTH |
| `CACHE_DB`        | `0`                         | Valkey database index            |
| `CACHE_NAMESPACE` | `sports`                    | Root key namespace for this API  |
| `CACHE_DEFAULT_TTL` | `5m`                      | TTL used when an operation passes `0` |
| `CACHE_TIMEOUT`   | `500ms`                     | Per-operation timeout            |
| `CACHE_DIAL_TIMEOUT` | `2s`                     | TCP dial timeout                 |
| `CACHE_FAIL_OPEN` | `true`                      | Degrade an unavailable cache to misses/no-ops |
| `IDEMPOTENCY_LEASE_TTL` | `30s`                 | How long an in-flight request blocks a duplicate |
| `IDEMPOTENCY_RETENTION_TTL` | `24h`             | How long a completed response can be replayed |
| `IDEMPOTENCY_MAX_REQUEST_BODY_BYTES` | `1048576` | Largest body included in the request fingerprint |
| `IDEMPOTENCY_MAX_RESPONSE_BODY_BYTES` | `65536` | Largest response body kept for replay |
| `LOG_LEVEL`       | `info`                      | Minimum structured log level     |
| `LOG_FORMAT`      | `json`                      | `json` for aggregators, `console` locally |
| `LOG_COLOR`       | `auto`                      | Console colors: `auto` honors `NO_COLOR`, `always`, `never` |
| `PORT`            | `8080`                      | Local server port                |
| `FUNCTION`        | `Health`                    | Function to serve locally        |

With `*` the API responds `Access-Control-Allow-Origin: *` without credentials.
With explicit origins it sends `Access-Control-Allow-Credentials: true` and
caches the preflight for 12 hours.

`TRUSTED_PROXIES` is empty by default, so Gin ignores `X-Forwarded-For` and
`X-Real-IP`: the client address is the direct peer. Behind Cloud Run, a load
balancer or another reverse proxy, set it to the proxy IPs/CIDRs so the rate
limiter sees the real client. Only trust ranges you control; a forged forwarding
header changes the address budget. With an empty list in a proxied deployment,
every client shares the proxy address in the address budget (the per-email login
budget is unaffected).

`JWT_SECRET` has a development-only default so `make dev` and the tests run
without configuration. Set a random value of at least 32 bytes in every deployed
environment (`openssl rand -base64 32`); the API refuses to start with a shorter
secret, an empty issuer or a non-positive TTL.

`MAIL_ADAPTER` is `logger` by default: delivery logs only the message envelope
(recipients, subject and body size), so password reset emails are not sent and
no reset link or body reaches the log. Set `MAIL_ADAPTER=smtp` with the `SMTP_*`
variables in every deployed environment. To test the full reset flow locally,
run a mail catcher such as Mailpit
(`docker run --rm -p 1025:1025 -p 8025:8025 axllent/mailpit`) and set
`SMTP_HOST=localhost`, `SMTP_PORT=1025` (Mailpit's default SMTP port) and
`SMTP_TLS=false`; the link arrives in the catcher at
`http://localhost:8025`, never in the logs. `SMTP_PORT` defaults to 587 for real
providers. The API refuses to start with an invalid port or sender.

`WEB_URL` is only used to build the reset link
(`<WEB_URL>/reset-password?token=...`); the API never redirects to it.

`CACHE_*` configures the Valkey cache. Invalid values fail startup, including a
host or namespace that is empty, a port outside `1-65535`, a negative database,
a non-positive TTL/timeout and a namespace that is not lowercase
`[a-z0-9._-]`. `CACHE_NAMESPACE` is the root of every key, so use a distinct
value per application or environment sharing one Valkey server. See
[Cache (Valkey)](#cache-valkey).

## Logging

Logs are structured with [zerolog](https://github.com/rs/zerolog). `LOG_FORMAT=json`
(the default) targets log aggregators such as Cloud Logging; `console` is
human-readable output through zerolog's colorized `ConsoleWriter`. `LOG_LEVEL`
sets the minimum level (`debug`, `info`, `warn`, `error`). `LOG_COLOR` controls
colors in console output: `auto` (default) honors `NO_COLOR`, `always` forces
colors even when it is set, and `never` disables them. JSON is never colored.
Invalid values stop startup.

`make dev` runs with `LOG_FORMAT=console` and `LOG_COLOR=always`, so local
requests are colored; override them on the command line, for example
`make dev LOG_FORMAT=json`.

Every request carries an `X-Request-ID`: a well-formed inbound header is reused
and echoed, otherwise a random id is generated. The request logger writes one
line per request with method, path, status, latency, client IP, body size and
the request id; 5xx logs at error and 4xx at warn. Panics are recovered and
logged with the stack and request id. Query strings and authentication headers
are not logged because they can carry tokens.

### Application logger

Application code depends on the provider-neutral `logger.Logger` contract in
`internal/platform/logger` instead of a concrete backend. `LOG_ADAPTER` selects
the delivery: `terminal` (the default) writes human-readable, colorized lines to
Gin's terminal writer for local development, and `sentry` reports to Sentry and
requires `SENTRY_DSN` (plus optional `SENTRY_ENVIRONMENT` and `SENTRY_RELEASE`).
An in-memory adapter in `internal/platform/logger/memory` backs tests.

## Database

Persistence uses [Bun](https://bun.uptrace.dev) with SQLite through the pure-Go
`modernc.org/sqlite` driver (no CGO). `database.Open(dsn)` returns a `*bun.DB`;
the default DSN in `.env.example` creates `sports.db` on the first query.

`modernc.org/sqlite` is pinned to v1.59.0: v1.60+ requires Go 1.26 and the module
declares `go 1.26.10`.

`database.Open` is meant to be called once per process and the result shared:
`*bun.DB` wraps `*sql.DB`, which is itself the connection pool (connections are
opened lazily and reused, never per request). The pool size comes from
`DB_MAX_OPEN_CONNS` (default `1`, because SQLite has a single writer):
`database.Open(cfg.DatabaseURL, cfg.DBMaxOpenConns)`.

SQLite needs a writable directory. On Cloud Run the filesystem is read-only
except `/tmp`, so point `DATABASE_URL` there or switch the dialect to a server
database before deploying.

Migrations are applied once at startup by the composition root. A migration's
identity is its 14-digit prefix, so composing a new module's migrations never
renames or reorders an applied one; the frozen prefixes, the collision guards
and the composition contract are in
[Migration integration](docs/discipline-boundaries.md#migrations).

Each slice owns its tables: `internal/discipline/migrations` adds `disciplines`,
`modalities` and the named `disciplines_code_key` and
`modalities_discipline_code_key` indexes. The catalog and modality model, their
invariants and why they store no teams, periods or sets are in
[Discipline boundaries](docs/discipline-boundaries.md). `internal/ruleset/migrations`
adds `rulesets`, `ruleset_versions` and `ruleset_version_capabilities` with the
named `rulesets_modality_code_key` and `ruleset_versions_revision_key` indexes:
every revision stores the capability version it was validated against, so a later
schema bump never reinterprets a published snapshot. `internal/organization/migrations`
adds `neighborhoods`, `institutions` and `teams` with the named
`teams_institution_name_key` unique index and the institution/neighborhood
lookup indexes. An institution requires one neighborhood; a team belongs to one
institution and inherits the institution's neighborhood. Neighborhoods always
exist and have no active state; institutions can be deactivated and reactivated,
and teams can be deactivated. Nothing is hard-deleted. `internal/athlete/migrations`
adds `athletes` and `athlete_affiliations` with the named
`athlete_affiliations_open_key` partial unique index: an athlete has at most one
open primary institutional period, and closed periods are retained as history.
Identity document numbers are unique, `foreigner` marks a foreign document, and
birth dates are stored as calendar dates, so age classification always takes a
season reference date instead of assuming today. The display name is built from
`first_name` + `last_name`; the legacy single `name` column was replaced without
splitting old values. A season carries an optional `juvenile_max_age`; the web
client computes the juvenile tag from the athlete's age at that season's
reference date. The batch registration route
creates several identities, affiliates each one and adds them to the `team_athletes`
roster of the team. The roster is add-only today; effective periods are a later
feature.

`discipline.Bootstrap` seeds three built-in draft templates: the `default`
templates for `football-11` and `basketball-3x3`, and `fifa-2026` for
`football-11`, derived from the IFAB/FIFA Laws of the Game 2026/27 (five
substitutions, eight or up to eleven in senior 'A' friendlies, ten seconds for a
substituted player to leave, five-second throw-in and goal-kick countdowns, and
competition-selected VAR reviews). Re-running the bootstrap never overwrites an
administrator edit or adds a second revision.

## Cache (Valkey)

The API exposes a provider-neutral cache contract in
`internal/platform/cache` and implements it with Valkey in
`internal/platform/cache/valkey`. Business slices depend on `cache.Store`, so
the client library never leaks into a feature:

```
internal/platform/cache/          Store contract, errors, TTL rules, typed helpers
internal/platform/cache/valkey/   Valkey adapter (one pooled client per process)
```

The composition root (`infra.go`) opens the store once and shares it.
Opening does not dial the server: the pool connects lazily, retries once per
operation and reconnects after network failures. `Store.Close` releases the
pool; Cloud Run ends the process without a shutdown hook, so process lifetime is
the practical lifecycle.

### Keys, namespaces and TTLs

Keys are `<CACHE_NAMESPACE>:<child>:<key>`. `WithNamespace("auth")` returns a
view rooted at `sports:auth:`, so features cannot collide by accident. `Clear`
scans only that view's prefix and removes keys in batches with `UNLINK`;
`FLUSHDB` and `FLUSHALL` are never issued. It is best effort for keys written
concurrently.

`Set`, `Expire` and `Remember` accept `cache.DefaultTTL` (`0`) to use
`CACHE_DEFAULT_TTL`, `cache.NoExpiration` (`-1`) for no expiry, or a positive
duration. TTLs below one millisecond are rejected because the server cannot
represent them. `TTL` returns `cache.ErrMiss` for an absent or expired key and
`cache.NoExpiration` for a persistent one.

Values are JSON, so strings, numbers, booleans, slices, maps, structs,
`time.Time` and `[]byte` round-trip. Decode into the type that was stored.

### Errors and degradation

The sentinels are `ErrMiss`, `ErrUnavailable`, `ErrClosed`, `ErrInvalidKey`,
`ErrInvalidTTL`, `ErrInvalidNamespace` and `ErrInvalidDestination`; always use
`errors.Is`.

With `CACHE_FAIL_OPEN=true` (the default) only `ErrUnavailable` is degraded:
reads behave as `ErrMiss`, writes as no-ops and `Remember` still runs the
loader. `ErrClosed`, invalid keys or TTLs, bad destinations and JSON errors are
always returned, so programming and lifecycle mistakes are not hidden. `Ping`
never degrades, and `false` returns `ErrUnavailable` to the caller.

Connection and operation timeouts, one retry, the pooled client and
reconnection are configured in the adapter. Degraded operations log one warning
per 30 seconds per store with the operation and error. The API has no metrics
backend, so the cache exposes structured logs only; `/api/health` keeps its
existing static behavior and does not probe Valkey.

### Using the cache

`cacheStore` below is the `cache.Store` the composition root injects into a
feature.

```go
type profile struct {
	Name string `json:"name"`
}

profiles, err := cacheStore.WithNamespace("profiles")
if err != nil {
	return err
}

if err := profiles.Set(ctx, "user:42", profile{Name: "Ada"}, 10*time.Minute); err != nil {
	return err
}

value, err := cache.Get[profile](ctx, profiles, "user:42")
if errors.Is(err, cache.ErrMiss) {
	// Not cached: compute it.
}

ttl, err := profiles.TTL(ctx, "user:42")
exists, err := profiles.Exists(ctx, "user:42")
deleted, err := profiles.Delete(ctx, "user:42")
```

`Remember` deduplicates concurrent loads for the same key, so a burst of
requests runs the loader once:

```go
value, err := cache.Remember(ctx, profiles, "user:42", 10*time.Minute, func(ctx context.Context) (profile, error) {
	return loadProfile(ctx, 42)
})
```

A loader error is returned and nothing is cached. Writes are atomic Redis
commands; `Remember` re-checks the key inside the singleflight before loading.

### Idempotency storage primitives

Idempotency storage exposes a separate, provider-neutral, fail-closed
`cache.IdempotencyStore` contract. Consumers depend on this interface;
the composition root constructs and injects the storage adapter.

See [Idempotency storage contract](docs/idempotency-storage.md)
for the contract, lifecycle example, concurrency guarantees, failure behavior
and test instructions. HTTP middleware and the public OpenAPI contract are
separate concerns and are not enabled by these storage primitives alone.

### Idempotency service

`internal/platform/idempotency` classifies a protected request as executed,
replayed, conflicting or mismatched. It scopes keys per endpoint and actor,
fingerprints the method, canonical route and body, retains only 2xx responses
and replays an allowlisted set of headers.

`web.Idempotent` exposes the service to one Gin route at a time: it validates
`Idempotency-Key`, preserves the request body for the handler and maps the
decisions to JSON:API errors (400, 409, 422) or 503 when the store is
unavailable. The middleware stays opt-in and four administration mutations
mount it today:

| Operation | Scope | Why it opts in |
| --- | --- | --- |
| `POST /api/admin/permissions` | `admin.permissions.create` | A retry would hit the duplicate-name conflict |
| `POST /api/admin/roles` | `admin.roles.create` | A retry would hit the duplicate-name conflict |
| `DELETE /api/admin/permissions/{id}` | `admin.permissions.delete` | A retry would answer `404` after the first success |
| `DELETE /api/admin/roles/{id}` | `admin.roles.delete` | A retry would answer `404` after the first success |

Callers of those four routes must send `Idempotency-Key`; every other route
keeps its previous contract and needs no key. The header is in the default
`ALLOWED_HEADERS`, so browser preflights pass. If your environment sets
`ALLOWED_HEADERS` itself, add `Idempotency-Key` to that list or preflight will
reject the header. The TTLs and size limits come
from the `IDEMPOTENCY_*` variables above and are validated at startup.

See [Idempotency service](docs/idempotency-service.md) for the decision table,
retention policy, HTTP contract, route-selection rationale and deployment
assumptions. The public OpenAPI contract documents the header and the
400/409/422/503 outcomes for each protected operation.

### Running Valkey locally

`compose.yaml` runs the official `valkey/valkey:8.1-alpine` image with a health
check, no persistence and a loopback-only published port:

```bash
cp .env.example .env
docker compose up -d valkey
docker compose ps
make dev
```

From the repo root, use `docker compose -f api/compose.yaml up -d valkey`.
`VALKEY_PASSWORD` and `VALKEY_PORT` override the compose defaults
(`sports-dev`, `6379`); set the same password in `CACHE_PASSWORD`. Stop it with
`docker compose down`. The cache is intentionally ephemeral: losing it only
costs a warm-up.

### Running floci-gcp locally

`compose.yaml` also runs `floci/floci-gcp:latest`, the local GCP emulator used
to exercise the disk adapter (Compute Engine disks on port 4588):

```bash
docker compose up -d floci-gcp
docker compose ps
```

From the repo root, use `docker compose -f api/compose.yaml up -d floci-gcp`.
`FLOCI_GCP_PORT`, `FLOCI_GCP_DEFAULT_PROJECT_ID` and `FLOCI_GCP_STORAGE_MODE`
override the compose defaults (`4588`, `floci-local`, `memory`). Point the disk
adapter at `http://localhost:4588` (or `http://127.0.0.1:${FLOCI_GCP_PORT}`).

Production should use a managed Valkey with a strong password, a private
network path and `CACHE_HOST`/`CACHE_PORT` pointing at it. Set a distinct
`CACHE_NAMESPACE` per environment if applications share a server. The adapter
targets one plaintext RESP endpoint: cluster, Sentinel and TLS are not
implemented, so a managed service that requires TLS or cluster mode needs
adapter support added before use.

### Cache tests

`make test` runs the cache unit tests; the integration tests skip unless
`CACHE_TEST_ADDR` is set. Run them with:

```bash
docker compose up -d valkey
make test-cache
```

or explicitly:

```bash
CACHE_TEST_ADDR=127.0.0.1:6379 \
CACHE_TEST_PASSWORD=sports-dev \
CACHE_TEST_DB=15 \
go test ./internal/platform/cache/... -count=1
```

The integration suite uses a unique namespace per test and cleans it up. It
covers JSON types, TTL and expiry, namespaces and `Clear` isolation, `Remember`
(including concurrent singleflight), concurrent operations and reconnection
after connections are killed. `CACHE_TEST_DB` defaults to `0` when calling
`go test` directly; prefer a dedicated database such as the Makefile's `15` so
tests do not touch development keys. CI runs the same tests with `-race`
against a `valkey/valkey:8.1-alpine` service container.

## Mail transport

The API exposes a provider-neutral mail contract in `internal/platform/mail` and
implements it over SMTP in `internal/platform/mail/smtp`. Features build a
`mail.Message` and depend on the injected `mail.Transport`, so the SMTP client
never leaks into a slice:

```
internal/platform/mail/         Message, Address, Attachment, Result, validation and errors
internal/platform/mail/smtp/    SMTP adapter (one session per Send)
internal/platform/mail/logger/  logger adapter (logs the envelope only; the development delivery)
internal/platform/mail/memory/  in-memory adapter (records messages; tests assert without a network)
```

`mail.ValidateMessage` rejects a malformed message before any provider is
contacted: missing sender, no recipient, a display name inside the address
field, control characters in headers or names (header injection), no text or
HTML body, and the size limits (`MaxRecipients`, `MaxAttachmentBytes`,
`MaxTotalAttachmentBytes`). A rejection wraps `mail.ErrInvalidMessage`. Every
`Transport.Send` runs it, so nothing invalid reaches a provider or the logger.

The composition root injects the adapter `MAIL_ADAPTER` selects (`logger`, the
default, and `smtp`; any other value stops startup). The logger adapter logs
only the envelope (recipients, subject and body size): it never logs the body,
so a one-time secret such as a reset link cannot leak. Local end-to-end testing
uses the SMTP adapter against a local catcher such as Mailpit, and deployments
set `MAIL_ADAPTER=smtp` together with `SMTP_HOST`.

Tests use the in-memory adapter in `internal/platform/mail/memory`: it records
every message handed to it, so a test asserts on what a caller built without a
provider or a network. `Messages` returns a copy and `FailWith` simulates a
provider failure.

Provider failures are classified for retry policies: `mail.ErrUnavailable` for a
transient failure a retry may fix, and `mail.ErrRejected` for a permanent refusal
such as an unknown recipient or rejected credentials. A cancelled or expired
context returns an error matching `ctx.Err()` and is never classified as
retryable; `mail.IsUnavailable` checks the retryable case.

A nil error means the provider accepted the message for delivery. Neither the
contract nor `mail.Result` confirms inbox delivery: bounces and delivery
receipts are a separate concern. A `Transport` performs one attempt; the durable
queue and the hybrid dispatch live in `mail/outbox` below, and templates stay
out of scope.

The SMTP adapter validates its configuration in `smtp.New` (host required, port
between 1 and 65535, a 10 second timeout by default), so a typo fails startup.
The composition root builds the transport once and injects it into the slice
that sends mail. Every `Send` opens, authenticates, delivers and closes its own
session, which makes it safe for concurrent use; the exchange is bounded by the
configured timeout.

### Dispatch and the durable outbox

Cloud Run does not guarantee that a detached goroutine finishes, so deferred
mail is persisted instead of kept in memory. `internal/platform/mail/outbox`
adds the hybrid dispatch contract on top of the transport:

```
internal/platform/mail/outbox/            Dispatcher, Request, Job, Store contract, validation
internal/platform/mail/outbox/sqlite/     Bun/SQLite Store adapter
internal/platform/mail/outbox/migrations/ mail_outbox table and indexes
internal/platform/mail/outbox/processor/  retry policy, worker and protected endpoint
```

`Dispatcher.SendNow` delivers immediately and returns the provider result or
error; `Dispatcher.Enqueue` persists the message in `mail_outbox` and returns a
`JobID` only after the write succeeded. Enqueueing is atomic and idempotent: a
caller key deduplicates, and `Store.EnqueueInTx` joins a Bun transaction so a
deferred message commits or rolls back with a business write. Pending jobs
survive a restart because they live in SQLite, never in the cache, a goroutine
or process memory. The composition root applies the migration at startup.

One worker invocation reclaims claims older than `MAIL_WORKER_LEASE`, claims up
to `MAIL_WORKER_BATCH` due jobs and delivers them. Transient failures retry with
exponential backoff (`MAIL_WORKER_BACKOFF_BASE`, `_MAX` and `_JITTER`), a
permanent refusal or an invalid message fails immediately, and `max_attempts`
bounds every retry. The worker is invoked with `POST /internal/mail/process` and
an `Authorization: Bearer <MAIL_WORKER_TOKEN>` header; the endpoint is mounted
only when the token is configured, so an unset secret exposes no worker. It
answers a JSON:API document (primary data `mail-worker-report`/`last-run`)
whose attributes are the `reclaimed`, `claimed`, `sent`, `retried`, `failed` and
`errored` counts. Delivery is at least once.

See [Mail delivery](docs/mail.md) for dispatch examples, transaction
boundaries, the retry and lease rules, the worker report, failure recovery,
retention, security and the deployment recipe.

## Media objects (GCS signed URLs)

Athlete photos and team crests live in a **private** Google Cloud Storage
bucket. The API never receives or returns the image bytes. It authenticates the
staff account, signs a short-lived URL, and the browser talks to the bucket
directly:

1. `POST /api/admin/athletes/{id}/photo/upload-url` or
   `POST /api/admin/teams/{id}/crest/upload-url` with
   `{"data":{"type":"media-uploads","attributes":{"content_type":"image/png","size":1234}}}`.
   The response contains `url`, `method` (`PUT`), `headers` and `expires_at`.
2. The browser sends the file to `url` with the returned headers. No API
   Authorization header is needed; the signed URL is the capability.
3. `POST .../photo/confirm` or `.../crest/confirm` reads the object header,
   checks that it is a 3:4 portrait (photo) or a square (crest) JPEG, PNG or
   WebP between 128 and 2048 pixels, and records its media row. A disallowed
   object is deleted.

Every owner resource returns a `media` array instead of per-file columns. Each
item carries `collection` (`photo`, `crest`, or a future slot), `mime_type`,
`size`, `width`, `height`, `updated_at` and a signed `url`. The URL is a GET
with a version query parameter, so a new upload invalidates the old one. An
empty `url` means no object store is configured; an empty array means the
record has no files.

The metadata lives in the generic `media` table (`internal/platform/media`):
polymorphic owner, collection, disk, path, MIME, size, dimensions and the
version timestamp. It is not photo-specific, so a document collection reuses
the same table and the same signed-URL flow.

Configuration:

| Variable | Meaning |
|---|---|
| `MEDIA_BUCKET` | private bucket name; empty disables uploads |
| `MEDIA_CREDENTIALS_FILE` | service-account JSON with `client_email` and `private_key`, used to sign URLs |
| `MEDIA_ENDPOINT` | optional GCS-compatible emulator endpoint |
| `MEDIA_SIGNED_URL_TTL` | signed URL lifetime (default `1h`) |
| `MEDIA_MAX_BYTES` | maximum image size (default 2 MiB) |

The bucket must allow `PUT` and `GET` from the web origin (CORS), and the service
account needs object read/write access. Uploads accept JPEG, PNG and WebP up to
`MEDIA_MAX_BYTES`; the check is repeated against the stored object at confirm
time. The API does not resize or crop images.

### Local media with floci-gcp

The local `floci-gcp` container also exposes the GCS JSON API. Create a bucket
once, generate an RSA key, and put the service-account fields in a JSON file:

```bash
curl -X POST "http://localhost:4588/storage/v1/b?project=floci-local" \
  -H 'Content-Type: application/json' -d '{"name":"sports-media"}'
openssl genrsa 2048 > /tmp/media-key.pem
# Write /tmp/media-sa.json with type, project_id, client_email and private_key
# (the PEM contents), then:
MEDIA_BUCKET=sports-media \
MEDIA_CREDENTIALS_FILE=/tmp/media-sa.json \
MEDIA_ENDPOINT=http://localhost:4588 \
make dev
```

The signed URL points at the emulator host; the browser still talks to the bucket
directly. floci-gcp does not always answer CORS preflights for browser PUTs; if
it does not, use a local proxy for the browser or test against a real bucket.
In production, leave `MEDIA_ENDPOINT` empty and use a real service account with
bucket object permissions and a CORS rule for the web origin.

## Persistent disks (GCP)

The API exposes a provider-neutral persistent disk contract in
`internal/platform/disk` for GCP Compute Engine disks. Business slices depend
on `disk.Manager`, so no GCP client leaks into a feature:

```
internal/platform/disk/         Disk, CreateRequest, Manager, errors and validation
internal/platform/disk/memory/  in-memory adapter (records disks; tests assert without GCP)
internal/platform/disk/gcp/     Compute Engine REST adapter (point at floci-gcp or GCP)
```

`disk.ValidateCreateRequest` and `disk.ValidateResize` reject malformed requests
before any provider is contacted: missing or invalid name, missing zone, size
outside `MinDiskSizeGB`..`MaxDiskSizeGB`, unknown disk type, and invalid labels.
A rejection wraps `disk.ErrInvalidDisk`.

Provider failures are classified: `disk.ErrNotFound`, `disk.ErrAlreadyExists`,
`disk.ErrUnavailable` for transient failures a retry may fix, and
`disk.ErrConflict` for optimistic conflicts (for example resizing a disk that is
still creating). A cancelled or expired context returns an error matching
`ctx.Err()`.

A nil error means the provider accepted the operation. `Manager` never claims
the disk is attached or mounted: attachment is a separate concern. A `Manager`
performs one operation at a time; queuing, retries, snapshots and attachment
stay out of scope.

The GCP adapter (`internal/platform/disk/gcp`) is the only package that knows
the Compute wire format; it validates its configuration in `New` and polls
operation completion. Local development and integration tests point it at a
local GCP emulator that serves the Compute Engine REST API. Two suitable
options:

- floci-gcp (https://github.com/floci-io/floci-gcp): free, MIT-licensed,
  single port `4588`, emulates zonal disks with insert/get/list/
  aggregatedList/delete/resize/update/setLabels. Recommended for disk work
  because resize and label updates are supported. Set the adapter endpoint to
  `http://localhost:4588` (or `COMPUTE_CUSTOM_ENDPOINT`).
- MiniSky (https://github.com/qamarudeenm/minisky): high-fidelity GCP
  emulator in Go on `http://localhost:8080/compute/v1/`, useful when VM-level
  behaviour is also needed.

Set the adapter endpoint to the emulator URL instead of the real
`compute.googleapis.com`.

Tests use the in-memory adapter in `internal/platform/disk/memory`: it records
every disk handed to it, so a test asserts on what a caller built without GCP
or a network. `FailWith` simulates a provider failure.

## Endpoints

| Method | Path                | Response                                  |
| ------ | ------------------- | ----------------------------------------- |
| GET    | `/api/health`       | JSON:API document (see [Responses](#responses)) |
| POST   | `/api/auth/register` | 201 created account (`users` resource)   |
| POST   | `/api/auth/login`   | 200 access + refresh tokens (`tokens` resource) |
| POST   | `/api/auth/refresh` | 200 rotated token pair                    |
| GET    | `/api/auth/me`      | 200 authenticated account; Bearer token required |
| POST   | `/api/auth/logout`  | 204; revokes the presented Bearer token   |
| POST   | `/api/auth/password/forgot` | 204; emails a reset link when the account exists |
| POST   | `/api/auth/password/reset` | 204; sets a new password from the emailed token |
| POST   | `/api/auth/password/change` | 204; changes the password; Bearer token required |
| GET    | `/api/admin/users`  | 200 accounts; `users.list` permission |
| GET    | `/api/admin/users/{id}` | 200 account; `users.read` |
| GET    | `/api/admin/users/{id}/roles` | 200 roles; `users.read` |
| PUT    | `/api/admin/users/{id}/roles` | 200 roles; `users.roles.update` |
| GET    | `/api/admin/users/{id}/permissions` | 200 effective permissions; `users.read` |
| PUT    | `/api/admin/users/{id}/permissions` | 200 effective permissions; `users.permissions.update` |
| GET    | `/api/admin/permissions` | 200 catalog; `permissions.list` |
| POST   | `/api/admin/permissions` | 201 permission; `permissions.create` |
| GET    | `/api/admin/permissions/{id}` | 200 permission; `permissions.read` |
| PATCH  | `/api/admin/permissions/{id}` | 200 permission; `permissions.update` |
| DELETE | `/api/admin/permissions/{id}` | 204; `permissions.delete` |
| GET    | `/api/admin/roles`  | 200 roles; `roles.list` |
| POST   | `/api/admin/roles`  | 201 role; `roles.create` |
| GET    | `/api/admin/roles/{id}` | 200 role; `roles.read` |
| PATCH  | `/api/admin/roles/{id}` | 200 role; `roles.update` |
| DELETE | `/api/admin/roles/{id}` | 204; `roles.delete` |
| GET    | `/api/admin/roles/{id}/permissions` | 200 permissions; `roles.read` |
| PUT    | `/api/admin/roles/{id}/permissions` | 200 permissions; `roles.permissions.update` |
| GET/POST | `/api/admin/neighborhoods` | 200/201 neighborhoods; `neighborhoods.read` / `neighborhoods.create` |
| GET/PATCH | `/api/admin/neighborhoods/{id}` | 200 neighborhood; `neighborhoods.read` / `neighborhoods.update` |
| GET/POST | `/api/admin/institutions` | 200/201 institutions; `institutions.read` / `institutions.create` |
| GET/PATCH | `/api/admin/institutions/{id}` | 200 institution; `institutions.read` / `institutions.update` |
| POST   | `/api/admin/institutions/{id}/deactivate` | 200 institution; `institutions.deactivate` |
| POST   | `/api/admin/institutions/{id}/reactivate` | 200 institution; `institutions.reactivate` |
| GET/POST | `/api/admin/institutions/{id}/teams` | 200/201 teams; `teams.read` / `teams.create` |
| GET    | `/api/admin/teams` | 200 teams across institutions with institution name and roster size; `teams.read`. Filters: `institution_id`, `active`, `has_roster` |
| GET/PATCH | `/api/admin/teams/{id}` | 200 team; `teams.read` / `teams.update` |
| GET    | `/api/admin/teams/{id}/athletes` | 200 current team roster; `teams.read` |
| POST   | `/api/admin/teams/{id}/deactivate` | 200 team; `teams.deactivate` |
| POST   | `/api/admin/teams/{id}/crest/upload-url` | 200 signed PUT URL; `teams.update` |
| POST   | `/api/admin/teams/{id}/crest/confirm` | 204 after metadata validation; `teams.update` |
| GET/POST | `/api/admin/athletes` | 200/201 athletes; `athletes.read` / `athletes.create`. The list includes the current institution and team names; filters: `search`, `institution_id`, `team_id`, `affiliation` |
| POST   | `/api/admin/athletes/batch` | 201 athletes created and affiliated; `athletes.create` |
| GET/PATCH | `/api/admin/athletes/{id}` | 200 athlete; `athletes.read` / `athletes.update` |
| POST   | `/api/admin/athletes/{id}/photo/upload-url` | 200 signed PUT URL; `athletes.update` |
| POST   | `/api/admin/athletes/{id}/photo/confirm` | 204 after metadata validation; `athletes.update` |
| GET/POST | `/api/admin/athletes/{id}/affiliations` | 200/201 affiliation periods; `athletes.read` / `athletes.affiliations.manage` |
| POST   | `/api/admin/athletes/{id}/affiliations/{affiliationId}/end` | 200 affiliation period; `athletes.affiliations.manage` |
| GET/POST | `/api/admin/seasons` | 200/201 seasons; `seasons.read` / `seasons.create` |
| GET/PATCH | `/api/admin/seasons/{id}` | 200 season; `seasons.read` / `seasons.update` |
| GET/POST | `/api/admin/seasons/{id}/championships` | 200/201 championships of one season; `championships.read` / `championships.create` |
| GET    | `/api/admin/championships` | 200 championships across seasons with `competitions_count`; `championships.read`. Filters: `season_id`, `has_competitions` |
| GET/PATCH | `/api/admin/championships/{id}` | 200 championship; `championships.read` / `championships.update` |
| GET/POST | `/api/admin/championships/{id}/competitions` | 200/201 competitions; `competitions.read` / `competitions.create` |
| GET/PATCH | `/api/admin/competitions/{id}` | 200 competition; `competitions.read` / `competitions.update` |
| GET    | `/api/docs`         | Scalar API reference (HTML)               |
| GET    | `/api/openapi.yaml` | OpenAPI 3.1 contract (YAML)               |

Open `/api/docs` in a browser for the interactive reference.

## Authentication

Accounts live in the `users` table and passwords are hashed with bcrypt (cost
12). `POST /api/auth/login` returns a signed HS256 access token and an opaque
refresh token. Send the access token as `Authorization: Bearer <token>` on
protected routes: `GET /api/auth/me` and `POST /api/auth/logout`.

```bash
# Create an account (email, name and password are attributes).
curl -s -X POST localhost:8080/api/auth/register \
  -H 'Content-Type: application/vnd.api+json' \
  -d '{"data":{"type":"users","attributes":{"email":"ada@example.com","name":"Ada Lovelace","password":"supersecret"}}}'

# Exchange the credentials for a token.
curl -s -X POST localhost:8080/api/auth/login \
  -H 'Content-Type: application/vnd.api+json' \
  -d '{"data":{"type":"sessions","attributes":{"email":"ada@example.com","password":"supersecret"}}}'

# Read the account behind the token.
curl -s localhost:8080/api/auth/me -H "Authorization: Bearer $TOKEN"

# Renew the pair. The refresh token rotates on every use.
curl -s -X POST localhost:8080/api/auth/refresh \
  -H 'Content-Type: application/vnd.api+json' \
  -d "{\"data\":{\"type\":\"sessions\",\"attributes\":{\"refresh_token\":\"$REFRESH_TOKEN\"}}}"
```

Refresh tokens are 256-bit opaque values; only their SHA-256 hash is stored in
`refresh_tokens`. `POST /api/auth/refresh` consumes one and returns a new access
token plus a new refresh token. Replaying an already consumed token revokes the
whole session. Each rotation renews the refresh lifetime (`REFRESH_TTL`, 30 days
by default), so a session stays alive while the client rotates before it
expires. Treat the refresh token as a bearer secret and store it accordingly.

Tokens are signed and verified with
[golang-jwt/jwt v5](https://github.com/golang-jwt/jwt) (v5.3.1). The service
pins the algorithm to HS256 with `jwt.WithValidMethods`, requires the `exp`
claim, validates `iss` and `iat`, and allows 30 seconds of clock skew. The
subject (`sub`) is the account id, `jti` is the token id, `ver` is the account's
token version and the lifetime is `JWT_TTL`.

The middleware (`web.RequireAuth`) rejects a missing or invalid token with 401
and code `unauthorized`; an expired token uses `token_expired`. Unknown emails
and wrong passwords return the same 401 with code `invalid_credentials`, so the
response does not reveal which accounts exist.

Login and registration use a fixed-window rate limiter
(`RATE_LIMIT_REQUESTS` per `RATE_LIMIT_WINDOW`). Registration is limited by
client address; login has a second budget per email, so a spoofed
`X-Forwarded-For` cannot bypass the per-account limit. The address key uses the
configured `TRUSTED_PROXIES`; the email key does not depend on forwarding
headers. Over-limit requests get 429 with `Retry-After` and code
`rate_limited`. The limiter is in memory and per process: with several Cloud Run
instances the effective budget is multiplied, so use a shared store or a
front-end limiter for strict global limits.

Every failed login performs exactly one bcrypt comparison: a stored hash for a
known email and a dummy hash (same hasher and cost) for an unknown one. The code
never returns before hashing, and the tests assert that invariant, so response
time does not reveal whether an account exists. Token responses are sent with
`Cache-Control: no-store`.

`POST /api/auth/logout` (Bearer) records the access token's `jti` in the
`revoked_tokens` table until its `exp` and revokes every refresh token of its
session. The access token is then rejected with 401 `token_revoked` and the
refresh token with 401 `invalid_refresh_token`. Logout affects only that
session; other sessions stay valid. Expired rows are pruned on each logout.
Logging out twice returns 401 because the access token is already revoked.

### Password recovery and change

`POST /api/auth/password/forgot` accepts the account email and always answers
`204`, including for unknown addresses and mail delivery failures, so it cannot
be used to enumerate accounts. Delivery failures are logged. For a known account
it stores a 256-bit opaque token as a SHA-256 hash in `password_reset_tokens`,
invalidates that account's older tokens and emails a link built from `WEB_URL`.
Tokens are single use and expire after `PASSWORD_RESET_TTL` (30 minutes).

`POST /api/auth/password/reset` exchanges the token for a new password. The
policy is the same as registration; a weak password is rejected without
consuming the token. A completed reset revokes every refresh session and bumps
the account's `token_version`, so access tokens issued before the reset fail with
401 `token_revoked`.

`POST /api/auth/password/change` (Bearer) requires `current_password` and
`new_password`, rejects reusing the current password and, on success, revokes
every session, including the one that sent the request: log in again with the
new password.

```bash
# Request the reset email.
curl -s -X POST localhost:8080/api/auth/password/forgot \
  -H 'Content-Type: application/vnd.api+json' \
  -d '{"data":{"type":"password-resets","attributes":{"email":"ada@example.com"}}}'

# Use the token from the email (run a local mail catcher to receive it).
curl -s -X POST localhost:8080/api/auth/password/reset \
  -H 'Content-Type: application/vnd.api+json' \
  -d '{"data":{"type":"password-resets","attributes":{"token":"'"$RESET_TOKEN"'","password":"brandnewsecret"}}}'

# Change the password while authenticated.
curl -s -X POST localhost:8080/api/auth/password/change \
  -H 'Content-Type: application/vnd.api+json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"data":{"type":"password-changes","attributes":{"current_password":"supersecret","new_password":"brandnewsecret"}}}'
```

Reset emails are composed by the auth-owned `PasswordResetNotifier` and delivered
through the injected `mail.Transport` (see
[Mail transport](#mail-transport)); delivery happens on the request, not behind
a worker: the token expires after `PASSWORD_RESET_TTL`, so a deferred link could
arrive dead, and an immediate failure is logged with the request id. The SMTP
adapter uses [wneessen/go-mail](https://github.com/wneessen/go-mail) (v0.8.1),
which is actively maintained and supports SMTP auth and STARTTLS. The development
`logger` adapter logs only the envelope, so the link never appears in logs; run
a local catcher (Mailpit) with the SMTP adapter to test the whole flow.

Password recovery shares the auth rate limiter: requests are limited by client
address, and `forgot` adds a per-email budget so a spoofed forwarding header
cannot flood one inbox.

Revocation and refresh tokens live in the database, so every API instance must
share it. The default SQLite file is per instance: with several Cloud Run
instances a logout or rotation only affects the instance that served it. Point
`DATABASE_URL` at a shared server database before relying on sessions in a
scaled deployment. Rotating `JWT_SECRET` invalidates outstanding access tokens
but not stored refresh tokens; revoke the sessions too if the secret was
compromised.

## Authorization (permissions)

Authorization follows the [Spatie laravel-permission](https://spatie.be/docs/laravel-permission)
model: permissions are named abilities, roles group them, and accounts receive
roles and optionally direct permissions. The tables are `permissions`, `roles`,
`role_permissions`, `user_roles` and `user_permissions`.

An account's effective permissions are its direct grants plus the permissions of
every assigned role. They are resolved from the database on every request, so a
change applies immediately without a new login or a token-version bump.

Every admin route declares the permission it needs with
`web.RequirePermission`; `/api/admin/*` is not a wildcard:

| Permission                    | Routes                                  |
| ----------------------------- | --------------------------------------- |
| `users.list`                  | `GET /api/admin/users`                  |
| `users.read`                  | `GET /api/admin/users/{id}` and the account role/permission reads |
| `users.roles.update`          | `PUT /api/admin/users/{id}/roles`       |
| `users.permissions.update`    | `PUT /api/admin/users/{id}/permissions` |
| `permissions.*`               | `GET/POST /api/admin/permissions` and `GET/PATCH/DELETE /api/admin/permissions/{id}` |
| `roles.*`                     | `GET/POST /api/admin/roles` and `GET/PATCH/DELETE /api/admin/roles/{id}` |
| `roles.permissions.update`    | `PUT /api/admin/roles/{id}/permissions` |
| `disciplines.read` / `disciplines.create` / `disciplines.update` / `disciplines.deactivate` | `GET/POST /api/admin/disciplines`, `GET/PATCH /api/admin/disciplines/{id}`, `POST /api/admin/disciplines/{id}/deactivate` |
| `modalities.read` / `modalities.create` / `modalities.update` / `modalities.deactivate` | `GET/POST /api/admin/disciplines/{id}/modalities`, `GET/PATCH /api/admin/modalities/{id}`, `POST /api/admin/modalities/{id}/deactivate` |
| `capabilities.read`           | `GET /api/admin/capabilities` |
| `rulesets.read` / `rulesets.create` / `rulesets.update` / `rulesets.publish` | `GET/POST /api/admin/rulesets`, `GET /api/admin/rulesets/{id}`, `GET/POST /api/admin/rulesets/{id}/versions`, `GET/PATCH /api/admin/ruleset-versions/{id}`, transitions, validate, publish, return-to-draft, supersede |
| `neighborhoods.read` / `neighborhoods.create` / `neighborhoods.update` | `GET/POST /api/admin/neighborhoods`, `GET/PATCH /api/admin/neighborhoods/{id}` |
| `institutions.read` / `institutions.create` / `institutions.update` / `institutions.deactivate` / `institutions.reactivate` | `GET/POST /api/admin/institutions`, `GET/PATCH /api/admin/institutions/{id}`, `POST /api/admin/institutions/{id}/deactivate`, `POST /api/admin/institutions/{id}/reactivate` |
| `teams.read` / `teams.create` / `teams.update` / `teams.deactivate` | `GET/POST /api/admin/institutions/{id}/teams`, `GET/PATCH /api/admin/teams/{id}`, `GET /api/admin/teams/{id}/athletes`, `POST /api/admin/teams/{id}/deactivate` |
| `athletes.read` / `athletes.create` / `athletes.update` / `athletes.affiliations.manage` | `GET/POST /api/admin/athletes`, `GET/PATCH /api/admin/athletes/{id}`, `GET/POST /api/admin/athletes/{id}/affiliations`, `POST /api/admin/athletes/{id}/affiliations/{affiliationId}/end` |

All of the above are seeded by the catalog migration and granted to `admin`;
`rulesets.publish` stays a separate grant from `rulesets.update`.

The self-service authentication routes (`/api/auth/me`, logout and password
change) require only a valid access token.

The migration seeds the catalog above and grants all of it to the built-in
`admin` role; `user` starts empty. `user` and `admin` cannot be renamed or
deleted. New permissions created through the API are not granted to `admin`
automatically: attach them to the role (or another role) explicitly.

Relationship endpoints accept JSON:API to-many linkage and replace the whole
set, so an empty array clears it:

```bash
# Replace the permissions of a role.
curl -s -X PUT localhost:8080/api/admin/roles/$ROLE_ID/permissions \
  -H 'Content-Type: application/vnd.api+json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"data":[{"type":"permissions","id":"'$PERMISSION_ID'"}]}'

# Replace the roles of an account; effective permissions change immediately.
curl -s -X PUT localhost:8080/api/admin/users/$USER_ID/roles \
  -H 'Content-Type: application/vnd.api+json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"data":[{"type":"roles","id":"'$ROLE_ID'"}]}'
```

`GET /api/admin/users/{id}/permissions` returns the effective set, while the
`PUT` replaces only the direct grants and leaves role-derived permissions
untouched. Unknown relationship ids answer 422 `invalid_relationship`.

`ADMIN_EMAILS` (comma-separated) assigns the built-in `admin` role to existing
accounts at startup. The accounts must already exist: granting admin on
registration would let whoever registers a promoted address first take it, so
unknown addresses are logged and skipped. To create the first administrator,
register the account and restart the API with that address in `ADMIN_EMAILS`.
The `admin` role must exist, so a database where it was deleted refuses to
start until it is restored.

Deleting a permission that a route declares makes that route unreachable until
the permission is recreated with the same name and granted again.

## API reference

The contract lives in `internal/docs/openapi.yaml` and is embedded in the binary
with `go:embed`; nothing is generated or copied at deploy time. Edit that file
in the same change that adds or changes an endpoint, then keep `paths` in sync
with the routes registered in the composition root (`app.go`).

`GET /api/docs` renders it with [Scalar](https://scalar.com). The page loads the
Scalar bundle from jsDelivr, pinned by `scalarVersion` in
`internal/docs/docs.go`; bump that constant deliberately and re-check the page.
The browser needs access to jsDelivr — the document itself is served by the API.
For a quick check without a browser:

```bash
curl -s localhost:8080/api/openapi.yaml
```

## Responses

Responses follow [JSON:API](https://jsonapi.org/) through
[DataDog/jsonapi](https://github.com/DataDog/jsonapi), a maintained
marshaler/unmarshaler. A resource is a plain struct tagged with its document
shape: `jsonapi:"primary,<type>"` on the identifier, `jsonapi:"attribute"` on
each attribute, and `jsonapi:"relationship"` / `jsonapi:"meta"` when the
document needs them. Handlers write it with
`web.JSONAPI(c, status, resource, opts...)` from `internal/platform/web`; `opts`
are `jsonapi.MarshalOption` values (document links, meta, includes, sparse
fieldsets) and `web.MediaType` is the response media type. Errors use
`jsonapi.Error` / `[]jsonapi.Error`, so a 4xx or 5xx still returns a valid
JSON:API document.

`GET /api/health` returns `application/vnd.api+json`:

```json
{
  "data": {
    "id": "status",
    "type": "health",
    "attributes": {
      "status": "ok"
    }
  }
}
```

## Collections

Every list endpoint accepts `page[number]`, `page[size]` (10, 25, 50 or 100,
default 10) and `sort` (comma-separated public fields, `-` for descending).
Where the resource has searchable text it also accepts `filter[<field>]`, a
case-insensitive contains match over at most 200 characters. `web.ParseList`
validates and rejects unknown parameters with `400 invalid_query`, so a new
name goes into that operation's `ListConfig` and nowhere else. Pages carry
JSON:API `links` (`self`, `first`, `last`, `next`, `prev`), and `meta.total` is
the number of matching rows before paging. Both depend on the same page request
as the rows, so the count and the page always agree.

## Validation

Input validation uses [go-playground/validator/v10](https://github.com/go-playground/validator)
through Gin's shared `binding.Validator`. `web.ConfigureValidator` registers the
JSON tag-name function and the registered rules once, before serving; it never
registers per request. `web.New` fails startup if the shared engine is not
available.

Rules are extensible through `web.RegisterRule`: a rule owns its tag, validator,
public message and optional protocol error, so a new rule does not add branches
to a central translator. Generic rules live in `internal/platform/web`; a
feature registers its own rule from a `validation.go` in its adapter. The auth
slice registers `accessname` that way.

JSON:API resource documents cannot go through `ShouldBindJSON` directly because
`DataDog/jsonapi` maps `data.attributes`. They use `web.BindJSONAPI`, which
decodes the document, runs an optional `NormalizeRequest` hook (trimming and
lowercasing the values the domain stores) and validates with the shared engine.
Relationship documents use `web.DecodeToMany` with Gin's `ShouldBindJSON`, and
`:id` parameters use `web.PathID` with `ShouldBindUri`.

Request structs declare structural rules with `binding` tags:
`required`, `email`, `min`/`max`, `uuid`, `omitempty` for optional PATCH values,
and `dive` for collections. The auth slice keeps its schemas under
`internal/auth/adapter/requests/`, with `auth.go` and `access.go` split by
resource family and the feature rule in `rules.go`; handlers only import the
types. Registered rules cover what the built-ins cannot:
`clientid`/`documentid` model the JSON:API id rules, `accessname` mirrors the
permission/role naming pattern, and `minbytes`/`maxbytes` enforce bcrypt's byte
limits instead of rune counts. Validation errors are normalized by
`web.RequestValidationError` into the existing JSON:API format, with public JSON
names and source pointers:

```json
{
  "errors": [
    {
      "status": "422",
      "code": "invalid_attribute",
      "title": "Unprocessable Entity",
      "detail": "must be a valid email address",
      "source": { "pointer": "/data/attributes/email" }
    }
  ]
}
```

A client-generated id that is not a UUID keeps `400 invalid_id`; a PATCH
document without its id keeps `400 missing_id`. JSON:API document errors and
unknown relationship ids keep their existing `400`/`409`/`422` responses.

Validation stays layered: `binding` tags catch malformed HTTP input, while the
domain and use cases remain authoritative for invariants and business rules
(duplicate emails, unknown relationship ids, built-in roles, current-password
equality and reset-token lifecycle). Two intentional exceptions preserve the
security contract: login answers `401 invalid_credentials` for empty or
malformed credentials so failures cannot enumerate accounts, and a missing reset
token remains `400 invalid_reset_token`.

## Architecture

Clean Architecture organized by domain: each feature is a vertical slice that
only exposes what it needs, and dependencies point inward.

```
function.go          composition root entry point (init + startup order)
app.go               composition root: shared services and router assembly
infra.go             composition root: process-wide DB/cache singletons + migrations
cmd/local/           local server (Functions Framework)
internal/
  platform/
    apperr/          shared error vocabulary (not_found, conflict, validation)
    cache/           provider-neutral cache.Store contract and typed helpers
    cache/valkey/    Valkey adapter (go-redis client, namespaces, fail-open)
    config/          .env + environment → config.Config
    database/        Bun + SQLite connection (database.Open) and migration runner
    mail/            provider-neutral mail.Transport contract, validation and errors
    mail/smtp/       SMTP adapter (go-mail client, one session per Send)
    mail/logger/     logger adapter (logs the envelope, never the body; the development delivery)
    query/           paging, sorting and filter values shared with the HTTP layer
    statemachine/    provider-neutral state machine contract, registry and errors
    statemachine/looplab/  looplab/fsm adapter (the only importer of the library)
    web/             gin + CORS + JSON:API responses + validation + Bearer auth middleware
  health/            feature slice: registers GET /api/health
  auth/              feature slice: accounts, login and JWT access tokens
    domain/          User entity and registration rules
    usecase/         Register, Login and GetUser + their ports
    adapter/         Bun repository, bcrypt hasher, JWT service, HTTP handlers
    migrations/      users table migration
  discipline/        feature slice: sports discipline catalog and modalities
    domain/          Discipline and Modality entities, code invariant and validation
    usecase/         Create, Get, List, Update and Deactivate disciplines and modalities + their ports
    adapter/         Bun repositories and JSON:API handlers
    migrations/      disciplines and modalities table migrations
  ruleset/           feature slice: versioned discipline rulesets
    domain/          Ruleset and Version entities, state and validation rules
    usecase/         Create, Get, List, UpdateDraft, Validate, Publish, ReturnToDraft, Supersede and ListTransitions + their ports
    adapter/         Bun repositories and JSON:API handlers
    migrations/      rulesets and revision history table migrations
  organization/      feature slice: neighborhoods, institutions and teams
    domain/          Neighborhood, Institution and Team entities and validation
    usecase/         Create, Get, List, Update and Deactivate + their ports
    adapter/         Bun repositories and JSON:API handlers
    migrations/      neighborhoods, institutions and teams table migrations
  docs/              OpenAPI document + Scalar reference (GET /api/docs)
```

A new domain goes in `internal/<domain>/` with the layers it needs:

```
internal/<domain>/
  domain/     entities, errors and pure rules (no infrastructure imports)
  usecase/    use cases; declares the ports it consumes
  adapter/    implementations: HTTP handlers, repositories, clients
```

`adapter` may import `usecase`; `usecase` imports `domain`; `domain` has no
infrastructure imports (it uses the shared `apperr` vocabulary for validation
errors). Nothing imports the composition root: `function.go` builds the router
(`web.New(config.Load())`), opens the database once, runs the slice migrations,
opens the process-wide cache, runs each slice's bootstrap side effects
(`auth.Bootstrap(cfg, db)`), registers each slice (`health.Register(r)`,
`auth.Register(...)`) and publishes the Cloud Run functions. A
feature that needs caching accepts a `cache.Store`; it never imports
`cache/valkey` or go-redis. Likewise, a feature that needs lifecycle
transitions accepts a `statemachine.Service`; it never imports
`statemachine/looplab` or `github.com/looplab/fsm`. Likewise, a feature that
sends mail accepts a `mail.Transport`; it never imports `mail/smtp` or go-mail.
Module definitions are registered and frozen during bootstrap, and the service
builds
one isolated machine per entity from its persisted state. See
[State machine service](internal/platform/statemachine/README.md) for the
contract, registration, callbacks and persistence/concurrency guidance.

## Tests

`go test ./...`. Handlers are tested through the assembled router with
`httptest`; `config` and `web` have their own unit tests. The web package tests
the shared validator, custom rules, nested/collection schemas, path and
relationship binding, and JSON:API error normalization. The auth slice adds
unit tests for validation, use cases and the JWT service, plus HTTP tests over
an isolated in-memory SQLite database for every input family. The cache package
tests TTL and key rules plus fail-open/fail-closed behavior without a server;
`make test-cache` adds integration tests against a real Valkey. See
[Cache tests](#cache-tests).

## Deploy

Not configured yet. The entry point is `init()` in `function.go`; the deploy
target will be added to the root `Makefile` (`gcloud run deploy`).
