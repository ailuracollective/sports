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
- **S6** — Definitions: the service is generic. The two required examples
  (orders: `pending → confirmed → processing → completed`, `pending →
  cancelled`; requests: `draft → submitted → approved`, `submitted →
  rejected`) live in tests and documentation only. No production feature slice,
  migration, repository or HTTP route is added: the user clarified that "solo
  era el servicio nada mas".
- **S7** — Persistence and concurrency guidance: documentation shows how a use
  case loads an entity, creates a machine from the persisted state, fires the
  event, reads the new state and persists it behind an optimistic `version`
  check plus a conditional previous-state update. The FSM never touches the
  database, a transaction or an HTTP handler.
- **S8** — Integration surface: `Service` is injected through constructors from
  the composition root when a future slice adopts it. The service has no
  globals, no Gin dependency and no knowledge of auth, orders or requests.
- **S9** — Tests: contract/registry tests and adapter tests (translation,
  custom initial state, valid/invalid transitions, unknown event/definition/
  state, callbacks, error translation, instance isolation and concurrency).
  No use-case, repository or handler tests are added because those layers are
  out of scope.
- **S10** — Documentation: API README architecture and a dedicated
  `internal/platform/statemachine/README.md` covering registration, instance
  creation, event execution, callbacks, persistence/concurrency guidance and
  the two module examples.
- **S11** — Verification: `go test ./...`, `go test -race ./...`,
  `go vet ./...`, `make format` and `make lint` from `api/`.
- **S12** — Constraints: no globals or service locators, no new abstraction
  without a consumer, no custom FSM engine, and no Gin or FSM types in domain
  or use cases.

## Tasks

- **T1** — ODD record and Engram mirror. ✅ `d683449`.
- **T2** — Contract, registry and contract tests. ✅ `d683449`.
- **T3** — `looplab/fsm` adapter and adapter tests. ✅ `d683449`,
  error-isolation fix `890498a`.
- **T4** — Usage documentation with the two module examples. ✅ this commit.
- **T5** — Full verification and RDD assessment per commit. ✅ below.

## Log

- **L1** — Original request (Spanish): implement a centralized, reusable state
  machine service with `looplab/fsm` isolated in infrastructure, a
  provider-neutral contract, bootstrap registration, isolated instances,
  use-case/persistence integration with concurrency protection, tests,
  documentation and two consuming modules.
- **L2** — Scope correction from the user: "solo era el servicio nada mas".
  The implementation was reduced to the central service. The orders and
  requests slices that had been started were removed before being committed;
  those two machines remain as test fixtures and documentation examples only.
- **L3** — Implementation decisions:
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
- **L4** — Verification (2026-11-07, from `api/`):
  - `go test ./...`: pass.
  - `go test -race ./internal/platform/statemachine/...`: pass.
  - `go test -race ./...`: pass.
  - `go vet ./...`: pass.
  - `make format` and `make lint` from the repo root: pass.
  - Contract tests cover registration, duplicates, freeze, definition
    validation and concurrent registration. Adapter tests cover both example
    definitions, custom initial state, valid/invalid transitions, unknown
    event/definition/state, callbacks and vetoes, context propagation,
    instance isolation, concurrent `Fire`, and the absence of `fsm` types in
    returned errors.
  - RDD: `d683449` and `890498a` assessed `under_budget`; no review was due.
- **L5** — Limitations:
  - The service intentionally does not provide persistence, transactions,
    auth or HTTP endpoints. The README shows the use-case pattern, including
    optimistic concurrency, but a consuming slice must implement it.
  - Callbacks are part of a shared definition and must be stateless.
    Entity-specific data belongs in `context.Context`.
  - `EnterState` and `AfterEvent` errors cannot roll back the state change;
    the contract documents that pre-transition hooks are for invariants.
  - Async transitions, metadata and visualizers from `looplab/fsm` are not
    exposed. They are not needed by the current consumers and would widen the
    contract.
  - The registry validates identifier syntax (`[a-z0-9][a-z0-9._-]*`), which is
    stricter than the library. This keeps names stable for logs and JSON.
