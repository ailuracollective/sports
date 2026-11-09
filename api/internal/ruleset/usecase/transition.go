package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// ValidateVersion moves a draft revision to validated. The stored
// capabilities are re-checked against the current catalog, so a schema that
// changed after the draft was created cannot validate. An invalid
// configuration is a 422 validation error and leaves the state untouched.
type ValidateVersion struct {
	versions VersionRepository
	catalog  capability.Catalog
	machines statemachine.Service
	now      func() time.Time
}

// NewValidateVersion wires the validate-version use case.
func NewValidateVersion(versions VersionRepository, catalog capability.Catalog, machines statemachine.Service) (*ValidateVersion, error) {
	if versions == nil || catalog == nil || machines == nil {
		return nil, fmt.Errorf("ruleset: versions, catalog and state machine service are required")
	}
	if err := probe(machines); err != nil {
		return nil, err
	}
	return &ValidateVersion{versions: versions, catalog: catalog, machines: machines, now: time.Now}, nil
}

// Execute validates the revision's capabilities and moves draft to
// validated. A revision that is not draft is apperr.ErrConflict.
func (v *ValidateVersion) Execute(ctx context.Context, id, actor string) (domain.Version, error) {
	current, err := v.versions.ByID(ctx, id)
	if err != nil {
		return domain.Version{}, err
	}
	if err := validateAgainstCatalog(v.catalog, current.Capabilities); err != nil {
		return domain.Version{}, err
	}
	return fireTransition(ctx, v.versions, v.machines, current, domain.EventValidate, actor, v.now())
}

// PublishVersion moves a validated revision to published. Capabilities are
// re-checked one last time: a validated revision whose parameters no longer
// match the catalog must not reach published state.
type PublishVersion struct {
	versions VersionRepository
	catalog  capability.Catalog
	machines statemachine.Service
	now      func() time.Time
}

// NewPublishVersion wires the publish-version use case.
func NewPublishVersion(versions VersionRepository, catalog capability.Catalog, machines statemachine.Service) (*PublishVersion, error) {
	if versions == nil || catalog == nil || machines == nil {
		return nil, fmt.Errorf("ruleset: versions, catalog and state machine service are required")
	}
	if err := probe(machines); err != nil {
		return nil, err
	}
	return &PublishVersion{versions: versions, catalog: catalog, machines: machines, now: time.Now}, nil
}

// Execute publishes the revision, recording actor and time as the
// publication metadata. A revision that is not validated is
// apperr.ErrConflict.
func (p *PublishVersion) Execute(ctx context.Context, id, actor string) (domain.Version, error) {
	current, err := p.versions.ByID(ctx, id)
	if err != nil {
		return domain.Version{}, err
	}
	if err := validateAgainstCatalog(p.catalog, current.Capabilities); err != nil {
		return domain.Version{}, err
	}
	return fireTransition(ctx, p.versions, p.machines, current, domain.EventPublish, actor, p.now())
}

// ReturnToDraft moves a validated revision back to draft, so its parameters
// can be edited again. Only validated revisions go back; published and
// superseded history stays frozen.
type ReturnToDraft struct {
	versions VersionRepository
	machines statemachine.Service
	now      func() time.Time
}

// NewReturnToDraft wires the return-to-draft use case.
func NewReturnToDraft(versions VersionRepository, machines statemachine.Service) (*ReturnToDraft, error) {
	if versions == nil || machines == nil {
		return nil, fmt.Errorf("ruleset: versions and state machine service are required")
	}
	if err := probe(machines); err != nil {
		return nil, err
	}
	return &ReturnToDraft{versions: versions, machines: machines, now: time.Now}, nil
}

// Execute fires the return_to_draft event back to draft. A revision that is
// not validated is apperr.ErrConflict.
func (r *ReturnToDraft) Execute(ctx context.Context, id, actor string) (domain.Version, error) {
	current, err := r.versions.ByID(ctx, id)
	if err != nil {
		return domain.Version{}, err
	}
	return fireTransition(ctx, r.versions, r.machines, current, domain.EventReturnToDraft, actor, r.now())
}

// SupersedeVersion retires a published revision. It never edits its
// parameters: the published snapshot stays retrievable as history.
type SupersedeVersion struct {
	versions VersionRepository
	machines statemachine.Service
	now      func() time.Time
}

// NewSupersedeVersion wires the supersede-version use case.
func NewSupersedeVersion(versions VersionRepository, machines statemachine.Service) (*SupersedeVersion, error) {
	if versions == nil || machines == nil {
		return nil, fmt.Errorf("ruleset: versions and state machine service are required")
	}
	if err := probe(machines); err != nil {
		return nil, err
	}
	return &SupersedeVersion{versions: versions, machines: machines, now: time.Now}, nil
}

// Execute moves published to superseded. A revision that is not published
// is apperr.ErrConflict.
func (s *SupersedeVersion) Execute(ctx context.Context, id, actor string) (domain.Version, error) {
	current, err := s.versions.ByID(ctx, id)
	if err != nil {
		return domain.Version{}, err
	}
	return fireTransition(ctx, s.versions, s.machines, current, domain.EventSupersede, actor, s.now())
}

// probe fails at construction when the ruleset definition was never
// registered, instead of failing on every Execute.
func probe(machines statemachine.Service) error {
	if _, err := machines.New(domain.MachineName, ""); err != nil {
		return fmt.Errorf("ruleset: register Definition() before the transition use cases: %w", err)
	}
	return nil
}

// fireTransition runs event on a machine built from the stored state and
// persists the resulting state with optimistic concurrency. The machine
// verdict is authoritative: a forbidden transition is apperr.ErrConflict
// before anything is written.
func fireTransition(ctx context.Context, versions VersionRepository, machines statemachine.Service, current domain.Version, event, actor string, now time.Time) (domain.Version, error) {
	machine, err := machines.New(domain.MachineName, statemachine.State(current.State))
	if err != nil {
		return domain.Version{}, fmt.Errorf("%s version: %w", event, err)
	}
	if err := machine.Fire(ctx, statemachine.Event(event)); err != nil {
		return domain.Version{}, fmt.Errorf("%s version: %w", event, transitionError(event, current.State, err))
	}
	return versions.Transition(ctx, current.ID, current.State, string(machine.State()), event, domain.NormalizeText(actor), current.Version, now.UTC())
}

// transitionError maps the FSM verdict onto the shared error vocabulary.
// A transition the machine forbids is a conflict: the caller must reload
// the revision and fire a different event.
func transitionError(event, state string, err error) error {
	switch {
	case errors.Is(err, statemachine.ErrTransitionNotAllowed), errors.Is(err, statemachine.ErrUnknownEvent):
		return fmt.Errorf("%s from %s: %w", event, state, apperr.ErrConflict)
	default:
		return err
	}
}
