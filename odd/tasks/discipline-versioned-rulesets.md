# Versioned discipline rulesets

## Specs

- **S1** — From the request, "implement versioned discipline rulesets":
  > Sports regulations change between seasons and competitions. Mutating a
  > published configuration would compromise historical interpretation.
  > Persist ruleset identities and revisions linked to compatible modalities
  > and capability schemas.
- **S2** — Scope, verbatim:
  > Ruleset and version domain models
  > Typed configuration storage and schema compatibility
  > Draft revision creation and retrieval
  > Bun/SQLite persistence and optimistic concurrency
- **S3** — Acceptance criteria, verbatim:
  > Rulesets support multiple revisions
  > Published revision data is immutable
  > Historical versions remain addressable
  > Invalid references and version conflicts are rejected
  > Schema evolution does not silently reinterpret previously published data
  > Tests cover version history and concurrency
- **S4** — Non-goals and dependencies, verbatim:
  > Competition assignment and executable disciplinary rules.
  > Dependencies: Capability registry.
- **S5** — Constraints, verbatim:
  > Follow `api/AGENTS.md`, Clean Architecture and existing platform
  > conventions. Do not modify applied migrations or duplicate shared
  > infrastructure.
- **S6** — Decisions inherited from `api/docs/discipline-boundaries.md`:
  `internal/ruleset` owns `rulesets`, `ruleset_versions` and
  `ruleset_version_capabilities`; `capability_version` is stored per row, so a
  schema bump cannot reinterpret a published snapshot;
  `ruleset_versions.version` is the optimistic-concurrency counter; a ruleset's
  `code` is unique within its modality and named standalone indexes make later
  scopes cheap; the modality link is enforced by a consumer-declared port
  (`ModalityCatalog`), never by importing the discipline slice.
- **S7** — Scope boundary: lifecycle transitions, the state-machine
  definition, audit rows and the transition table belong to the future
  publication change; HTTP, authorization and built-in seeds belong to later
  changes (as with the catalog and the modality changes, no `Register` ships
  here). Capability bindings (`modality_capabilities`) are not stored: the
  publication change validates them at publish time, and the seeds change
  populates them.
- **S8** — Evidence read before writing:
  `api/internal/discipline/{domain,usecase,adapter,migrations}`,
  `api/internal/platform/capability/{capability.go,usecase,builtin}`,
  `api/internal/platform/{apperr,database}`, `api/function.go`,
  `api/function_test.go`, `api/docs/discipline-boundaries.md`,
  `api/README.md`, `odd/tasks/discipline-modalities.md`.

## Tasks

- **T1** — Domain: `Ruleset`, `Version` and `CapabilityValue`, lifecycle state
  constants with `Editable`, code and capability validation. No infrastructure
  imports; the code pattern duplicates the discipline domain because a feature
  never imports another feature's internals.
- **T2** — Migration `20260111000000_create_rulesets` (three tables, state
  check, two named unique indexes), composed by the ruleset slice and merged
  in `function.go`. Risk: item 1 (new migration and persisted format).
- **T3** — Bun adapter: ruleset and version repositories. `Create` assigns the
  next revision in a transaction; `UpdateDraft` carries state and counter in
  the UPDATE, so drafts and immutability share one guard. The parameters of a
  published revision are never touched by this slice.
- **T4** — Use cases: create ruleset (modality must exist and be active),
  create draft revision (parameters validated against the recorded capability
  version via the shared catalog), get by id and by revision, list history,
  update draft with an expected counter.
- **T5** — Tests for every layer and the composition root's merged set; align
  the README, the decision document and this log.

## Log

- **L1** — Original request: implement versioned discipline rulesets, built on
  the capability registry.
- **L2** — Scope boundary: no HTTP `Register`, no OpenAPI entry and no
  lifecycle transitions, exactly like the catalog and the modality changes; a
  stub for any of them would be dead code. The `state` column exists because
  the revision model needs it, but only `draft` is ever written: `validated`,
  `published` and `superseded` are seeded by tests to pin the immutability
  guard the publication change will exercise through real transitions.
- **L3** — The design document's port sketch (`ModalityCapabilities` over the
  `modality_capabilities` table) is not implemented here: that table has never
  been created, and binding enforcement belongs to the publication change.
  The port this change declares is narrower (`ActiveModality`), satisfied by
  the discipline adapter when the routes are wired. The document's ruleset
  milestones (status, frozen prefixes) are corrected in this change.
- **L4** — Two findings during implementation: Bun maps a bare `Version`
  field to column `version`, so the capability row needs an explicit
  `capability_version` tag; and a SQL `NULL` map marshals to `null` JSON,
  which does not round-trip to an empty map, so storage normalizes `nil` to
  `{}`. A stale-counter retry additionally gets `apperr.ErrConflict`, not a
  replay, because the counter and state live in the UPDATE's WHERE clause.
- **L5** — Completion: T1–T5 done. `make format` changed nothing, `make lint`
  (`go vet ./...`) was clean and `make test` passed for the whole
  repository. Tests cover sequential per-ruleset numbering, history
  addressability after later revisions, stale-counter rewrites, published
  immutability, the same code under two modalities, a v9 snapshot read back
  verbatim without consulting the registry, and the schema columns staying
  structure-free. Risk: item 1 applied to T2 only (migration).
- **L6** — Review fix: `Create` read `MAX(revision)+1` in a deferred
  transaction and assumed the unique index turns races into
  `apperr.ErrConflict`. A probe with two pooled connections showed the loser
  getting `SQLITE_BUSY` (5) instead — deferred transactions do not wait out
  a started snapshot — which escaped the constraint mapping as a 500. The
  adapter now maps `database.IsBusy` (codes 5 and 517) to
  `apperr.ErrConflict`, with `TestIsBusy` (a real lock on a file database)
  and `TestVersionRepositoryConcurrentCreatesConflict` (six goroutines over a
  WAL database, every loser conflicts) covering it. The review's `List`
  N+1 suggestion stays deferred as originally decided: admin-scale history
  lists are small, and a batch fetch is cheaper once the read path is wired
  in the HTTP change.
