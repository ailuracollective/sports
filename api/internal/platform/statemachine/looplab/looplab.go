// Package looplab adapts github.com/looplab/fsm to the provider-neutral
// statemachine contract.
//
// This is the only package that imports the FSM library. It translates
// definitions, builds one independent FSM per machine, adapts callbacks and
// maps library errors to contract sentinels. Nothing here leaks an fsm type,
// error or configuration value to its callers.
package looplab

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/looplab/fsm"

	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
)

// Service builds machines from an immutable registry snapshot.
type Service struct {
	templates map[string]template
}

// template is the provider-specific translation of one definition. It is
// immutable and shared by every machine instance of that definition.
type template struct {
	definition statemachine.Definition
	events     fsm.Events
	callbacks  fsm.Callbacks
}

// NewService snapshots the registry and translates every definition. The
// registry must be frozen: building the service is the last bootstrap step, so
// requests can never see a partially registered catalog.
func NewService(registry *statemachine.Registry) (*Service, error) {
	if registry == nil {
		return nil, errors.New("looplab: registry is required")
	}
	if !registry.Frozen() {
		return nil, fmt.Errorf("%w: freeze the registry before building the service", statemachine.ErrRegistryFrozen)
	}

	definitions := registry.Definitions()
	service := &Service{templates: make(map[string]template, len(definitions))}
	for _, definition := range definitions {
		service.templates[definition.Name] = template{
			definition: definition,
			events:     translateEvents(definition.Transitions),
			callbacks:  translateCallbacks(definition.Callbacks),
		}
	}
	return service, nil
}

// New creates an independent machine. An empty initial selects the
// definition's default. The returned machine owns its own current state; it
// never shares it with another instance.
func (s *Service) New(definition string, initial statemachine.State) (statemachine.Machine, error) {
	snapshot, ok := s.templates[definition]
	if !ok {
		return nil, fmt.Errorf("%w: %q", statemachine.ErrUnknownDefinition, definition)
	}
	if initial == "" {
		initial = snapshot.definition.Initial
	}
	if !snapshot.definition.HasState(initial) {
		return nil, fmt.Errorf("%w: %q in %q", statemachine.ErrUnknownState, initial, definition)
	}

	return &machine{
		definition: definition,
		fsm:        fsm.NewFSM(string(initial), snapshot.events, snapshot.callbacks),
	}, nil
}

// machine adapts one fsm.FSM to statemachine.Machine.
type machine struct {
	definition string
	fsm        *fsm.FSM
	// mu serializes Fire calls. The library already has an event mutex, but it
	// rejects overlapping calls with InTransitionError; waiting is friendlier
	// and lets one instance serve concurrent callers deterministically.
	mu sync.Mutex
}

// Definition returns the registered name of the definition behind the machine.
func (m *machine) Definition() string { return m.definition }

// State returns the current state.
func (m *machine) State() statemachine.State {
	return statemachine.State(m.fsm.Current())
}

// Can reports whether event can run from the current state.
func (m *machine) Can(event statemachine.Event) bool {
	return m.fsm.Can(string(event))
}

// Fire runs event and updates the current state.
func (m *machine) Fire(ctx context.Context, event statemachine.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	from := statemachine.State(m.fsm.Current())
	if err := m.fsm.Event(ctx, string(event)); err != nil {
		return translateError(err, m.definition, from, event)
	}
	return nil
}

// translateEvents renders one EventDesc per transition. The library maps one
// event source to one destination, so keeping the transitions separate also
// supports the same event name from different states.
func translateEvents(transitions []statemachine.Transition) fsm.Events {
	events := make(fsm.Events, 0, len(transitions))
	for _, transition := range transitions {
		events = append(events, fsm.EventDesc{
			Name: string(transition.Event),
			Src:  []string{string(transition.From)},
			Dst:  string(transition.To),
		})
	}
	return events
}

// translateCallbacks adapts contract callbacks to the library's callback
// shape. The library callback cannot return an error: before/leave callbacks
// veto through Event.Cancel, while enter/after callbacks can only record the
// error after the state changed.
func translateCallbacks(callbacks statemachine.Callbacks) fsm.Callbacks {
	translated := make(fsm.Callbacks)
	if callbacks.BeforeEvent != nil {
		translated["before_event"] = func(ctx context.Context, event *fsm.Event) {
			if err := callbacks.BeforeEvent(ctx, statemachine.State(event.Src), statemachine.Event(event.Event)); err != nil {
				event.Cancel(callbackError(err))
			}
		}
	}
	if callbacks.LeaveState != nil {
		translated["leave_state"] = func(ctx context.Context, event *fsm.Event) {
			if err := callbacks.LeaveState(ctx, statemachine.State(event.Src), statemachine.State(event.Dst), statemachine.Event(event.Event)); err != nil {
				event.Cancel(callbackError(err))
			}
		}
	}
	if callbacks.EnterState != nil {
		translated["enter_state"] = func(ctx context.Context, event *fsm.Event) {
			if err := callbacks.EnterState(ctx, statemachine.State(event.Src), statemachine.State(event.Dst), statemachine.Event(event.Event)); err != nil {
				setEventError(event, callbackError(err))
			}
		}
	}
	if callbacks.AfterEvent != nil {
		translated["after_event"] = func(ctx context.Context, event *fsm.Event) {
			if err := callbacks.AfterEvent(ctx, statemachine.State(event.Src), statemachine.State(event.Dst), statemachine.Event(event.Event)); err != nil {
				setEventError(event, callbackError(err))
			}
		}
	}
	return translated
}

func callbackError(err error) error {
	if errors.Is(err, statemachine.ErrCallback) {
		return err
	}
	// Callbacks are application code. If one returns a library error by
	// accident, keep the message but drop the type from the chain so no fsm
	// value escapes through errors.As.
	if isLibraryError(err) {
		return fmt.Errorf("%w: %s", statemachine.ErrCallback, err)
	}
	return fmt.Errorf("%w: %w", statemachine.ErrCallback, err)
}

func isLibraryError(err error) bool {
	var canceled fsm.CanceledError
	var invalid fsm.InvalidEventError
	var unknown fsm.UnknownEventError
	var noTransition fsm.NoTransitionError
	var inTransition fsm.InTransitionError
	var async fsm.AsyncError
	var internal fsm.InternalError
	return errors.As(err, &canceled) ||
		errors.As(err, &invalid) ||
		errors.As(err, &unknown) ||
		errors.As(err, &noTransition) ||
		errors.As(err, &inTransition) ||
		errors.As(err, &async) ||
		errors.As(err, &internal)
}

func setEventError(event *fsm.Event, err error) {
	if event.Err == nil {
		event.Err = err
	}
}

// translateError maps every library failure to a contract sentinel. Callback
// and context errors are preserved because they originate in application code;
// the library wrapper is always removed so no fsm type escapes.
func translateError(err error, definition string, from statemachine.State, event statemachine.Event) error {
	var canceled fsm.CanceledError
	if errors.As(err, &canceled) {
		if canceled.Err != nil {
			return canceled.Err
		}
		return fmt.Errorf("%w: %s", statemachine.ErrCallback, event)
	}

	var noTransition fsm.NoTransitionError
	if errors.As(err, &noTransition) {
		if noTransition.Err != nil {
			return noTransition.Err
		}
		return fmt.Errorf("%w: %s in %q", statemachine.ErrNoTransition, event, definition)
	}

	// Callback and context errors come from application code or the caller.
	// Return them before inspecting library types so a callback that happens to
	// return a library error cannot be misclassified as a provider failure.
	if errors.Is(err, statemachine.ErrCallback) {
		return err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	var invalid fsm.InvalidEventError
	if errors.As(err, &invalid) {
		return fmt.Errorf("%w: %s from %s in %q", statemachine.ErrTransitionNotAllowed, event, from, definition)
	}

	var unknown fsm.UnknownEventError
	if errors.As(err, &unknown) {
		return fmt.Errorf("%w: %s in %q", statemachine.ErrUnknownEvent, event, definition)
	}

	var inProgress fsm.InTransitionError
	if errors.As(err, &inProgress) {
		return fmt.Errorf("%w: %s in %q", statemachine.ErrTransitionInProgress, event, definition)
	}

	// Async transitions are not exposed by the contract, so reaching this
	// branch means a library or callback behavior the adapter does not support.
	var async fsm.AsyncError
	if errors.As(err, &async) {
		return fmt.Errorf("%w: asynchronous transition for %s", statemachine.ErrInternal, event)
	}

	return fmt.Errorf("%w: %s", statemachine.ErrInternal, err)
}
