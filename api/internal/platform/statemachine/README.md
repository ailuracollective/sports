# State machine service

The API uses one provider-neutral state machine service. Feature slices define
their own states and transitions; the service builds isolated machine instances
and executes events. `github.com/looplab/fsm` is an implementation detail of the
adapter and never reaches domain or use-case code.

## Layout

```
internal/platform/statemachine/          contract, registry and errors
internal/platform/statemachine/looplab/  the only package that imports looplab/fsm
```

This mirrors the cache layout (`cache` contract plus `cache/valkey` adapter).
Domain and use-case packages import `internal/platform/statemachine`, never
`statemachine/looplab` and never `github.com/looplab/fsm`.

## Contract

- `State` and `Event` are named strings owned by the consuming slice.
- `Definition` carries the machine name, default initial state, optional state
  list, transitions and optional callbacks. It contains no entity data.
- `Registry` validates and stores definitions. It is safe for concurrent use
  and becomes immutable after `Freeze`.
- `Service.New(name, initial)` returns an isolated `Machine`.
- `Machine.State()`, `Machine.Can(event)` and `Machine.Fire(ctx, event)` are
  the runtime operations.
- The typed sentinels are `ErrUnknownDefinition`, `ErrUnknownState`,
  `ErrUnknownEvent`, `ErrTransitionNotAllowed`, `ErrNoTransition`,
  `ErrCallback`, `ErrDuplicateDefinition`, `ErrInvalidDefinition`,
  `ErrRegistryFrozen`, `ErrTransitionInProgress` and `ErrInternal`.

`Fire` is the only operation that takes a `context.Context`; it reaches
callbacks so they can use request-scoped values. Read-only operations do not
need a context.

## Registering definitions

Definitions are registered during bootstrap, before the service is built. Each
module exposes its own `Definition()` function; the composition root is the
only place that knows every module.

```go
registry := statemachine.NewRegistry()
if err := registry.Register(orders.Definition(), requests.Definition()); err != nil {
    return fmt.Errorf("register state machines: %w", err)
}
registry.Freeze()

machines, err := looplab.NewService(registry)
if err != nil {
    return fmt.Errorf("build state machine service: %w", err)
}

orders.Register(router, db, machines)   // injected by constructor
requests.Register(router, db, machines) // same service, different definitions
```

`Register` validates the whole batch first: identifier syntax, the default
initial state, listed states, transition endpoints, self transitions and
duplicate `(from, event)` pairs. It adds nothing when any definition fails, and
rejects duplicate names. `looplab.NewService` refuses a registry that was not
frozen, so a request can never observe a partially registered catalog.

## Definition examples

Orders (`pending → confirmed → processing → completed`, plus
`pending → cancelled`):

```go
func Definition() statemachine.Definition {
    return statemachine.Definition{
        Name:    "orders",
        Initial: "pending",
        States:  []statemachine.State{"pending", "confirmed", "processing", "completed", "cancelled"},
        Transitions: []statemachine.Transition{
            {From: "pending", Event: "confirm", To: "confirmed"},
            {From: "pending", Event: "cancel", To: "cancelled"},
            {From: "confirmed", Event: "process", To: "processing"},
            {From: "processing", Event: "complete", To: "completed"},
        },
    }
}
```

Requests (`draft → submitted → approved`, plus `submitted → rejected`):

```go
func Definition() statemachine.Definition {
    return statemachine.Definition{
        Name:    "requests",
        Initial: "draft",
        States:  []statemachine.State{"draft", "submitted", "approved", "rejected"},
        Transitions: []statemachine.Transition{
            {From: "draft", Event: "submit", To: "submitted"},
            {From: "submitted", Event: "approve", To: "approved"},
            {From: "submitted", Event: "reject", To: "rejected"},
        },
    }
}
```

Both definitions use the same service. Adding a third module only requires
another `Definition()` and one `Register` call in the composition root; the
service itself is unchanged.

## Creating instances and running events

A machine instance owns its current state. Never share one between entities,
and never store an entity's state in a global definition. Create a new instance
from the state recovered from persistence:

```go
func (t *Transition) Execute(ctx context.Context, orderID, event string) (domain.Order, error) {
    order, err := t.orders.ByID(ctx, orderID)
    if err != nil {
        return domain.Order{}, err
    }

    machine, err := t.machines.New("orders", statemachine.State(order.Status))
    if err != nil {
        return domain.Order{}, fmt.Errorf("create order machine: %w", err)
    }
    if err := machine.Fire(ctx, statemachine.Event(event)); err != nil {
        switch {
        case errors.Is(err, statemachine.ErrUnknownEvent):
            return domain.Order{}, domain.ErrUnknownEvent
        case errors.Is(err, statemachine.ErrTransitionNotAllowed):
            return domain.Order{}, domain.ErrInvalidTransition
        default:
            return domain.Order{}, err
        }
    }

    next := domain.Status(machine.State())
    return t.orders.UpdateStatus(ctx, order.ID, order.Status, next, order.Version)
}
```

Use `Can` for a cheap pre-check when the caller only needs a boolean; `Fire`
remains authoritative and returns the detailed error.

Instances are isolated: firing one machine never changes another, even when
both were built from the same definition. `Fire` calls on the same instance are
serialized, and `State`/`Can` are safe to call concurrently. That in-memory
safety does not replace persistence concurrency control.

## Callbacks

Callbacks are optional and use contract types only:

```go
definition.Callbacks = statemachine.Callbacks{
    BeforeEvent: func(ctx context.Context, from statemachine.State, event statemachine.Event) error {
        return nil // return an error to veto
    },
    LeaveState: func(ctx context.Context, from, to statemachine.State, event statemachine.Event) error {
        return nil // return an error to veto
    },
    EnterState: func(ctx context.Context, from, to statemachine.State, event statemachine.Event) error {
        return nil
    },
    AfterEvent: func(ctx context.Context, from, to statemachine.State, event statemachine.Event) error {
        return nil
    },
}
```

`BeforeEvent` and `LeaveState` run before the state changes and can veto the
transition. `EnterState` and `AfterEvent` run after the change: their error is
returned wrapped in `ErrCallback`, but the machine is already in the new state.
Use the pre-transition hooks for invariants and the post-transition hooks for
logging or notifications that tolerate failure.

Callbacks belong to the shared definition, so they must be stateless. Pass
entity-specific data through `context.Context` or fire the event from a use
case that already has the entity.

## Persistence and concurrency

The FSM never accesses the database and never opens a transaction. The use case
owns the coordination and the repository owns the update. Protect against lost
updates with an optimistic version check and, when possible, a conditional
previous-state update:

```sql
UPDATE orders
SET status = ?, version = version + 1, updated_at = ?
WHERE id = ? AND status = ? AND version = ?
```

If zero rows are affected the write lost against another request; return a
conflict so the client reloads and retries. The in-memory machine is discarded
after the use case returns, so a concurrent event on another API instance
cannot be detected by the machine itself. Database concurrency control is what
keeps the persisted state consistent.

## Replacing the provider

Only `internal/platform/statemachine/looplab` imports `github.com/looplab/fsm`.
To use another library, add a sibling adapter that implements
`statemachine.Service` and `statemachine.Machine`, then change the constructor
call in the composition root. Definitions, use cases, handlers and tests do not
change.
