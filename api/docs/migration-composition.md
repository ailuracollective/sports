# Migration composition strategy

One collection, built once by the composition root and applied once per
process. A migration's identity is its 14-digit prefix — the only value
`bun_migrations` stores — so adding modules never renames or reorders an
applied migration.

Status: decided in #12, not yet implemented. This document is the specification
for the discipline work (#13–#22) and ships no schema.

## Decisions

| Question | Decision |
|----------|----------|
| Who composes migrations? | `function.go`, once per process, into one `*migrate.Migrations`. |
| What identifies a migration? | Its 14-digit prefix, stored as `bun_migrations.name`. |
| Ordering | Global, lexicographic by prefix; module boundaries do not exist for ordering. |
| Collisions | Rejected at startup by `database.ValidateMigrations` and in CI by `TestMigrationsComposition`. |
| Existing identifiers | Frozen. The seven applied prefixes below never change. |
| New module | `internal/<module>/migrations/`, `RegisterMigrations`, one line in the root. |
| Schema seeds | Migrations, must be idempotent. |
| Built-in catalog | `Bootstrap`, idempotent, insert-only. |

## Quick path for a new module

1. Create `internal/<module>/migrations/<YYYYMMDDHHMMSS>_<slug>.go`.
2. Put three things **in that file**: the up function, the down function and
   `register<Slug>(m *migrate.Migrations)` calling `m.MustRegister(up, down)`.
3. Export `RegisterMigrations(m *migrate.Migrations)` from the module package
   that calls those `register<Slug>` helpers.
4. Add one line to `composeMigrations()` in `function.go`.
5. Run `go test ./...`; `TestMigrationsComposition` fails on a duplicate prefix
   or on a migration file that was never registered.

## Identity is the 14-digit prefix

Bun v1.3.0 (`migrate/migrations.go`) derives a migration's name from the file
that calls `Register`, not from an explicit argument:

- `migrationFile()` walks the stack and returns the first frame outside
  `bun/migrate`.
- `extractMigrationName` parses `^(\d{1,14})_([0-9a-z_\-]+)\.`; group 1 becomes
  `Migration.Name`, group 2 becomes `Comment`.
- `Migration.Comment` is tagged `bun:"-"`, so `bun_migrations` persists `id`,
  `name`, `group_id` and `migrated_at` only.

Consequences:

| Consequence | Rule |
|-------------|------|
| Identity is the prefix alone | Never renumber a merged migration. A wrong prefix needs a new migration, not an edit. |
| The suffix is review metadata | Renaming it changes nothing in any database. Keep it stable anyway; reviewers read it. |
| "Applied" means "same `Name`" | Reusing a prefix makes Bun consider the new migration applied and skip it. |
| The name comes from the calling file | `MustRegister` must be called from the `<prefix>_<slug>.go` file itself. A helper in `auth.go` makes Bun parse `auth.go` and fail with `unsupported migration name format`. |

The applied prefixes, frozen:

| Prefix | Migration |
|--------|-----------|
| `20260101000000` | `create_users` |
| `20260102000000` | `create_revoked_tokens` |
| `20260103000000` | `create_refresh_tokens` |
| `20260104000000` | `add_password_resets` |
| `20260105000000` | `add_user_roles` |
| `20260106000000` | `repair_users_columns` |
| `20260107000000` | `add_permissions` |

`20260106000000` exists because `20260104` was edited after it ran: the repair
migration adds the column the edit assumed. That is the precedent for every
later correction.

## Ordering

`Migrations.Sorted()` sorts with `strings.Compare(a.Name, b.Name)` and
`Migrate` applies `Unapplied()` in the same order. Zero-padded
`YYYYMMDDHHMMSS` in UTC makes lexicographic order chronological, and the order
is global: `auth`, `discipline` and `ruleset` migrations interleave by prefix.

Rules:

- A prefix is the UTC time of authoring, 14 digits.
- A new prefix must be greater than every prefix already merged, in every
  module. If the clock is behind the tree, use `max(merged) + 1s`.
- No per-module ranges. They fight monotonicity and make collisions likelier.
- A module must not depend on another module's migration through ordering. All
  migrations run before the server answers, so a table is present at runtime
  regardless of prefix; when a data seed needs another module's rows, order the
  `Bootstrap` calls in `function.go`, not the prefixes.

## Collisions are silent unless we catch them

Bun does not protect a composed collection:

- `Migrations.Add`/`Register` never reject a duplicate name, and
  `Migrator.validate()` only rejects an empty collection.
- `migrationsWithStatus` matches applied rows by `Name` and stamps **every**
  migration with that name as applied. Once a prefix is applied, a second
  migration that reuses it is considered applied too and never runs, with no
  error reported.
- `bun_migrations` has no unique index unless `WithUpsert(true)` is passed,
  which this repository does not pass.

Three guards, in order of value:

1. `database.ValidateMigrations` runs inside `database.Migrate` before
   `migrator.Init`, and fails startup on a duplicate `Name`, an empty
   collection or a prefix that is not 14 digits. The error names both
   migrations by their suffixes, which is what a reviewer needs.
2. `TestMigrationsComposition` in package `function` globs
   `internal/*/migrations/*.go`, asserts every file name matches
   `^(\d{14})_([0-9a-z_\-]+)\.go$`, asserts prefixes are unique, and asserts
   the composed collection has exactly one entry per file. That last assertion
   catches a migration that was written but never registered.
3. `WithUpsert(true)` adds a unique index on `bun_migrations.name`, so a
   duplicate insert fails. It is a last resort: it cannot catch the read-time
   skip, so it does not replace guards 1 and 2.

## Applied migrations are frozen code

The rule is not only "do not edit the SQL". Everything the up function executes
is part of the applied history, including the Go code it calls.

Evidence: `20260107000000_add_permissions.go:82` seeds `domain.Catalog()`.
Adding a permission to that function would change what a **fresh** database
seeds in a January migration, while a database that already ran it would never
receive the new row. The two diverge, and the migration tests cannot see it
because they apply the migration to an empty database.

Rules:

- Never change an applied migration: not the prefix, not the statements, not
  the data it reads.
- A migration may import packages for types and helpers. It must not read a
  catalog that can grow.
- Seed data is written literally in the migration that ships it. A later batch
  is a new migration with its own literal list.
- `TestPermissionCatalogIsFrozen` (shipped with #18) pins `domain.Catalog()` to
  its historical contents until the function is retired, so the trap stays
  closed without editing the applied file.

## Idempotency is mandatory

`WithMarkAppliedOnSuccess(true)` (`platform/database/migrate.go:13`) marks a
migration only after its up function returns nil. A failure halfway leaves no
record, so the next start re-runs the **whole** up function from its first
statement. Every migration must be safe to run twice:
`CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT EXISTS`,
`INSERT ... ON CONFLICT DO NOTHING`.

Known debt: the permission seed at `20260107000000_add_permissions.go:82` uses
a plain `INSERT`, so a retry after a later statement fails would stop on
`UNIQUE(roles.name)`. It is not edited, per the rule above; a repair migration
is the fix if that path ever triggers.

## Seeds are two different things

| Kind | Mechanism | Why |
|------|-----------|-----|
| Schema | Migration | Ordered against the schema it changes, applied once, part of the database history. |
| Permissions | Idempotent migration | Authorization is a contract; a change must be visible in the migration diff. |
| Built-in catalog (disciplines, modalities, capability bindings) | `Bootstrap` on every start | Reference data must reach databases that already migrated when code adds a built-in; a migration would only reach databases that have not run it. |

`Bootstrap` inserts missing rows and never overwrites: a built-in that an
administrator deactivated stays deactivated. It runs after migrations, in the
router assembly, next to `auth.Bootstrap`.

## Referential integrity

`database.Open` does not enable SQLite foreign keys, and the default DSN carries
only `busy_timeout` and `journal_mode`. `PRAGMA foreign_keys` is off by default,
so a `REFERENCES` clause documents intent without enforcing it.

Decisions for the new schema:

- Tables declare `REFERENCES ... ON DELETE RESTRICT` to state intent.
- Deletion is not offered. Catalog rows deactivate (`active = 0`); published
  ruleset versions are never deleted.
- Use cases enforce reference rules (existence, activity, ownership) inside the
  transaction and never rely on the database for them.
- Enabling the pragma is a separate platform decision: a caller-supplied
  `DATABASE_URL` can omit it, so it would have to be applied by
  `database.Open` rather than by configuration alone. Recorded as unresolved,
  not assumed.

## Composition API

```go
// internal/platform/database/migrate.go
func NewMigrations() *migrate.Migrations
func ValidateMigrations(m *migrate.Migrations) error
func Migrate(ctx context.Context, db *bun.DB, m *migrate.Migrations) error // validates first

// internal/auth/migrations/migrations.go — one delegate per module
func Register(m *migrate.Migrations) {
    registerUsers(m)
    // ...
}

// function.go — the only place that knows every slice
func composeMigrations() *migrate.Migrations {
    m := database.NewMigrations()
    auth.RegisterMigrations(m)
    discipline.RegisterMigrations(m)
    ruleset.RegisterMigrations(m)
    return m
}
```

Do not add a helper type that re-exposes `Register` or `MustRegister`. The extra
frame changes which file Bun reads the name from, and every migration would be
named after the helper.

## Rejected alternatives

| Alternative | Why not |
|-------------|---------|
| One `Migrate` call per module | Ordering becomes call order instead of prefix order, each call opens its own group, and a prefix collision across modules stays invisible. |
| Range-allocated prefixes per module | Breaks global chronological ordering and hides collisions inside a range. |
| SQL files with `Discover` | `Discover` does detect duplicate names, but migrating the repository to SQL files is a larger, separate change. |
| Editing the old permission migration to freeze `Catalog()` | Forbidden: it is applied. Freeze the catalog with a test and ship new seeds in a new migration. |
| A wrapper `Migrations` type with its own `Register` | Bun parses the caller file, so the wrapper's file name becomes the migration name. |

## Reviewer checklist

- [ ] The prefix is 14 digits and greater than every prefix on the default branch.
- [ ] `registerX` and `MustRegister` live in the `<prefix>_<slug>.go` file.
- [ ] The module is registered in `composeMigrations()`.
- [ ] Every statement is idempotent.
- [ ] The migration reads no catalog that can grow.
- [ ] `TestMigrationsComposition` passes.
