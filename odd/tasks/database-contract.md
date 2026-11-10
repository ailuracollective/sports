# Provider-neutral database contract

Issue: (none yet) — `feat: introduce provider-neutral database contract`.

## Why

Today the persistence layer speaks `*bun.DB` everywhere: the composition root
opens one, every adapter repository stores one, models carry `bun` tags,
migrations use `bun/migrate`, and `internal/platform/database` helpers inspect
`*sqlite.Error` and `bun.In`. The use-case repository ports already isolate
business logic, but the infrastructure layer is coupled to Bun/SQLite, so
swapping the ORM or the database means rewriting the adapters *and* every
signature, model tag and helper that names Bun.

The goal is the same shape as `internal/platform/mail`: a small, provider-
neutral contract that the composition root and platform code depend on, with Bun
+ SQLite as the only adapter. Adapter implementations stay ORM-specific (that is
the infrastructure layer by design), but they depend on the contract's handle
and transaction types instead of `*bun.DB`, so a future swap touches the
`database` package and the adapters' internals — never the use cases, handlers or
helpers' public signatures.

## Scope assessment (read before implementing)

The repository ports (`auth/usecase`, `discipline/usecase`, `ruleset/usecase`)
already are the real boundary: use cases import no Bun. So the work is
confined to `adapter/` and `internal/platform`. Be honest about the cost:

- ~46 files import `github.com/uptrace/bun`.
- Adapters use Bun's fluent query DSL (`NewSelect`/`NewInsert`/...), `bun.In`,
  `bun.BaseModel`, `bun.IDB`, `bun.Tx`, and `bun` struct tags on models.
- Migrations are Bun-specific by construction (`bun/migrate`).
- Error classification (`IsBusy`, `IsConstraintViolation`) keys off
  `*modernc.org/sqlite.Error` and Bun's wrapping.

A *full* abstraction of the query builder is out of scope and would reimplement
an ORM. The contract below covers the **handle, transactions, migrations and
error classification** — the parts platform code and the composition root
actually name — while adapters keep their ORM-specific query code behind the
existing repository ports. That matches how `mail.Transport` works: a small
contract, provider-specific adapter, callers never import the provider.

## Specs

- **S1** — `internal/platform/database` exposes a provider-neutral `Handle`
  interface: `Close() error`, `Ping(ctx) error`, and a transaction runner
  `RunInTx(ctx, fn func(ctx, Tx) error) error`. `Tx` is an opaque interface
  (no Bun methods leaked). A `Handle` is the only thing the composition root and
  platform code name; `*bun.DB` never appears outside the adapter package.
- **S2** — `database.Open(dsn, maxOpenConns) (Handle, error)` replaces the
  current `*bun.DB` return. The Bun + SQLite implementation lives in a new
  `internal/platform/database/sqlite` (or `bun`) subpackage, the only package
  that imports `github.com/uptrace/bun` and `modernc.org/sqlite`. `Migrate`,
  `ValidateMigrations` and `allMigrations` move into that adapter and keep the
  `bun/migrate` types internal.
- **S3** — Error classification stays in `database`: `IsNotFound`, `IsBusy`,
  `IsConstraintViolation` keep their signatures and keep working against the
  Bun-wrapped errors. The `*sqlite.Error` inspection stays inside the adapter.
- **S4** — Adapter repositories accept the contract handle (`database.Handle`)
  or, where they need the query DSL, a Bun-specific `bun.IDB` obtained from
  the handle via a documented escape hatch `Handle.Raw() any` cast to `*bun.DB`.
  Preferred: repositories keep using `*bun.DB` internally but receive it from
  the adapter constructor, which is the only place that casts. Document the cast
  as the migration seam.
- **S5** — Transaction propagation: `outbox.Store.EnqueueInTx` keeps accepting
  `any` and type-asserting to the contract's `Tx`; the adapter casts to
  `bun.Tx`. No Bun type leaks through the outbox interface.
- **S6** — Models keep `bun` tags (infrastructure detail, inside adapters);
  they are not part of the contract and never imported by use cases.
- **S7** — Helpers that build SQL fragments (`OrderBy`, `LikeContains`,
  `LikeEscape`, `UniqueIDs`, `NullableString`, `Sort`) stay in `database` and
  remain ORM-agnostic; they already are.
- **S8** — `database` package no longer imports `github.com/uptrace/bun` or
  `modernc.org/sqlite` at the top level; those imports live only in the adapter
  subpackage.
- **S9** — Tests: `database` unit tests (Open, Migrate, helpers) move into the
  adapter subpackage; repository tests keep using a real SQLite handle via
  `database.Open`. `function_test` and `idempotency_integration_test` use the
  contract type.
- **S10** — Docs: `api/README.md` and `api/AGENTS.md` describe the contract
  and the adapter; `odd/tasks/database-contract.md` records the migration seam.

## Non-goals (explicit)

- Do **not** abstract Bun's query builder into a generic builder. Adapters own
  their queries; the ports already isolate use cases.
- Do **not** change the database (still SQLite) or the driver (still
  `modernc.org/sqlite`). This is an interface extraction, not a migration.
- Do **not** touch use-case code or handlers; they already depend on ports.

## Tasks

| ID  | S#     | Path                                                              | Notes |
| --- | ------ | ----------------------------------------------------------------- | ----- |
| T1  | S1-S3  | `api/internal/platform/database/contract.go` (new)                 | `Handle`, `Tx` interfaces; `Open` signature change |
| T2  | S2,S8  | `api/internal/platform/database/sqlite/` (new)                     | Bun + SQLite adapter: Open, Migrate, ValidateMigrations, helpers that need sqlite |
| T3  | S4     | `api/internal/auth/adapter/*repository*.go`, `api/internal/discipline/adapter/repository.go`, `api/internal/ruleset/adapter/repository.go`, `api/internal/platform/mail/outbox/sqlite/store.go` | constructors take contract handle; internal cast to `*bun.DB`/`bun.IDB` |
| T4  | S5     | `api/internal/platform/mail/outbox/sqlite/store.go`               | `EnqueueInTx` asserts contract `Tx` then casts |
| T5  | S9     | `api/internal/platform/database/*_test.go`, `api/internal/platform/database/sqlite/*_test.go` | move tests; keep repository tests on real handle |
| T6  | S10    | `api/README.md`, `api/AGENTS.md`                                  | document contract + seam |
| T7  | —      | `api/infra.go`, `api/app.go`, `api/function_test.go`, `api/idempotency_integration_test.go` | switch `*bun.DB` to `database.Handle` |

## Open questions (decide before starting)

1. **Escape hatch vs. pure handle.** Option X: contract exposes `Raw() any` so
   adapters cast to `*bun.DB`. Option Y: keep adapters taking `*bun.DB`
   directly and only abstract the composition root + platform helpers. X is more
   "interface-first" but leaks an unsafe cast; Y is smaller and keeps the ports
   as the real boundary. Recommend **Y** unless a second ORM is concrete.
2. **Migrations.** `bun/migrate` types leak into `allMigrations()` (returns
   `*migrate.Migrations`). Keep them in the adapter and have `Migrate` accept an
   opaque `database.Migrations` value, or leave migration composition in the
   adapter. Recommend moving `allMigrations` into the adapter subpackage.
3. **Naming.** `Handle` vs. `DB` vs. `Connection`. `Handle` avoids clashing
   with `*sql.DB`/`*bun.DB`.

## Log

- **L1** — Request: user confirmed Bun ORM is used directly and asked to plan
  an interface so the ORM/database can be swapped later. Scope above reflects
  the existing Clean Architecture ports as the real boundary and limits the
  contract to handle/transactions/migrations/error classification.
- **L2** — Implemented: added `internal/platform/database/sqlite` adapter (only
  package importing Bun/SQLite) exposing `Open`, `OpenHandle`, `Migrate`,
  `ValidateMigrations`, `IsBusy`, `IsConstraintViolation` and `AsDB`. The
  `database` package now holds only the `Handle`/`Tx` contract plus
  ORM-agnostic helpers (`IsNotFound`, `OrderBy`, ...). Adapter repositories
  and feature wiring (`auth`, `discipline`, `ruleset`, outbox) accept `any`
  and resolve the concrete `*bun.DB` via `sqlite.AsDB`, so they work with both
  a `*bun.DB` and a `database.Handle`. `infra.go` opens via `OpenHandle` and
  stores a `database.Handle`. Use-case and domain packages import no Bun.
- **L3** — Verification: `make format`, `make lint`, `make test` pass
  (860 tests).
- **L4** — Review fix: the first pass leaked `db any` through adapter
  constructors and feature wiring (`AsDB` runtime assertions, no compile-time
  guarantee, nil panic on a wrong type). Reverted every signature to explicit
  `*bun.DB`; the composition root is the only place that crosses the seam
  (`infra.go`: `sqlite.OpenHandle` → `handle.Raw().(*bun.DB)` → migrate →
  pool). `database` package keeps only the `Handle`/`Tx` contract plus
  ORM-agnostic helpers (zero ORM imports); `sqlite.AsDB` deleted; `Migrate`
  typed to `*bun.DB`. Use cases and domain import no Bun (verified by grep).
  `Handle` is currently exercised only at the root; widening it into feature
  signatures (handle-typed `Deps.DB` + constructor casts) remains the
  documented next step if the ORM swap becomes concrete: the heavier lift is
  the adapters' Bun query DSL, not the wiring.
- **L5** — Gate: `make format`, `make lint`, `make test` pass (860 tests).