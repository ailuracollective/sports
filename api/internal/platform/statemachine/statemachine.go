// Package statemachine defines the provider-neutral state machine contract
// shared by the API slices.
//
// Domain code and use cases depend on Service and Machine, never on the
// concrete provider. The looplab/fsm adapter lives in the looplab subpackage,
// so replacing the library does not change this contract. Definitions are pure
// data and callbacks are plain functions with contract types only.
package statemachine

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// State is a named state of a machine. Values are owned by the consuming
// slice; the contract only requires them to be validated identifiers.
type State string

// String returns the state as a plain string.
func (s State) String() string { return string(s) }

// Event is a named transition trigger. Values are owned by the consuming
// slice; the contract only requires them to be validated identifiers.
type Event string

// String returns the event as a plain string.
func (e Event) String() string { return string(e) }

// MaxIdentifierLength bounds machine names, states and events in bytes.
const MaxIdentifierLength = 64

// Transition is one directed edge: From is left by firing Event and To is
// entered.
type Transition struct {
	From  State
	Event Event
	To    State
}

// Callbacks are optional hooks around a transition. A nil hook is ignored.
//
// BeforeEvent and LeaveState run before the state changes and may veto the
// transition by returning an error. EnterState and AfterEvent run after the
// state has changed: their error is reported to the caller and wrapped with
// ErrCallback, but it cannot roll the machine back. Use BeforeEvent or
// LeaveState for invariants.
type Callbacks struct {
	// BeforeEvent runs before every event. Returning an error cancels the
	// transition and leaves the current state unchanged.
	BeforeEvent func(ctx context.Context, from State, event Event) error
	// LeaveState runs before the machine leaves from. Returning an error
	// cancels the transition and leaves the current state unchanged.
	LeaveState func(ctx context.Context, from, to State, event Event) error
	// EnterState runs after the machine enters to. Returning an error is
	// reported, but the state change is already visible.
	EnterState func(ctx context.Context, from, to State, event Event) error
	// AfterEvent runs after every completed event. Returning an error is
	// reported, but the state change is already visible.
	AfterEvent func(ctx context.Context, from, to State, event Event) error
}

// Definition is a reusable machine definition. It carries no entity data:
// every machine instance owns its own current state.
//
// States is optional. When it is present, the initial state and every
// transition endpoint must be listed, which catches typos at bootstrap. When
// it is empty, the contract infers the known states from Initial and the
// transitions.
type Definition struct {
	Name        string
	Initial     State
	States      []State
	Transitions []Transition
	Callbacks   Callbacks
}

// Validate reports whether the definition is usable. The registry calls it
// during registration; consumers normally do not need to call it directly.
func (d Definition) Validate() error {
	return d.validate()
}

func (d Definition) validate() error {
	if err := validateIdentifier("machine name", d.Name); err != nil {
		return err
	}
	if err := validateIdentifier("initial state", string(d.Initial)); err != nil {
		return err
	}

	states := make(map[State]struct{}, len(d.States))
	for i, state := range d.States {
		if err := validateIdentifier(fmt.Sprintf("states[%d]", i), string(state)); err != nil {
			return err
		}
		if _, ok := states[state]; ok {
			return invalidf("state %q is listed more than once", state)
		}
		states[state] = struct{}{}
	}
	if len(states) > 0 {
		if _, ok := states[d.Initial]; !ok {
			return invalidf("initial state %q is not in states", d.Initial)
		}
	}

	edges := make(map[edgeKey]struct{}, len(d.Transitions))
	for i, transition := range d.Transitions {
		if err := validateIdentifier(fmt.Sprintf("transitions[%d].From", i), string(transition.From)); err != nil {
			return err
		}
		if err := validateIdentifier(fmt.Sprintf("transitions[%d].Event", i), string(transition.Event)); err != nil {
			return err
		}
		if err := validateIdentifier(fmt.Sprintf("transitions[%d].To", i), string(transition.To)); err != nil {
			return err
		}
		if transition.From == transition.To {
			return invalidf("transition %q from %q cannot target the same state", transition.Event, transition.From)
		}
		if len(states) > 0 {
			if _, ok := states[transition.From]; !ok {
				return invalidf("transition %q starts at unknown state %q", transition.Event, transition.From)
			}
			if _, ok := states[transition.To]; !ok {
				return invalidf("transition %q ends at unknown state %q", transition.Event, transition.To)
			}
		}
		key := edgeKey{from: transition.From, event: transition.Event}
		if _, ok := edges[key]; ok {
			return invalidf("event %q is defined more than once for state %q", transition.Event, transition.From)
		}
		edges[key] = struct{}{}
	}

	return nil
}

// states returns every state the definition can hold.
func (d Definition) states() map[State]struct{} {
	states := make(map[State]struct{}, len(d.States)+len(d.Transitions)+1)
	states[d.Initial] = struct{}{}
	for _, state := range d.States {
		states[state] = struct{}{}
	}
	for _, transition := range d.Transitions {
		states[transition.From] = struct{}{}
		states[transition.To] = struct{}{}
	}
	return states
}

// HasState reports whether state can be held by the definition.
func (d Definition) HasState(state State) bool {
	_, ok := d.states()[state]
	return ok
}

func (d Definition) clone() Definition {
	clone := d
	clone.States = append([]State(nil), d.States...)
	clone.Transitions = append([]Transition(nil), d.Transitions...)
	return clone
}

var identifierPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// edgeKey identifies a transition by its source state and event.
type edgeKey struct {
	from  State
	event Event
}

func validateIdentifier(field, value string) error {
	switch {
	case strings.TrimSpace(value) == "":
		return invalidf("%s is required", field)
	case len(value) > MaxIdentifierLength:
		return invalidf("%s %q is longer than %d bytes", field, value, MaxIdentifierLength)
	case !identifierPattern.MatchString(value):
		return invalidf("%s %q must match %s", field, value, identifierPattern)
	}
	return nil
}

func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidDefinition, fmt.Sprintf(format, args...))
}

// Machine is one isolated machine instance. It is safe for concurrent use:
// Fire calls on the same instance are serialized, and State and Can may be
// called while an event runs.
type Machine interface {
	// Definition returns the registered name of the definition behind the
	// instance.
	Definition() string
	// State returns the current state.
	State() State
	// Can reports whether event can run from the current state.
	Can(event Event) bool
	// Fire runs event and updates the current state. It returns a contract
	// error when the event is unknown, is not allowed from the current state,
	// or a callback vetoes the transition.
	Fire(ctx context.Context, event Event) error
}

// Service creates independent machine instances from registered definitions.
// Implementations must be safe for concurrent use.
type Service interface {
	// New creates an isolated machine for definition. An empty initial uses
	// the definition's default initial state.
	New(definition string, initial State) (Machine, error)
}

var (
	// ErrInvalidDefinition reports a definition that cannot be registered.
	ErrInvalidDefinition = errors.New("statemachine: invalid definition")
	// ErrDuplicateDefinition reports a machine name registered twice.
	ErrDuplicateDefinition = errors.New("statemachine: duplicate definition")
	// ErrRegistryFrozen reports a registration after bootstrap completed.
	ErrRegistryFrozen = errors.New("statemachine: registry is frozen")
	// ErrUnknownDefinition reports a name that is not registered.
	ErrUnknownDefinition = errors.New("statemachine: unknown definition")
	// ErrUnknownState reports an initial state that the definition cannot hold.
	ErrUnknownState = errors.New("statemachine: unknown state")
	// ErrUnknownEvent reports an event the definition does not define.
	ErrUnknownEvent = errors.New("statemachine: unknown event")
	// ErrTransitionNotAllowed reports an event that exists but cannot run from
	// the current state.
	ErrTransitionNotAllowed = errors.New("statemachine: transition not allowed")
	// ErrNoTransition reports a transition that completed without changing
	// state.
	ErrNoTransition = errors.New("statemachine: no transition")
	// ErrCallback reports a callback error. The callback's own error is wrapped
	// so callers can match it with errors.Is.
	ErrCallback = errors.New("statemachine: callback failed")
	// ErrTransitionInProgress reports overlapping Fire calls that the provider
	// refused instead of serializing.
	ErrTransitionInProgress = errors.New("statemachine: transition in progress")
	// ErrInternal reports a provider failure that the contract cannot classify.
	ErrInternal = errors.New("statemachine: internal error")
)
