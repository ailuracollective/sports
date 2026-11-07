# Centralized state machine service

## Specs

- **S1** — From the request: "Implementa un servicio centralizado de máquinas
  de estado (*State Machine Service*) para el backend Go + Gin utilizando
  `github.com/looplab/fsm`, siguiendo estrictamente los principios de Clean
  Architecture, Dependency Inversion y separación de responsabilidades."
  Scope: the Go API (`api/`). The web app is unchanged.
- **S2** — Existing conventions analyzed before writing: vertical slices under
  `internal/<domain>/` (`domain`, `usecase`, `adapter`, `migrations`), shared
  contracts and infrastructure under `internal/platform/`, one composition
  root (`function.go`), Bun/SQLite repositories, JSON:API over Gin and
  standard-library tests. The closest analogue is the cache contract in
  `internal/platform/cache` plus its `cache/valkey` adapter. No entity currently
  has a lifecycle state, so the state machine service needs both a provider and
  two example consumers.
- **S3** — Contract: `internal/platform/statemachine` defines `State`, `Event`,
  `Transition`, `Definition`, `Callbacks`, `Machine`, `Service` and typed
  errors. No file in the contract imports or mentions `looplab/fsm`; the
  `Machine` interface exposes only `Definition`, `State`, `Can` and `Fire`.
  `Fire` takes `context.Context`; read-only operations do not.
- **S4** — Registry: `statemachine.Registry` is a concurrency-safe, immutable
  after `Freeze` registry. `Register` validates every definition first
  (identifier syntax, initial state, listed states, transitions, duplicates)
  and adds all of them atomically. Bootstrap freezes it before the adapter is
  built; late registration returns `ErrRegistryFrozen`.
- **S5** — Adapter: `internal/platform/statemachine/looplab` is the only
  package that imports `github.com/looplab/fsm`. It translates definitions,
  builds one `*fsm.FSM` per machine, maps callbacks, serializes `Fire` calls,
  and translates library errors into the contract sentinels. No `fsm` type,
  error or configuration value escapes the adapter.
- **S6** — Definitions: orders (`pending → confirmed → processing →
  completed`, `pending → cancelled`) and requests (`draft → submitted →
  approved`, `submitted → rejected`) are owned by their feature slices and
  registered by the composition root. The central service knows neither
  entity.
- **S7** — Persistence: use cases load the entity, create a machine from the
  persisted state, fire the event, and persist the new state with an optimistic
  `version` check plus a conditional previous-state update. The FSM never
  touches the database or a transaction. A stale version returns
  `apperr.ErrConflict`; an unknown event and an invalid transition are distinct
  domain errors.
- **S8** — HTTP: `orders` and `requests` mount authenticated JSON:API routes.
  Handlers translate documents to use-case calls; they never see an FSM.
  Authentication is injected as `web.Authenticator` from the composition root,
  so neither feature imports the auth slice.
- **S9** — Tests: contract/registry tests, adapter tests (translation, custom
  initial state, valid/invalid transitions, unknown event/definition/state,
  callbacks, error translation, instance isolation, concurrency), use-case
  tests with fake ports and fake machines, repository tests over in-memory
  SQLite, and handler tests through `httptest`.
- **S10** — Documentation: API README architecture and a dedicated
  `inner platform/statemachine/README.md` covering registration, instance
  creation, event execution, callbacks, persistence/concurrency and the two
  module examples.
- **S11** — Verification: `go test ./...`, `go test -race ./...`,
  `go vet ./...`, `make format` and `make lint` from `api/`.
- **S12** — Constraints: no globals or service locators, no new abstraction
  without a consumer, no custom FSM engine, and no Gin or FSM types in domain
  or use cases.

## Tasks

- **T1** — ODD record and Engram mirror.
- **T2** — Contract, registry and contract tests.
- **T3** — `looplab/fsm` adapter and adapter tests.
- **T4** — Orders slice: domain, definition, use cases, repository, migration,
  handler and tests.
- **T5** — Requests slice: domain, definition, use cases, repository,
  migration, handler and tests.
- **T6** — Composition root wiring, auth authenticator export, OpenAPI and
  README updates.
- **T7** — Full verification and RDD assessment per commit.

## Log

- **L1** — Original request (Spanish): implement a centralized, reusable state
  machine service with `looplab/fsm` isolated in infrastructure, a
  provider-neutral contract, bootstrap registration, isolated instances,
  use-case/persistence integration with concurrency protection, tests,
  documentation and two consuming modules.
- **L2** — Implementation decisions:
  - The contract lives in `internal/platform/statemachine` (shared platform
    contract) and the adapter in `statemachine/looplab`, mirroring
    `cache`/`cache/valkey`. This keeps the dependency direction inward and the
    provider replaceable.
  - `Registry` is a concrete contract-layer type, not an interface: registration
    is a bootstrap concern and the adapter consumes an immutable snapshot. The
    runtime `Service`/`Machine` interfaces are the only interfaces use cases
    depend on.
  - `looplab/fsm` v1.0.4 callbacks cannot return errors; `BeforeEvent` and
    `LeaveState` veto through `Event.Cancel`, while `EnterState` and
    `AfterEvent` record the first error after the state has changed. This is
    documented so callers do not use post-transition callbacks for invariants.
  - Orders and requests are real vertical slices with migrations, authenticated
    JSON:API routes and optimistic concurrency, not test-only examples. The
    state machine service is the only shared piece; each module owns its
    definition and coordination use case.
- **L3** — Verification: pending.
