package domain

import (
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
)

func TestLifecycleDefinitionRegisters(t *testing.T) {
	registry := statemachine.NewRegistry()
	if err := registry.Register(Definition()); err != nil {
		t.Fatalf("Register() error = %v, want the definition to be valid", err)
	}
}

func TestLifecycleTransitions(t *testing.T) {
	definition := Definition()

	if definition.Name != MachineName {
		t.Errorf("Name = %q, want %q", definition.Name, MachineName)
	}
	if definition.Initial != StateDraft {
		t.Errorf("Initial = %q, want %q", definition.Initial, StateDraft)
	}
	if len(definition.States) != 4 {
		t.Fatalf("States = %v, want the 4 lifecycle states", definition.States)
	}
	for _, state := range []statemachine.State{StateDraft, StateValidated, StatePublished, StateSuperseded} {
		if !definition.HasState(state) {
			t.Errorf("definition has no state %q", state)
		}
	}

	want := []statemachine.Transition{
		{From: StateDraft, Event: EventValidate, To: StateValidated},
		{From: StateValidated, Event: EventReturnToDraft, To: StateDraft},
		{From: StateValidated, Event: EventPublish, To: StatePublished},
		{From: StatePublished, Event: EventSupersede, To: StateSuperseded},
	}
	if len(definition.Transitions) != len(want) {
		t.Fatalf("Transitions = %v, want %v", definition.Transitions, want)
	}
	for i, transition := range want {
		if definition.Transitions[i] != transition {
			t.Errorf("Transitions[%d] = %+v, want %+v", i, definition.Transitions[i], transition)
		}
	}
}
