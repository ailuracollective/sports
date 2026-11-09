# Discipline catalog

## Specs

- **S1** — From the request (issue #13), "feat: implement the sports discipline
  catalog":
  > Provide a stable persistent discipline catalog.
- **S2** — Scope, verbatim:
  > Domain model, invariants and identifiers
  > System-provided versus custom definitions
  > Bun/SQLite repository and migrations
  > Create, retrieve, list and safe deactivation use cases
- **S3** — Acceptance criteria, verbatim:
  > Unique stable codes and identifiers are enforced
  > Invalid and duplicate definitions are rejected
  > Referenced disciplines cannot be destructively deleted
  > Persistence and use-case tests cover successful and failing paths
- **S4** — Non-goals and dependencies, verbatim:
  > Modalities, rulesets and organization assignment.
  > Dependencies: Architecture decisions in sub-issue 1.
- **S5** — Constraints, verbatim:
  > Follow `api/AGENTS.md`, Clean Architecture and existing platform
  > conventions. Do not modify applied migrations or duplicate shared
  > infrastructure.
- **S6** — Decisions inherited from `api/docs/discipline-boundaries.md` (the #12
  deliverable): `internal/discipline` owns `disciplines` (id, code, name,
  description, source, active, timestamps); code `^[a-z][a-z0-9_-]{1,63}$`,
  immutable, unique via the named standalone index `disciplines_code_key`;
  source `builtin|custom`; nothing is hard-deleted; a new migration prefix must
  exceed every prefix already merged in every module.
- **S7** — Evidence read before writing: `internal/auth/{domain,usecase,adapter,migrations}`,
  `internal/platform/apperr`, `internal/platform/database`,
  `internal/platform/mail/outbox/migrations`, `function.go`, `function_test.go`,
  `api/docs/discipline-boundaries.md`.

## Tasks

- **T1** — Slice root, migration `20260109000000_create_disciplines` (named
  unique code index, source check) and composition into `allMigrations`.
  ✅ `f0bad4c`. Ruta: inline (trigger: none).
- **T2** — Domain entity, normalization, code invariant and validation errors.
  ✅ `f0bad4c`. Ruta: inline (trigger: none).
- **T3** — Bun repository: create, by id, list, deactivate.
  ✅ `f0bad4c`. Ruta: inline (trigger: none).
- **T4** — Use cases: create, retrieve, list, deactivate.
  ✅ `faae034`. Ruta: inline (trigger: none).
- **T5** — Tests for every layer and the composition root; refresh the decision
  document status and its frozen-prefix table (the outbox prefix was missing).
  ✅ `f0bad4c` and this commit.

## Log

- **L1** — Original request: issue #13, "feat: implement the sports discipline
  catalog", child of #11 and dependent on #12, whose decision document is
  `api/docs/discipline-boundaries.md`. The user chose to implement this
  sub-issue first.
- **L2** — Scope boundary: #13 ships no HTTP. JSON:API resources are #19, the
  permission migration is #18 and built-in football/basketball seeds are #20.
  This change therefore adds no `Register`, no `Bootstrap` and no OpenAPI
  entry; a stub for either would be dead code.
- **L3** — The codebase had no `database.ValidateMigrations` when #13 started.
  The composed set is `allMigrations` in `function.go`; a duplicate 14-digit
  prefix is a duplicate Bun migration name, which Bun appends silently instead
  of rejecting, so cut 3 below adds the startup guard the decision document
  promises. It also adds no new validation API beyond that function.
- **L4** — Outbox migration `20260108000000` predates the frozen table in the
  decision document; the new prefix is `20260109000000` and the table gains the
  missing row.
- **L5** — Completion: T1–T5 done. `gofmt -l -w` changed nothing, `go vet ./...`
  was clean and `go test ./...` passed for the whole API, discipline packages
  included; the repository test applies the migration to an in-memory SQLite and
  covers the round trip, duplicate code, missing id, list order and repeated
  deactivation. The composition test asserts every slice's prefix reaches the
  merged set. Risk: item 1 (new migration and persisted format). Next: #14
  modalities, whose new prefix must exceed `20260109000000`.
- **L6** — RDD high-risk review (`review-fb6c2701a5ecae2a`, four lenses) found no
  blockers, five advisories and three contradictions. Fixed in the cut that
  follows: `database.ValidateMigrations` now rejects a duplicate prefix at
  startup (Bun appends duplicates silently, so the earlier test-only guard was
  the wrong claim), the decision document and L3 say what the code does, the
  README lists the slice and its table, and the repository test proves the row
  survives deactivation and a built-in row round-trips. Left as advisories: the
  two-statement deactivation (idempotent and retry-safe) and the generic
  constraint→conflict mapping.
- **L7** — Second RDD review (`review-f918b04346668b55`, four lenses) found no
  blockers, six advisories and two documentation contradictions. Fixed the
  composition snippet (it now describes the current merged set and what #16/#17
  add), the verification-table claim and the T4 attribution. Left as advisories,
  because they do not change reviewed behavior: the duplicate-prefix guard lives
  in the composition root rather than inside `Migrate`; the composition test pins
  three of the nine prefixes; the `code` tiebreak, duplicate-id and schema-check
  cases are untested.
