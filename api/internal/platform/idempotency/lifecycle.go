// Package idempotency implements the HTTP-neutral idempotency lifecycle on top
// of a provider-neutral reservation store: request scoping and fingerprinting,
// the executed/replayed/conflict/mismatch decisions, and bounded response
// replay. It imports no HTTP framework; the Gin middleware lives elsewhere.
package idempotency

import (
	"fmt"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
)

const definitionName = "idempotency"

// Definition describes the allowed persisted idempotency transitions.
// Claim creates the initial processing record; release and expiry remove it.
func Definition() statemachine.Definition {
	return statemachine.Definition{
		Name:    definitionName,
		Initial: statemachine.State(cache.IdempotencyProcessing),
		States: []statemachine.State{
			statemachine.State(cache.IdempotencyProcessing),
			statemachine.State(cache.IdempotencyCompleted),
		},
		Transitions: []statemachine.Transition{
			{From: statemachine.State(cache.IdempotencyProcessing), Event: "complete", To: statemachine.State(cache.IdempotencyCompleted)},
		},
	}
}

// Lifecycle validates transitions against the shared FSM contract.
// Persistence and ownership checks remain responsibilities of IdempotencyStore.
type Lifecycle struct {
	machines statemachine.Service
}

// NewLifecycle builds a Lifecycle over machines, failing if Definition() is not registered.
func NewLifecycle(machines statemachine.Service) (*Lifecycle, error) {
	if machines == nil {
		return nil, fmt.Errorf("idempotency: state machine service is required")
	}
	// Fail at construction when Definition() was never registered, instead of
	// on every CanComplete call.
	if _, err := machines.New(definitionName, ""); err != nil {
		return nil, fmt.Errorf("idempotency: register Definition() before NewLifecycle: %w", err)
	}
	return &Lifecycle{machines: machines}, nil
}

// CanComplete reports whether the current persisted state permits completion.
// This is a pre-check, not an atomic persistence guarantee.
func (l *Lifecycle) CanComplete(state cache.IdempotencyState) (bool, error) {
	machine, err := l.machines.New(definitionName, statemachine.State(state))
	if err != nil {
		return false, err
	}
	return machine.Can("complete"), nil
}
