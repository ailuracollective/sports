# Discipline boundaries and migration integration

## Specs

- **S1** — From the request (issue #12),
  "spike: define discipline boundaries and migration integration":
  > Produce an implementation-ready decision on domain ownership, migration
  > composition and integration boundaries.

  Scope: inspect migration naming, registration and startup ordering; define
  discipline, modality, capability and ruleset ownership and identifiers;
  decide code-owned versus admin-managed definitions; specify interaction with
  the existing auth and state-machine services.
- **S2** — From the request, acceptance criteria:
  > A documented migration composition strategy preserves existing applied
  > migration identifiers
  > Migration name collisions and ordering are addressed
  > The domain does not assume all sports have teams, periods or sets
  > An architecture decision records constraints and unresolved
  > organization/competition dependencies
- **S3** — From the request, scope limits:
  > No production schema or HTTP endpoints.
  > Follow `api/AGENTS.md`, Clean Architecture and existing platform
  > conventions. Do not modify applied migrations or duplicate shared
  > infrastructure.

  Parent: #11. Dependencies: none.
- **S4** — Evidence read before deciding, in the Go API:
  - `function.go` — the composition root applies `auth.Migrations()` inside
    `openDatabase`.
  - `internal/auth/migrations/20260101000000_create_users.go` — `Migrations()`
    plus one `registerX` per file, each calling `MustRegister` from the file
    that defines the migration.
  - `internal/platform/database/migrate.go` — `WithMarkAppliedOnSuccess(true)`.
  - `internal/platform/statemachine/README.md` and `registry.go` — one frozen
    registry, definitions owned by feature slices.
  - `internal/auth/domain/permission.go` and
    `20260107000000_add_permissions.go` — permission catalog and seed.
  - `internal/platform/config/config.go`, `database/database.go` — DSN pragmas
    and the absence of foreign-key enforcement.
  - Bun v1.3.0 `migrate/migrations.go`, `migration.go` and `migrator.go` — name
    derivation, persisted columns, ordering, applied matching and validation.
- **S5** — Deliverable: one decision document and a README pointer, no code.
  `api/docs/discipline-boundaries.md` answers S2 criteria 1–4; its migration
  section covers the first two. The README database section links to it.
- **S6** — Downstream: issues #13–#22 implement the decisions. #17 needs the
  state-machine registry hoisted; #18 needs the new permission migration; #20
  needs the `Bootstrap` seeds.

## Tasks

- **T1** — Migration integration: one composed collection, prefix identity,
  frozen prefixes, collision guards and the `domain.Catalog()` trap, folded into
  `api/docs/discipline-boundaries.md` after review.
  ✅ `790454c`.
  Ruta: inline (trigger: none).
- **T2** — Discipline decision record: vocabulary, model, invariants, the
  no-structure rule, code-owned versus admin-managed matrix, module layout,
  auth/state-machine/HTTP/cache boundaries and unresolved dependencies.
  ✅ `4309bd0` (`api/docs/discipline-boundaries.md`).
  Ruta: inline (trigger: none).
- **T3** — README pointer in the database section.
  ✅ `4309bd0` (`api/README.md`).
  Ruta: inline (trigger: none).
- **T4** — ODD record of the spike.
  ✅ This document.
  Ruta: inline (trigger: none).

## Log

- **L1** — Original request: issue #12, "spike: define discipline boundaries and
  migration integration", tracked by #11. The goal is a decision, not an
  implementation: "Produce an implementation-ready decision on domain ownership,
  migration composition and integration boundaries."
- **L2** — Findings that changed the decision:
  - Bun stores only the 14-digit prefix in `bun_migrations.name`; the
    descriptive suffix is `bun:"-"`. Identity is the prefix, and a duplicated
    prefix is silently treated as already applied.
  - The name comes from the caller's file, so `MustRegister` cannot move out of
    the `<prefix>_<slug>.go` file.
  - The applied `20260107000000_add_permissions` migration reads
    `domain.Catalog()` at run time. Growing that catalog would change what a
    fresh database seeds while already-migrated databases never receive it.
    The migration is frozen, so the fix is a frozen-catalog test plus new seeds
    in a new migration.
  - The permission seed uses plain `INSERT`, so it is not retry-safe even
    though `WithMarkAppliedOnSuccess(true)` re-runs the whole up function after
    a partial failure.
  - SQLite foreign keys are off: the default DSN sets only `busy_timeout` and
    `journal_mode`. Reference rules must be enforced by use cases.
  - The composition root builds its state-machine service inside
    `newIdempotencyService`, which creates and freezes a registry, so a second
    definition cannot be registered. #17 must hoist registry creation before
    adding the ruleset lifecycle.
- **L3** — Decisions: one composed migration collection with prefix identity
  and startup collision validation; behaviour in code and configuration in
  rows; capability bindings instead of structural columns; catalog seeds through
  idempotent `Bootstrap` and permission seeds through an idempotent migration;
  two slices (`discipline`, `ruleset`) joined by a consumer-declared port over
  `platform/capability`; organizations, competitions and categories recorded as
  unresolved seams with named-index and immutable-snapshot mitigations.
- **L4** — Completion: T1–T4 done. `4309bd0` delivered the two documents and the
  README pointer. Origin/main advanced to `7e4cc81` (#33, the idempotency
  integration) while the spike was being written, so the branch was rebased onto
  it and the composition-root passage was corrected to match the merged
  `newIdempotencyService`. Verification: `make format` changed nothing,
  `make lint` (`go vet ./...`) passed with a workspace-writable `GOCACHE`, and no
  schema, route or test changed. RDD assess for `4309bd0` reported
  `review_due=false` with reason `passive` (non-executable-only change). Next:
  #13 starts from `api/docs/discipline-boundaries.md`.
- **L5** — Review feedback on PR #34: the composition document explained too
  much of Bun's internals for a decision record. The stack walk, the name regex
  and the `bun:"-"` tag were replaced by the four consequences they produce and
  a pointer to the pinned `migrate` package; ordering and collision internals
  were compressed the same way. The actionable rules are unchanged.
- **L6** — Second review round: compressing was not enough, because the topic
  still read as a Bun primer and repeated rules `api/AGENTS.md` already states.
  Migrations now occupy one section of `api/docs/discipline-boundaries.md` — one
  composed collection, the frozen prefixes, two collision guards and the
  `domain.Catalog()` trap — and `api/docs/migration-composition.md` is deleted.
  The issue's migration criteria stay covered, so #12 needs no amendment.
