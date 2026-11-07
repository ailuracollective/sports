package looplab

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/looplab/fsm"

	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
)

func orderDefinition() statemachine.Definition {
	return statemachine.Definition{
		Name:    "orders",
		Initial: statemachine.State("pending"),
		States: []statemachine.State{
			"pending", "confirmed", "processing", "completed", "cancelled",
		},
		Transitions: []statemachine.Transition{
			{From: "pending", Event: "confirm", To: "confirmed"},
			{From: "pending", Event: "cancel", To: "cancelled"},
			{From: "confirmed", Event: "process", To: "processing"},
			{From: "processing", Event: "complete", To: "completed"},
		},
	}
}

func requestDefinition() statemachine.Definition {
	return statemachine.Definition{
		Name:    "requests",
		Initial: statemachine.State("draft"),
		States:  []statemachine.State{"draft", "submitted", "approved", "rejected"},
		Transitions: []statemachine.Transition{
			{From: "draft", Event: "submit", To: "submitted"},
			{From: "submitted", Event: "approve", To: "approved"},
			{From: "submitted", Event: "reject", To: "rejected"},
		},
	}
}

func newService(t *testing.T, definitions ...statemachine.Definition) *Service {
	t.Helper()

	registry := statemachine.NewRegistry()
	if err := registry.Register(definitions...); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	registry.Freeze()

	service, err := NewService(registry)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	return service
}

func TestNewServiceRequiresFrozenRegistry(t *testing.T) {
	registry := statemachine.NewRegistry()
	if err := registry.Register(orderDefinition()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if _, err := NewService(registry); !errors.Is(err, statemachine.ErrRegistryFrozen) {
		t.Fatalf("NewService() error = %v, want ErrRegistryFrozen", err)
	}
	registry.Freeze()
	if _, err := NewService(registry); err != nil {
		t.Fatalf("NewService() after Freeze error = %v", err)
	}
	if _, err := NewService(nil); err == nil {
		t.Fatal("NewService(nil) error = nil, want failure")
	}
}

func TestServiceBuildsIndependentDefinitions(t *testing.T) {
	service := newService(t, orderDefinition(), requestDefinition())

	orders, err := service.New("orders", "")
	if err != nil {
		t.Fatalf("New(orders) error = %v", err)
	}
	requests, err := service.New("requests", "")
	if err != nil {
		t.Fatalf("New(requests) error = %v", err)
	}
	if got, want := orders.Definition(), "orders"; got != want {
		t.Fatalf("orders.Definition() = %q, want %q", got, want)
	}
	if got, want := requests.Definition(), "requests"; got != want {
		t.Fatalf("requests.Definition() = %q, want %q", got, want)
	}
	if got, want := orders.State(), statemachine.State("pending"); got != want {
		t.Fatalf("orders.State() = %q, want %q", got, want)
	}
	if got, want := requests.State(), statemachine.State("draft"); got != want {
		t.Fatalf("requests.State() = %q, want %q", got, want)
	}
}

func TestFireValidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		initial statemachine.State
		event   statemachine.Event
		want    statemachine.State
	}{
		{name: "confirm order", initial: "pending", event: "confirm", want: "confirmed"},
		{name: "cancel order", initial: "pending", event: "cancel", want: "cancelled"},
		{name: "process order", initial: "confirmed", event: "process", want: "processing"},
		{name: "complete order", initial: "processing", event: "complete", want: "completed"},
	}

	service := newService(t, orderDefinition())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			machine, err := service.New("orders", tt.initial)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			if !machine.Can(tt.event) {
				t.Fatalf("Can(%q) = false, want true", tt.event)
			}
			if err := machine.Fire(context.Background(), tt.event); err != nil {
				t.Fatalf("Fire(%q) error = %v", tt.event, err)
			}
			if got := machine.State(); got != tt.want {
				t.Fatalf("State() = %q, want %q", got, tt.want)
			}
			if machine.Can(tt.event) {
				t.Fatalf("Can(%q) = true after transition, want false", tt.event)
			}
		})
	}
}

func TestCustomInitialState(t *testing.T) {
	service := newService(t, orderDefinition())

	machine, err := service.New("orders", "processing")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if got, want := machine.State(), statemachine.State("processing"); got != want {
		t.Fatalf("State() = %q, want %q", got, want)
	}
	if err := machine.Fire(context.Background(), "complete"); err != nil {
		t.Fatalf("Fire() error = %v", err)
	}
	if got, want := machine.State(), statemachine.State("completed"); got != want {
		t.Fatalf("State() = %q, want %q", got, want)
	}
}

func TestFireErrors(t *testing.T) {
	service := newService(t, orderDefinition())

	t.Run("transition not allowed", func(t *testing.T) {
		machine, err := service.New("orders", "pending")
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		err = machine.Fire(context.Background(), "complete")
		if !errors.Is(err, statemachine.ErrTransitionNotAllowed) {
			t.Fatalf("Fire() error = %v, want ErrTransitionNotAllowed", err)
		}
		if errors.Is(err, statemachine.ErrUnknownEvent) {
			t.Fatalf("Fire() error = %v, want only ErrTransitionNotAllowed", err)
		}
		if got, want := machine.State(), statemachine.State("pending"); got != want {
			t.Fatalf("State() = %q, want %q", got, want)
		}
	})

	t.Run("unknown event", func(t *testing.T) {
		machine, err := service.New("orders", "pending")
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		err = machine.Fire(context.Background(), "explode")
		if !errors.Is(err, statemachine.ErrUnknownEvent) {
			t.Fatalf("Fire() error = %v, want ErrUnknownEvent", err)
		}
		if errors.Is(err, statemachine.ErrTransitionNotAllowed) {
			t.Fatalf("Fire() error = %v, want only ErrUnknownEvent", err)
		}
		if got, want := machine.State(), statemachine.State("pending"); got != want {
			t.Fatalf("State() = %q, want %q", got, want)
		}
	})

	t.Run("unknown definition", func(t *testing.T) {
		if _, err := service.New("missing", ""); !errors.Is(err, statemachine.ErrUnknownDefinition) {
			t.Fatalf("New() error = %v, want ErrUnknownDefinition", err)
		}
	})

	t.Run("unknown initial state", func(t *testing.T) {
		if _, err := service.New("orders", "missing"); !errors.Is(err, statemachine.ErrUnknownState) {
			t.Fatalf("New() error = %v, want ErrUnknownState", err)
		}
	})
}

func TestErrorsDoNotLeakLibraryTypes(t *testing.T) {
	service := newService(t, orderDefinition())
	machine, err := service.New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	invalid := machine.Fire(context.Background(), "complete")
	var invalidEvent fsm.InvalidEventError
	if errors.As(invalid, &invalidEvent) {
		t.Fatalf("Fire() error = %v exposes fsm.InvalidEventError", invalid)
	}

	unknown := machine.Fire(context.Background(), "explode")
	var unknownEvent fsm.UnknownEventError
	if errors.As(unknown, &unknownEvent) {
		t.Fatalf("Fire() error = %v exposes fsm.UnknownEventError", unknown)
	}

	vetoedDefinition := orderDefinition()
	vetoedDefinition.Callbacks.BeforeEvent = func(context.Context, statemachine.State, statemachine.Event) error {
		return errors.New("vetoed")
	}
	vetoed, err := newService(t, vetoedDefinition).New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	vetoErr := vetoed.Fire(context.Background(), "confirm")
	var canceled fsm.CanceledError
	if errors.As(vetoErr, &canceled) {
		t.Fatalf("Fire() error = %v exposes fsm.CanceledError", vetoErr)
	}

	afterDefinition := orderDefinition()
	afterDefinition.Callbacks.AfterEvent = func(context.Context, statemachine.State, statemachine.State, statemachine.Event) error {
		return errors.New("after failed")
	}
	after, err := newService(t, afterDefinition).New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	afterErr := after.Fire(context.Background(), "confirm")
	var noTransition fsm.NoTransitionError
	if errors.As(afterErr, &noTransition) {
		t.Fatalf("Fire() error = %v exposes fsm.NoTransitionError", afterErr)
	}

	// A callback that itself returns a library error must still be reported as
	// an application callback failure, not as a provider failure.
	callbackLibraryDefinition := orderDefinition()
	callbackLibraryDefinition.Callbacks.BeforeEvent = func(context.Context, statemachine.State, statemachine.Event) error {
		return fsm.InvalidEventError{Event: "confirm", State: "pending"}
	}
	callbackLibrary, err := newService(t, callbackLibraryDefinition).New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	callbackLibraryErr := callbackLibrary.Fire(context.Background(), "confirm")
	if !errors.Is(callbackLibraryErr, statemachine.ErrCallback) {
		t.Fatalf("Fire() error = %v, want ErrCallback", callbackLibraryErr)
	}
	var callbackInvalid fsm.InvalidEventError
	if errors.As(callbackLibraryErr, &callbackInvalid) {
		t.Fatalf("Fire() error = %v exposes a library type returned by a callback", callbackLibraryErr)
	}
}

func TestCallbacks(t *testing.T) {
	var calls []string
	definition := orderDefinition()
	definition.Callbacks = statemachine.Callbacks{
		BeforeEvent: func(_ context.Context, from statemachine.State, event statemachine.Event) error {
			calls = append(calls, fmt.Sprintf("before:%s:%s", from, event))
			return nil
		},
		LeaveState: func(_ context.Context, from, to statemachine.State, event statemachine.Event) error {
			calls = append(calls, fmt.Sprintf("leave:%s:%s:%s", from, to, event))
			return nil
		},
		EnterState: func(_ context.Context, from, to statemachine.State, event statemachine.Event) error {
			calls = append(calls, fmt.Sprintf("enter:%s:%s:%s", from, to, event))
			return nil
		},
		AfterEvent: func(_ context.Context, from, to statemachine.State, event statemachine.Event) error {
			calls = append(calls, fmt.Sprintf("after:%s:%s:%s", from, to, event))
			return nil
		},
	}

	service := newService(t, definition)
	machine, err := service.New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if err := machine.Fire(context.Background(), "confirm"); err != nil {
		t.Fatalf("Fire() error = %v", err)
	}

	want := []string{
		"before:pending:confirm",
		"leave:pending:confirmed:confirm",
		"enter:pending:confirmed:confirm",
		"after:pending:confirmed:confirm",
	}
	if fmt.Sprint(calls) != fmt.Sprint(want) {
		t.Fatalf("callback calls = %v, want %v", calls, want)
	}
}

func TestBeforeEventCallbackVetoesTransition(t *testing.T) {
	sentinel := errors.New("not allowed")
	definition := orderDefinition()
	definition.Callbacks.BeforeEvent = func(context.Context, statemachine.State, statemachine.Event) error {
		return sentinel
	}

	service := newService(t, definition)
	machine, err := service.New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	err = machine.Fire(context.Background(), "confirm")
	if !errors.Is(err, statemachine.ErrCallback) {
		t.Fatalf("Fire() error = %v, want ErrCallback", err)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("Fire() error = %v, want the callback error", err)
	}
	if got, want := machine.State(), statemachine.State("pending"); got != want {
		t.Fatalf("State() = %q, want %q", got, want)
	}
}

func TestLeaveStateCallbackVetoesTransition(t *testing.T) {
	sentinel := errors.New("leave refused")
	definition := orderDefinition()
	definition.Callbacks.LeaveState = func(context.Context, statemachine.State, statemachine.State, statemachine.Event) error {
		return sentinel
	}

	service := newService(t, definition)
	machine, err := service.New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	err = machine.Fire(context.Background(), "confirm")
	if !errors.Is(err, statemachine.ErrCallback) || !errors.Is(err, sentinel) {
		t.Fatalf("Fire() error = %v, want ErrCallback wrapping the veto", err)
	}
	if got, want := machine.State(), statemachine.State("pending"); got != want {
		t.Fatalf("State() = %q, want %q", got, want)
	}
}

func TestPostTransitionCallbackErrorsAreReportedButDoNotRollBack(t *testing.T) {
	tests := []struct {
		name     string
		callback func(*statemachine.Callbacks, error)
	}{
		{
			name: "enter",
			callback: func(callbacks *statemachine.Callbacks, err error) {
				callbacks.EnterState = func(context.Context, statemachine.State, statemachine.State, statemachine.Event) error {
					return err
				}
			},
		},
		{
			name: "after",
			callback: func(callbacks *statemachine.Callbacks, err error) {
				callbacks.AfterEvent = func(context.Context, statemachine.State, statemachine.State, statemachine.Event) error {
					return err
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sentinel := errors.New("post-transition failure")
			definition := orderDefinition()
			tt.callback(&definition.Callbacks, sentinel)

			service := newService(t, definition)
			machine, err := service.New("orders", "pending")
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			err = machine.Fire(context.Background(), "confirm")
			if !errors.Is(err, statemachine.ErrCallback) || !errors.Is(err, sentinel) {
				t.Fatalf("Fire() error = %v, want ErrCallback wrapping the callback error", err)
			}
			if got, want := machine.State(), statemachine.State("confirmed"); got != want {
				t.Fatalf("State() = %q, want %q (post-transition errors cannot roll back)", got, want)
			}
		})
	}
}

func TestCallbacksReceiveContext(t *testing.T) {
	type key struct{}
	definition := orderDefinition()
	definition.Callbacks.BeforeEvent = func(ctx context.Context, _ statemachine.State, _ statemachine.Event) error {
		if got, want := ctx.Value(key{}), "value"; got != want {
			return fmt.Errorf("context value = %v, want %v", got, want)
		}
		return nil
	}

	service := newService(t, definition)
	machine, err := service.New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ctx := context.WithValue(context.Background(), key{}, "value")
	if err := machine.Fire(ctx, "confirm"); err != nil {
		t.Fatalf("Fire() error = %v", err)
	}
}

func TestInstancesAreIsolated(t *testing.T) {
	service := newService(t, orderDefinition())
	first, err := service.New("orders", "pending")
	if err != nil {
		t.Fatalf("New(first) error = %v", err)
	}
	second, err := service.New("orders", "pending")
	if err != nil {
		t.Fatalf("New(second) error = %v", err)
	}

	if err := first.Fire(context.Background(), "confirm"); err != nil {
		t.Fatalf("first.Fire() error = %v", err)
	}
	if got, want := first.State(), statemachine.State("confirmed"); got != want {
		t.Fatalf("first.State() = %q, want %q", got, want)
	}
	if got, want := second.State(), statemachine.State("pending"); got != want {
		t.Fatalf("second.State() = %q, want %q", got, want)
	}
}

func TestConcurrentFireSerializesOnOneInstance(t *testing.T) {
	service := newService(t, orderDefinition())
	machine, err := service.New("orders", "pending")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errs := make([]error, workers)
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs[i] = machine.Fire(context.Background(), "confirm")
		}(i)
	}
	close(start)
	wg.Wait()

	successes := 0
	for _, err := range errs {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, statemachine.ErrTransitionNotAllowed):
		default:
			t.Fatalf("Fire() error = %v, want nil or ErrTransitionNotAllowed", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successes = %d, want 1", successes)
	}
	if got, want := machine.State(), statemachine.State("confirmed"); got != want {
		t.Fatalf("State() = %q, want %q", got, want)
	}
}
