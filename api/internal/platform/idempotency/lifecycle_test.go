package idempotency

import (
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine/looplab"
)

func TestLifecycle(t *testing.T) {
	registry := statemachine.NewRegistry()
	if err := registry.Register(Definition()); err != nil {
		t.Fatal(err)
	}
	registry.Freeze()
	machines, err := looplab.NewService(registry)
	if err != nil {
		t.Fatal(err)
	}
	lifecycle, err := NewLifecycle(machines)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		state   cache.IdempotencyState
		allowed bool
	}{
		{cache.IdempotencyProcessing, true},
		{cache.IdempotencyCompleted, false},
	} {
		allowed, err := lifecycle.CanComplete(tc.state)
		if err != nil {
			t.Fatal(err)
		}
		if allowed != tc.allowed {
			t.Fatalf("state %q: allowed=%v, want %v", tc.state, allowed, tc.allowed)
		}
	}
	if _, err := lifecycle.CanComplete("invalid"); err == nil {
		t.Fatal("expected invalid state error")
	}
}

func TestNewLifecycleRejectsNil(t *testing.T) {
	if _, err := NewLifecycle(nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestNewLifecycleRequiresRegisteredDefinition(t *testing.T) {
	registry := statemachine.NewRegistry()
	registry.Freeze()
	machines, err := looplab.NewService(registry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewLifecycle(machines); err == nil {
		t.Fatal("expected error when Definition() is not registered")
	}
}
