# Discipline modalities

## Specs

- **S1** — From the request (issue #14), "feat: support discipline modalities":
  > Football 11 and football 7, or basketball 5x5 and 3x3, are modalities of the
  > same discipline; age categories and gender classifications are separate
  > concerns.

  Goal:
  > Represent and maintain modalities under disciplines without encoding
  > assumptions about team sizes or scoring.
- **S2** — Scope, verbatim:
  > Define modality identity and parent association
  > Support built-in and custom modalities within supported capabilities
  > Implement persistence and use cases
  > Define safe update and deactivation behavior
- **S3** — Acceptance criteria, verbatim:
  > A discipline can have multiple unique modalities
  > Modality codes are unique within the defined scope
  > Modalities remain distinct from age and gender categories
  > Invalid parent references and destructive changes are rejected
  > Tests cover modality lifecycle and persistence
- **S4** — Non-goals and dependencies, verbatim:
  > Sport-specific game execution and competition categories.
  > Dependencies: Discipline catalog.
- **S5** — Constraints, verbatim:
  > Follow `api/AGENTS.md`, Clean Architecture and existing platform
  > conventions. Do not modify applied migrations or duplicate shared
  > infrastructure.
- **S6** — Decisions inherited from `api/docs/discipline-boundaries.md`:
  `internal/discipline` owns `disciplines` and `modalities`; `modalities` holds
  `id, discipline_id -> disciplines(id), code, name, description, source,
  active, created_at, updated_at`; the unique index is the named standalone
  `modalities_discipline_code_key (discipline_id, code)`; code
  `^[a-z][a-z0-9_-]{1,63}$` is immutable; source is `builtin|custom`; nothing is
  hard-deleted; a row cannot be deactivated while an active child depends on it;
  a new migration prefix must exceed every prefix already merged.
- **S7** — Scope boundary: capability bindings (`modality_capabilities`) are
  issue #15's registry work and are not a dependency of this issue, so this
  change stores no binding rows. HTTP, authorization and built-in seeds remain
  #19, #18 and #20 (as with the discipline catalog, #13). Age and gender stay
  out of the schema entirely.
- **S8** — Evidence read before writing:
  `api/internal/discipline/{domain,usecase,adapter,migrations}`,
  `api/internal/platform/{apperr,database}`, `api/function.go`,
  `api/function_test.go`, `api/docs/discipline-boundaries.md`, `api/README.md`,
  `odd/tasks/discipline-catalog.md`.

## Tasks

- **T1** — Domain: `Modality` entity, shared definition-field validation and
  modality validation. ✅ `b92277f`. Ruta: inline (trigger: none).
- **T2** — Migration `20260110000000_create_modalities` (named unique index,
  source check), composed by the discipline slice, plus the frozen-prefix
  documents. ✅ `441bb26`. Ruta: inline (trigger: none). Risk: item 1 (new
  migration and persisted format).
- **T3** — Bun adapter: modality model, converters and repository (create, by
  id, list by discipline, update metadata, deactivate); built-in round-trip and
  duplicate code within one discipline. ✅ `3cce2aa`. Ruta: inline (trigger:
  none).
- **T4** — Use cases: create (parent must exist and be active), get, list by
  discipline, update name/description, deactivate. ✅ `17820e0`. Ruta: inline
  (trigger: none).
- **T5** — Reject deactivating a discipline that still has an active modality,
  in the same conditional UPDATE as the deactivation. ✅ `b61a83d`. Ruta:
  inline (trigger: none).
- **T6** — Tests for every layer, the composition root's merged set and the new
  deactivation guard; align the README, the decision document and this log.
  ✅ `630ada2` and this commit. Ruta: inline (trigger: none).

## Log

- **L1** — Original request: issue #14, "feat: support discipline modalities",
  child of #11 and dependent on the discipline catalog (#13).
- **L2** — Scope boundary: no HTTP `Register`, no `Bootstrap` and no OpenAPI
  entry, exactly like #13; a stub for either would be dead code. Capability
  bindings need the frozen capability registry from #15 before a binding row can
  be validated, so they are not stored here.
- **L3** — The design document says the parent deactivation guard runs "in the
  use case ... in the same transaction". The slice has no transaction port, so
  the guard is one conditional `UPDATE ... WHERE NOT EXISTS (active child)`,
  which is stronger than a separate use-case check: check and write cannot
  diverge. The document is corrected in the same change.
- **L4** — Completion: T1–T6 done. `make format` changed nothing, `make lint`
  (`go vet ./...` plus the web lint) was clean and `make test` passed for the
  whole repository. The adapter test applies every discipline migration to an
  in-memory SQLite and covers the round trip, duplicate code within one
  discipline, the same code under two disciplines, invalid and inactive parents,
  repeated deactivation, the code tie-break and the discipline guard. A schema
  test pins the modality columns, so an age or gender column cannot appear
  unnoticed. RDD reviewed the persistence commit (`review-77753f45703ca1d1`,
  focus risk) and approved it with no blockers. Its list-order advisory was real
  and is fixed by `630ada2`; its constraint-mapping advisory (the CHECK `source`
  and the foreign-key code are not in `database.IsConstraintViolation`) stays
  latent because the use case validates both before the write. Risk: item 1
  applied to T2 only (migration); the guard names no high-risk item because its
  tests fail without it.
