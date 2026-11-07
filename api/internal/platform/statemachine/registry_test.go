package statemachine

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func validDefinition(name string) Definition {
	return Definition{
		Name:    name,
		Initial: State("pending"),
		States:  []State{"pending", "confirmed", "cancelled"},
		Transitions: []Transition{
			{From: "pending", Event: "confirm", To: "confirmed"},
			{From: "pending", Event: "cancel", To: "cancelled"},
		},
	}
}

func TestRegistryRegisterAndSnapshot(t *testing.T) {
	registry := NewRegistry()
	orders := validDefinition("orders")
	requests := validDefinition("requests")

	if err := registry.Register(orders, requests); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if got, want := fmt.Sprint(registry.Names()), "[orders requests]"; got != want {
		t.Fatalf("Names() = %s, want %s", got, want)
	}

	got, ok := registry.Definition("orders")
	if !ok {
		t.Fatal("Definition(orders) not found")
	}
	if got.Name != "orders" || got.Initial != "pending" || len(got.Transitions) != 2 {
		t.Fatalf("Definition(orders) = %+v", got)
	}

	// The registry owns its copies: mutating a returned definition must not
	// change what later callers see.
	got.States[0] = "tampered"
	got.Transitions[0].To = "tampered"
	again, ok := registry.Definition("orders")
	if !ok {
		t.Fatal("Definition(orders) not found after mutation")
	}
	if again.States[0] != "pending" || again.Transitions[0].To != "confirmed" {
		t.Fatalf("registry state mutated through a returned copy: %+v", again)
	}

	definitions := registry.Definitions()
	if len(definitions) != 2 || definitions[0].Name != "orders" || definitions[1].Name != "requests" {
		t.Fatalf("Definitions() = %+v, want orders then requests", definitions)
	}
	definitions[0].States[0] = "tampered"
	again, _ = registry.Definition("orders")
	if again.States[0] != "pending" {
		t.Fatal("Definitions() exposed the registry's internal slice")
	}
}

func TestRegistryRejectsInvalidDefinitions(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Definition)
	}{
		{name: "empty name", change: func(d *Definition) { d.Name = "" }},
		{name: "uppercase name", change: func(d *Definition) { d.Name = "Orders" }},
		{name: "empty initial", change: func(d *Definition) { d.Initial = "" }},
		{name: "initial not listed", change: func(d *Definition) {
			d.States = []State{"confirmed", "cancelled"}
			d.Transitions = []Transition{{From: "confirmed", Event: "cancel", To: "cancelled"}}
		}},
		{name: "duplicate state", change: func(d *Definition) {
			d.States = []State{"pending", "pending"}
		}},
		{name: "unknown transition source", change: func(d *Definition) {
			d.Transitions = append(d.Transitions, Transition{From: "missing", Event: "go", To: "cancelled"})
		}},
		{name: "unknown transition target", change: func(d *Definition) {
			d.Transitions = append(d.Transitions, Transition{From: "pending", Event: "go", To: "missing"})
		}},
		{name: "duplicate edge", change: func(d *Definition) {
			d.Transitions = append(d.Transitions, Transition{From: "pending", Event: "confirm", To: "cancelled"})
		}},
		{name: "self transition", change: func(d *Definition) {
			d.Transitions = append(d.Transitions, Transition{From: "confirmed", Event: "again", To: "confirmed"})
		}},
		{name: "empty event", change: func(d *Definition) {
			d.Transitions = append(d.Transitions, Transition{From: "confirmed", Event: "", To: "cancelled"})
		}},
		{name: "spaces in state", change: func(d *Definition) {
			d.Transitions = append(d.Transitions, Transition{From: "confirmed", Event: "go", To: "in progress"})
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			definition := validDefinition("orders")
			tt.change(&definition)

			err := NewRegistry().Register(definition)
			if !errors.Is(err, ErrInvalidDefinition) {
				t.Fatalf("Register() error = %v, want ErrInvalidDefinition", err)
			}
		})
	}
}

func TestRegistryRejectsDuplicatesAtomically(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(validDefinition("orders")); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	// The batch contains a valid new definition and a duplicate: neither may
	// be added.
	err := registry.Register(validDefinition("requests"), validDefinition("orders"))
	if !errors.Is(err, ErrDuplicateDefinition) {
		t.Fatalf("Register() error = %v, want ErrDuplicateDefinition", err)
	}
	if got, want := fmt.Sprint(registry.Names()), "[orders]"; got != want {
		t.Fatalf("Names() after failed batch = %s, want %s", got, want)
	}

	if err := registry.Register(validDefinition("requests"), validDefinition("requests")); !errors.Is(err, ErrDuplicateDefinition) {
		t.Fatalf("Register() duplicate batch error = %v, want ErrDuplicateDefinition", err)
	}
}

func TestRegistryFreeze(t *testing.T) {
	registry := NewRegistry()
	if registry.Frozen() {
		t.Fatal("Frozen() = true before Freeze")
	}
	if err := registry.Register(validDefinition("orders")); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	registry.Freeze()
	registry.Freeze()
	if !registry.Frozen() {
		t.Fatal("Frozen() = false after Freeze")
	}
	if err := registry.Register(validDefinition("requests")); !errors.Is(err, ErrRegistryFrozen) {
		t.Fatalf("Register() after Freeze error = %v, want ErrRegistryFrozen", err)
	}
	if got, want := fmt.Sprint(registry.Names()), "[orders]"; got != want {
		t.Fatalf("Names() after rejected registration = %s, want %s", got, want)
	}
}

func TestRegistryConcurrentRegistration(t *testing.T) {
	registry := NewRegistry()
	const workers = 32

	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = registry.Register(validDefinition(fmt.Sprintf("machine-%02d", i)))
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("Register(worker %d) error = %v", i, err)
		}
	}
	if got, want := len(registry.Names()), workers; got != want {
		t.Fatalf("Names() count = %d, want %d", got, want)
	}
}

func TestRegistryConcurrentDuplicateRegistration(t *testing.T) {
	registry := NewRegistry()
	const workers = 32

	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = registry.Register(validDefinition("orders"))
		}(i)
	}
	wg.Wait()

	successes, duplicates := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrDuplicateDefinition):
			duplicates++
		default:
			t.Fatalf("Register() error = %v, want nil or ErrDuplicateDefinition", err)
		}
	}
	if successes != 1 || duplicates != workers-1 {
		t.Fatalf("successes = %d, duplicates = %d, want 1 and %d", successes, duplicates, workers-1)
	}
}
