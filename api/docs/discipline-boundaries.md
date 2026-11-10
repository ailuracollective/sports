# Discipline, modality, capability and ruleset boundaries

Behaviour is code; configuration is data. The catalog stores identity and
metadata, never structure: no column assumes participants, teams, periods, sets
or rounds, so a sport that has none of them is representable without a schema
change.

Status: implemented end to end. The catalog, modalities, capability registry,
built-in football and basketball definitions, versioned rulesets, the
validate/publish/return-to-draft/supersede lifecycle, permissions and the
JSON:API resources all ship and are served under /api/admin. This document is
the specification they implement.

## Decisions

| Area | Decision |
|------|----------|
| Discipline | Global catalog row: stable immutable code plus mutable display name. Built-in or custom. |
| Modality | Variant of one discipline; code unique within the discipline. Holds no structural columns. |
| Capability | Code-owned typed behaviour contract: code, version, parameter schema, validator. |
| Capability binding | Which capabilities a modality supports and which are required. Optional per modality. |
| Ruleset | Named regulation identity for one modality. |
| Ruleset version | Immutable parameter snapshot per capability, plus a lifecycle state. |
| Execution | Never stored. Any behaviour that computes a result lives in Go, behind a capability code. |
| Lifecycle | One `rulesets` state-machine definition in the shared state-machine registry. |
| Storage ownership | `internal/discipline` owns catalog and modalities; `internal/ruleset` owns rulesets and versions. |

## Vocabulary

- **Discipline** — the sport: `football`, `basketball`, `taekwondo`. It answers
  "what sport is this", never "how is it played".
- **Modality** — a rule-shape variant: `football-11`, `football-7`,
  `basketball-3x3`. It answers "which variant", still not "how is it played".
- **Capability** — a code-owned, typed behaviour unit: `participants.sides`,
  `match.periods`, `match.sets`, `match.rounds`, `scoring.points`. It answers
  "which behaviours can this sport use, and what may be configured".
- **Capability binding** — the modality's declaration that it supports a
  capability, and whether a published ruleset must include it.
- **Ruleset** — `fifa-2026-outdoor`, `fiba-3x3`. A name for a regulation, owned
  by one modality.
- **Ruleset version** — one revision: the parameter values for each bound
  capability, frozen once published.

A sport's shape is therefore data: football binds `participants.sides` and
`match.periods`; volleyball binds `match.sets`; taekwondo binds `match.rounds`
and `participants.sides` with one competitor per side; a race binds neither.
Nothing in the discipline or modality table names any of them.

## Model

IDs are UUID text, matching the auth tables. Timestamps are UTC. Codes are
immutable; display names are not.

### Catalog — `internal/discipline`

```
disciplines
  id, code, name, description, source ('builtin'|'custom'), active,
  created_at, updated_at

modalities
  id, discipline_id -> disciplines(id), code, name, description,
  source, active, created_at, updated_at

modality_capabilities
  modality_id -> modalities(id), capability_code, capability_version,
  required, primary key (modality_id, capability_code)
```

Named unique indexes, created as standalone statements rather than inline
`UNIQUE` clauses:

- `disciplines_code_key (code)`
- `modalities_discipline_code_key (discipline_id, code)`

They are standalone so a later change (for example an `organization_id` scope)
drops and recreates an index instead of rebuilding a SQLite table.

### Rulesets — `internal/ruleset`

```
rulesets
  id, modality_id -> modalities(id), code, name, description,
  created_at, updated_at

ruleset_versions
  id, ruleset_id -> rulesets(id), revision, state, version,
  created_by, published_by, published_at, created_at, updated_at

ruleset_version_capabilities
  ruleset_version_id -> ruleset_versions(id), capability_code,
  capability_version, parameters (JSON text),
  primary key (ruleset_version_id, capability_code)

ruleset_version_transitions
  id, ruleset_version_id, from_state, event, to_state, actor_id, created_at
```

- `ruleset_versions.state` is one of `draft`, `validated`, `published`,
  `superseded`.
- `ruleset_versions.version` is the optimistic-concurrency counter.
- Immutability covers `ruleset_version_capabilities` from publication onward.
  `state` and `published_*` still move, and every move appends to
  `ruleset_version_transitions`.
- `capability_version` is stored per row, so a schema bump cannot reinterpret a
  published snapshot.

## Invariants

1. `code` matches `^[a-z][a-z0-9_-]{1,63}$` and never changes after creation.
   Renaming a code requires a new catalog row.
2. Codes are unique: discipline globally, modality within its discipline,
   ruleset within its modality.
3. Source is `builtin` or `custom`. Built-in rows are created by `Bootstrap`
   and cannot be deleted or re-coded; at most deactivated.
4. Nothing is hard-deleted: disciplines and modalities deactivate; published
   ruleset versions are never deleted.
5. A row cannot be deactivated while an active child depends on it. The
   deactivation is one conditional `UPDATE ... WHERE NOT EXISTS (active child)`,
   so the check and the write cannot diverge.
6. A capability code and version must exist in the frozen registry when a
   binding or a version parameter is written. Capability codes are dotted
   (`area.behaviour`) and versions are integers starting at 1.
7. A ruleset version may only set capabilities the modality binds; on publish,
   every binding with `required = 1` must be present.
8. Parameters are validated against the registered schema for the recorded
   capability version. Unknown fields are rejected, not ignored.
9. State moves only through the registered `rulesets` definition, with the
   stored `state` and `version` in the `WHERE` clause so a lost update becomes
   a conflict.

## The domain assumes no structure

The only assumption is that a modality's behaviour is the set of capabilities it
binds, and that the set may be empty. Nothing else is required.

| Discipline | Modality | Bindings (illustrative defaults, not official rules) |
|------------|----------|------------------------------------------------------|
| football | `football-11` | `participants.sides{per_side:11}`, `match.periods{count:2,duration_seconds:2700}`, `scoring.points` |
| basketball | `basketball-3x3` | `participants.sides{per_side:3}`, `match.periods{count:1,duration_seconds:600}`, `scoring.points` |
| taekwondo | `kyorugi` | `participants.sides{per_side:1}`, `match.rounds{count:3,duration_seconds:120}`, `scoring.points` |
| volleyball | `volleyball-6v6` | `participants.sides{per_side:6}`, `match.sets{best_of:5,points_per_set:25}` |
| chess | `classic` | `match.turns` — no sides, periods, sets, rounds or teams |

There is no `teams` table, no `team_size`, no `periods`, no `sets` and no
`participants` column. A team sport is `per_side > 1`; an individual sport is
`per_side = 1`; a race binds no sides at all. A modality with zero bindings is
valid catalog data and may receive a ruleset with zero parameters.

## Code-owned versus admin-managed

| Artifact | Declared | Stored | Administrator may |
|----------|----------|--------|-------------------|
| Capability definition: code, version, parameter schema, validator | Go (`platform/capability/builtin`) | — | reference the code and supply values; never create behaviour |
| Capability parameter values | — | JSON per ruleset version | author values inside the registered schema |
| Built-in disciplines, modalities, bindings | Go seeds, applied by `Bootstrap` | rows with `source = builtin` | deactivate; never delete or re-code |
| Custom disciplines, modalities, bindings | — | rows with `source = custom` | create, rename, deactivate |
| Rulesets and revisions | — | rows | author drafts and move them through allowed transitions |
| Lifecycle transitions | Go (`ruleset.Definition()`) | `state` plus audit rows | fire allowed events only |
| IDs and unique indexes | Migration | database schema | nothing |

The test is mechanical: **if it changes what the program computes, it is code.**
Administrator data can only select a registered behaviour and supply values the
code validates. That is the hybrid contract of this design, and it is why a JSON
ruleset can never introduce a new algorithm or a new transition.

## Module layout

```
internal/platform/capability/          Definition, Binding, Catalog, Registry, errors
internal/platform/capability/builtin/  the MVP capability catalog
internal/discipline/                   domain, usecase, adapter, migrations
internal/ruleset/                      domain, usecase, adapter, migrations
```

- `platform/capability` is a contract with no sport knowledge, mirroring
  `platform/statemachine`. `builtin` is the only package that names concrete
  capabilities, and only the composition root imports it.
- `discipline` and `ruleset` both depend on the `capability.Catalog` interface
  and on `apperr`; neither imports the other.
- `ruleset` declares the port it consumes, and `discipline`'s adapter satisfies
  it structurally:

```go
// internal/ruleset/usecase/ports.go
type ModalityCatalog interface {
    ModalityCapabilities(ctx context.Context, modalityID string) ([]capability.Binding, error)
}
```

`capability.Binding` is shared vocabulary (`code`, `version`, `required`), so the
interface needs no feature-owned type, and `discipline` never imports `ruleset`.
`function.go` injects `discipline/adapter.NewModalityRepository(db)` into
`ruleset.Register`.

The capability catalog is split from the contract because it is shared by every
sports module: it cannot live inside one feature without the others importing
that feature's internals.

## Integration boundaries

### Composition root (`function.go`)

Order matters at four points:

1. Configuration, logger, database. Compose migrations, apply once (see
   [Migrations](#migrations)).
2. Build the capability registry: `Register(builtin.Definitions()...)`, validate,
   `Freeze()`. A duplicate or malformed definition stops startup.
3. Build one state-machine service and freeze its registry only after every
   definition is registered: `idempotency.Definition()` and
   `ruleset.Definition()`. `router` builds it once (`newStateMachines` in
   `app.go`) and hands the same service to the idempotency service and to
   `ruleset.Register`, so a new lifecycle definition is added in one place.
4. Assemble the router: docs, health, `auth.Bootstrap`, `auth.Register`,
   `discipline.Bootstrap` (built-in seeds, after migrations),
   `discipline.Register`, `ruleset.Register`.

### Migrations

One collection, composed by `function.go` and applied once per process. A
migration is identified by its 14-digit prefix — the only value
`bun_migrations` stores — so a module can add migrations without renaming or
reordering an applied one. These prefixes are frozen:

| Prefix | Migration |
|--------|-----------|
| `20260101000000` | `create_users` |
| `20260102000000` | `create_revoked_tokens` |
| `20260103000000` | `create_refresh_tokens` |
| `20260104000000` | `add_password_resets` |
| `20260105000000` | `add_user_roles` |
| `20260106000000` | `repair_users_columns` |
| `20260107000000` | `add_permissions` |
| `20260108000000` | `create_mail_outbox` |
| `20260109000000` | `create_disciplines` |
| `20260110000000` | `create_modalities` |
| `20260111000000` | `create_rulesets` |

The rules:

- `discipline` and `ruleset` each own a `migrations/` package and register into
  the same collection before `database.Migrate`.
- A new prefix is UTC `YYYYMMDDHHMMSS` and must exceed every prefix already
  merged, in every module.
- The up function, the down function and their `registerX` helper stay in the
  `<prefix>_<slug>.go` file, because Bun derives the name from the caller.
- `database.ValidateMigrations` fails startup on a duplicate prefix; the
  composition root calls it on the merged set, because Bun appends a duplicate
  name instead of rejecting it.
- Statements are idempotent: `WithMarkAppliedOnSuccess` re-runs the whole up
  function after a partial failure. `AGENTS.md` already states this rule.
- No migration reads another module's rows or a catalog that can grow.

The last rule is not hypothetical. `20260107000000_add_permissions` seeds
`domain.Catalog()` at run time, so adding a permission there would change what a
fresh database seeds while a migrated database never receives it. That catalog
is frozen by test, and new permissions ship in a new migration.

The shape the composition root converges to, once `ruleset` exists, is one
merged set validated before it is applied. Today `function.go` merges
`auth.Migrations()`, `discipline.Migrations()` and the outbox migrations, then
calls `database.ValidateMigrations` and applies the result; the ruleset slices
add their sets to that list.

### Authorization

New permissions, granted to `admin` by a new idempotent auth migration:

```
disciplines.read  disciplines.create  disciplines.update  disciplines.deactivate
modalities.read   modalities.create   modalities.update   modalities.deactivate
capabilities.read
rulesets.read     rulesets.create     rulesets.update     rulesets.publish
```

- The migration writes the names as literals. It must not call
  `domain.Catalog()`: that function is read by the applied
  `20260107000000_add_permissions` migration and is frozen (see the migration
  document).
- Routes use `web.RequirePermission(checker, "resource.action")` with the same
  literals.
- `rulesets.publish` is separate from `rulesets.update`: authoring a draft and
  making it authoritative are different grants.
- Tests cover 401 without a token, 403 without the permission and success with
  it. A typo in a route literal shows up as a 403 in the positive case.

### State machine

`ruleset.Definition()` has four states and four transitions:

| From | Event | To |
|------|-------|----|
| `draft` | `validate` | `validated` |
| `validated` | `reject` | `draft` |
| `validated` | `publish` | `published` |
| `published` | `supersede` | `superseded` |

A draft is edited while it is `draft`. Publication requires the capability
validation described above and records `actor_id` from the request context. The use case
loads the row, builds the machine from the persisted state, fires the event, then
updates with `WHERE id = ? AND state = ? AND version = ?`; zero rows means a
conflict. The transition row is appended in the same transaction, so audit and
state cannot diverge.

Callbacks stay stateless and never touch the database, per the platform README.

### HTTP and JSON:API

Resource types: `disciplines`, `modalities`, `capabilities` (read-only),
`rulesets`, `ruleset-versions`. Relationships: `modalities` -> `discipline`,
`rulesets` -> `modality`, `ruleset-versions` -> `ruleset`,
`ruleset-versions` -> `capabilities`.

Error mapping follows the existing helpers: 404 unknown id or code, 409
duplicate code or illegal transition, 422 `invalid_attribute` with pointers such
as `/data/attributes/parameters`, 403 missing permission, 401 missing token.
The exact paths are the `/api/admin/...` routes documented in
`internal/docs/openapi.yaml`; mutations follow the existing `/api/admin`
convention. Published and superseded revisions are immutable: their capability
parameters never change, and only `state` and the `published_*` fields move,
with every move appended to `ruleset_version_transitions`.

### Cache

No cache in the MVP. Disciplines and modalities are single-row SQLite reads and
an admin write would need invalidation. Published ruleset versions are immutable
and are the first candidate for `cache.Remember` keyed by ruleset id and
revision, after the read path is measured. Drafts are never cached.

## Constraints and unresolved dependencies

1. **Organizations do not exist.** The catalog is platform-global for the MVP.
   The unique indexes are named and standalone so an `organization_id` scope can
   be added by a migration that drops and recreates one index, without a SQLite
   table rebuild. Whether custom disciplines become organization-scoped is
   unresolved; built-ins stay platform-global either way.
2. **Competitions do not exist.** Rulesets are scoped to a modality and
   nothing else. A competition binding will be a new table referencing an
   immutable `ruleset_versions.id`; it must never mutate a published snapshot.
3. **Age and gender are not modalities.** The modality model keeps them separate.
   They belong to competition categories later and must not leak into the
   discipline or modality tables.
4. **No official regulations.** The built-in definitions ship as editable draft
   templates with `source = builtin` and documentation that the parameters are
   defaults, not approved league rules.
5. **Foreign keys are not enforced.** `database.Open` does not enable
   `PRAGMA foreign_keys`, so `REFERENCES` documents intent and the use cases
   enforce the rules. Enabling the pragma is a separate platform decision
   because a caller-supplied `DATABASE_URL` can omit it.
6. **Capability schema evolution.** A version bump makes older published
   revisions historical; they stay readable and are never revalidated. A new
   revision is required to adopt the new schema. Whether historical revisions
   appear in list responses by default is unresolved.

## Implementation order

| Step | Builds on |
|------|-----------|
| Discipline catalog | this document, migration composition |
| Modalities | the catalog |
| Capability registry | `platform/capability` |
| Rulesets | modalities, capability registry |
| Publication | rulesets, the hoisted state-machine service |
| Authorization | the catalog through publication, the new permission migration |
| JSON:API resources | everything above |
| Built-in definitions | the catalog through rulesets, `Bootstrap` |
| Tests | each slice |
| Documentation | the slices and the OpenAPI document |

## Verification of the acceptance criteria

| Criterion | Proof |
|-----------|-------|
| Applied migration identifiers preserved | The ten prefixes are listed and frozen here. The auth and discipline migration tests pin their own prefixes, `TestMigrationsCoverEverySlice` asserts the merged set, and `database.ValidateMigrations` rejects a reused prefix at startup. |
| Collisions and ordering addressed | Startup validation, the repository-wide test and the prefix rules above. |
| No assumption of teams, periods or sets | Schema has no such columns; the chess counterexample and a zero-binding modality are valid. |
| Decision records constraints and unresolved dependencies | This document, sections above. |
