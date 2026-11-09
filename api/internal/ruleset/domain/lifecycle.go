package domain

import (
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
)

// MachineName is the state machine definition carrying ruleset revisions
// between their lifecycle states. The composition root registers it with
// the shared registry; revisions never own a machine instance.
const MachineName = "ruleset"

// Lifecycle events that move a revision between states.
const (
	EventValidate      = "validate"
	EventPublish       = "publish"
	EventSupersede     = "supersede"
	EventReturnToDraft = "return_to_draft"
)

// Definition describes the allowed lifecycle transitions of a ruleset
// revision. Publication is the only path out of validated, and superseded
// is terminal history. There is no draft → published edge: an unvalidated
// revision must pass through validate first.
func Definition() statemachine.Definition {
	return statemachine.Definition{
		Name:    MachineName,
		Initial: StateDraft,
		States: []statemachine.State{
			StateDraft, StateValidated, StatePublished, StateSuperseded,
		},
		Transitions: []statemachine.Transition{
			{From: StateDraft, Event: EventValidate, To: StateValidated},
			{From: StateValidated, Event: EventReturnToDraft, To: StateDraft},
			{From: StateValidated, Event: EventPublish, To: StatePublished},
			{From: StatePublished, Event: EventSupersede, To: StateSuperseded},
		},
	}
}

// TransitionRecord is one audit entry: who moved a revision, which event
// they fired, and when. Records are append-only, so the full history of a
// revision survives every rewrite of its current state.
type TransitionRecord struct {
	// ID is the audit row identity; it is unique per transition and is the
	// JSON:API id of the record.
	ID        int64
	VersionID string
	From      string
	To        string
	Event     string
	Actor     string
	At        time.Time
}
