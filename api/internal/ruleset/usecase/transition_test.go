package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine/looplab"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// testMachines builds the real state machine service with the ruleset
// definition registered, so the tests observe the same verdicts the
// composition root would produce.
func testMachines(t *testing.T) statemachine.Service {
	t.Helper()

	registry := statemachine.NewRegistry()
	if err := registry.Register(domain.Definition()); err != nil {
		t.Fatalf("register definition: %v", err)
	}
	registry.Freeze()
	machines, err := looplab.NewService(registry)
	if err != nil {
		t.Fatalf("build machines: %v", err)
	}
	return machines
}

func mustValidate(t *testing.T, versions *fakeVersions, catalog capability.Catalog, machines statemachine.Service) *ValidateVersion {
	t.Helper()

	validate, err := NewValidateVersion(versions, catalog, machines)
	if err != nil {
		t.Fatalf("NewValidateVersion: %v", err)
	}
	return validate
}

func mustPublish(t *testing.T, versions *fakeVersions, catalog capability.Catalog, machines statemachine.Service) *PublishVersion {
	t.Helper()

	publish, err := NewPublishVersion(versions, catalog, machines)
	if err != nil {
		t.Fatalf("NewPublishVersion: %v", err)
	}
	return publish
}

func mustReturnToDraft(t *testing.T, versions *fakeVersions, machines statemachine.Service) *ReturnToDraft {
	t.Helper()

	back, err := NewReturnToDraft(versions, machines)
	if err != nil {
		t.Fatalf("NewReturnToDraft: %v", err)
	}
	return back
}

func mustSupersede(t *testing.T, versions *fakeVersions, machines statemachine.Service) *SupersedeVersion {
	t.Helper()

	supersede, err := NewSupersedeVersion(versions, machines)
	if err != nil {
		t.Fatalf("NewSupersedeVersion: %v", err)
	}
	return supersede
}

func validCaps() []domain.CapabilityValue {
	return []domain.CapabilityValue{
		{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 11}},
	}
}

// TestConstructorsFailFastOnMissingDependencies pins the nil guards and the
// registered-definition probe, so a mis-wire fails at bootstrap instead of
// as a panic on the first request.
func TestConstructorsFailFastOnMissingDependencies(t *testing.T) {
	catalog := testCatalog(t)
	machines := testMachines(t)
	versions := &fakeVersions{}

	if _, err := NewValidateVersion(nil, catalog, machines); err == nil {
		t.Error("NewValidateVersion(nil versions) = nil error, want an error")
	}
	if _, err := NewValidateVersion(versions, nil, machines); err == nil {
		t.Error("NewValidateVersion(nil catalog) = nil error, want an error")
	}
	if _, err := NewValidateVersion(versions, catalog, nil); err == nil {
		t.Error("NewValidateVersion(nil machines) = nil error, want an error")
	}
	if _, err := NewPublishVersion(nil, catalog, machines); err == nil {
		t.Error("NewPublishVersion(nil versions) = nil error, want an error")
	}
	if _, err := NewReturnToDraft(nil, machines); err == nil {
		t.Error("NewReturnToDraft(nil versions) = nil error, want an error")
	}
	if _, err := NewSupersedeVersion(versions, nil); err == nil {
		t.Error("NewSupersedeVersion(nil machines) = nil error, want an error")
	}

	// A service built without the ruleset definition must fail here, not on
	// the first Execute.
	registry := statemachine.NewRegistry()
	registry.Freeze()
	unregistered, err := looplab.NewService(registry)
	if err != nil {
		t.Fatalf("build machines without definitions: %v", err)
	}
	for _, ctor := range []struct {
		name string
		make func() error
	}{
		{"validate", func() error { _, err := NewValidateVersion(versions, catalog, unregistered); return err }},
		{"publish", func() error { _, err := NewPublishVersion(versions, catalog, unregistered); return err }},
		{"return_to_draft", func() error { _, err := NewReturnToDraft(versions, unregistered); return err }},
		{"supersede", func() error { _, err := NewSupersedeVersion(versions, unregistered); return err }},
	} {
		if err := ctor.make(); err == nil {
			t.Errorf("%s constructor with unregistered definition = nil error, want an error", ctor.name)
		}
	}
}

func TestValidateVersionMovesDraftToValidated(t *testing.T) {
	now := time.Date(2026, 11, 9, 20, 0, 0, 0, time.UTC)
	versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: domain.StateDraft, Version: 2, Capabilities: validCaps()}}
	validate := mustValidate(t, versions, testCatalog(t), testMachines(t))
	validate.now = fixedNow(now)

	got, err := validate.Execute(context.Background(), "version-1", " admin-1 ")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.State != domain.StateValidated || got.Version != 3 {
		t.Errorf("Execute() = state %q version %d, want validated 3", got.State, got.Version)
	}
	if len(versions.transitionCalls) != 1 {
		t.Fatalf("Transition calls = %d, want 1", len(versions.transitionCalls))
	}
	call := versions.transitionCalls[0]
	if call.id != "version-1" || call.from != domain.StateDraft || call.to != domain.StateValidated ||
		call.event != domain.EventValidate || call.actor != "admin-1" || call.expectedVersion != 2 || !call.at.Equal(now) {
		t.Errorf("Transition call = %+v, want draft→validated by admin-1 at %v", call, now)
	}
}

func TestValidateVersionRejectsInvalidCapabilities(t *testing.T) {
	versions := &fakeVersions{byID: domain.Version{
		ID: "version-1", State: domain.StateDraft,
		Capabilities: []domain.CapabilityValue{{Code: "match.whatever", Version: 1}},
	}}
	_, err := mustValidate(t, versions, testCatalog(t), testMachines(t)).
		Execute(context.Background(), "version-1", "admin-1")

	var invalid *apperr.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Execute() error = %v, want *apperr.ValidationError", err)
	}
	if len(versions.transitionCalls) != 0 {
		t.Errorf("Transition was called %d times on an invalid configuration", len(versions.transitionCalls))
	}
}

func TestTransitionsRejectForbiddenFromStates(t *testing.T) {
	ctx := context.Background()
	catalog := testCatalog(t)
	machines := testMachines(t)

	for _, state := range []string{domain.StateValidated, domain.StatePublished, domain.StateSuperseded} {
		versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: state, Version: 1, Capabilities: validCaps()}}
		if _, err := mustValidate(t, versions, catalog, machines).Execute(ctx, "version-1", "admin-1"); !errors.Is(err, apperr.ErrConflict) {
			t.Errorf("validate from %s: error = %v, want apperr.ErrConflict", state, err)
		}
		if len(versions.transitionCalls) != 0 {
			t.Errorf("validate from %s: Transition was called", state)
		}
	}

	for _, state := range []string{domain.StateDraft, domain.StatePublished, domain.StateSuperseded} {
		versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: state, Version: 1, Capabilities: validCaps()}}
		if _, err := mustPublish(t, versions, catalog, machines).Execute(ctx, "version-1", "admin-1"); !errors.Is(err, apperr.ErrConflict) {
			t.Errorf("publish from %s: error = %v, want apperr.ErrConflict", state, err)
		}
		if len(versions.transitionCalls) != 0 {
			t.Errorf("publish from %s: Transition was called", state)
		}
	}

	for _, state := range []string{domain.StateDraft, domain.StatePublished, domain.StateSuperseded} {
		versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: state, Version: 1, Capabilities: validCaps()}}
		if _, err := mustReturnToDraft(t, versions, machines).Execute(ctx, "version-1", "admin-1"); !errors.Is(err, apperr.ErrConflict) {
			t.Errorf("return_to_draft from %s: error = %v, want apperr.ErrConflict", state, err)
		}
		if len(versions.transitionCalls) != 0 {
			t.Errorf("return_to_draft from %s: Transition was called", state)
		}
	}

	for _, state := range []string{domain.StateDraft, domain.StateValidated, domain.StateSuperseded} {
		versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: state, Version: 1, Capabilities: validCaps()}}
		if _, err := mustSupersede(t, versions, machines).Execute(ctx, "version-1", "admin-1"); !errors.Is(err, apperr.ErrConflict) {
			t.Errorf("supersede from %s: error = %v, want apperr.ErrConflict", state, err)
		}
		if len(versions.transitionCalls) != 0 {
			t.Errorf("supersede from %s: Transition was called", state)
		}
	}
}

func TestReturnToDraftMovesValidatedBackToDraft(t *testing.T) {
	now := time.Date(2026, 11, 9, 20, 15, 0, 0, time.UTC)
	versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: domain.StateValidated, Version: 2, Capabilities: validCaps()}}
	back := mustReturnToDraft(t, versions, testMachines(t))
	back.now = fixedNow(now)

	got, err := back.Execute(context.Background(), "version-1", "editor-1")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.State != domain.StateDraft || got.Version != 3 {
		t.Errorf("Execute() = state %q version %d, want draft 3", got.State, got.Version)
	}
	if len(versions.transitionCalls) != 1 {
		t.Fatalf("Transition calls = %d, want 1", len(versions.transitionCalls))
	}
	call := versions.transitionCalls[0]
	if call.from != domain.StateValidated || call.to != domain.StateDraft ||
		call.event != domain.EventReturnToDraft || call.actor != "editor-1" || call.expectedVersion != 2 || !call.at.Equal(now) {
		t.Errorf("Transition call = %+v, want validated→draft by editor-1 at %v", call, now)
	}
}

func TestPublishVersionMovesValidatedToPublished(t *testing.T) {
	now := time.Date(2026, 11, 9, 20, 30, 0, 0, time.UTC)
	versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: domain.StateValidated, Version: 2, Capabilities: validCaps()}}
	publish := mustPublish(t, versions, testCatalog(t), testMachines(t))
	publish.now = fixedNow(now)

	got, err := publish.Execute(context.Background(), "version-1", "admin-1")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.State != domain.StatePublished || got.Version != 3 {
		t.Errorf("Execute() = state %q version %d, want published 3", got.State, got.Version)
	}
	if len(versions.transitionCalls) != 1 {
		t.Fatalf("Transition calls = %d, want 1", len(versions.transitionCalls))
	}
	call := versions.transitionCalls[0]
	if call.from != domain.StateValidated || call.to != domain.StatePublished ||
		call.event != domain.EventPublish || call.actor != "admin-1" || !call.at.Equal(now) {
		t.Errorf("Transition call = %+v, want validated→published by admin-1 at %v", call, now)
	}
}

func TestPublishVersionRejectsInvalidCapabilities(t *testing.T) {
	versions := &fakeVersions{byID: domain.Version{
		ID: "version-1", State: domain.StateValidated,
		Capabilities: []domain.CapabilityValue{{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": "eleven"}}},
	}}
	_, err := mustPublish(t, versions, testCatalog(t), testMachines(t)).
		Execute(context.Background(), "version-1", "admin-1")

	var invalid *apperr.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Execute() error = %v, want *apperr.ValidationError", err)
	}
	if len(versions.transitionCalls) != 0 {
		t.Errorf("Transition was called %d times on an invalid configuration", len(versions.transitionCalls))
	}
}

func TestSupersedeVersionMovesPublishedToSuperseded(t *testing.T) {
	now := time.Date(2026, 11, 9, 21, 0, 0, 0, time.UTC)
	publishedAt := now.Add(-time.Hour)
	versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: domain.StatePublished, Version: 4, PublishedAt: &publishedAt, Capabilities: validCaps()}}
	supersede := mustSupersede(t, versions, testMachines(t))
	supersede.now = fixedNow(now)

	got, err := supersede.Execute(context.Background(), "version-1", "admin-2")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.State != domain.StateSuperseded || got.Version != 5 {
		t.Errorf("Execute() = state %q version %d, want superseded 5", got.State, got.Version)
	}
	if len(versions.transitionCalls) != 1 {
		t.Fatalf("Transition calls = %d, want 1", len(versions.transitionCalls))
	}
	call := versions.transitionCalls[0]
	if call.event != domain.EventSupersede || call.actor != "admin-2" || !call.at.Equal(now) {
		t.Errorf("Transition call = %+v, want supersede by admin-2 at %v", call, now)
	}
}

func TestTransitionsPropagateStoreErrors(t *testing.T) {
	ctx := context.Background()
	valid := domain.Version{ID: "version-1", State: domain.StateValidated, Version: 2, Capabilities: validCaps()}

	versions := &fakeVersions{byID: valid, transitionErr: apperr.ErrConflict}
	if _, err := mustPublish(t, versions, testCatalog(t), testMachines(t)).Execute(ctx, "version-1", "admin-1"); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("stale counter: error = %v, want apperr.ErrConflict", err)
	}

	versions = &fakeVersions{byIDErr: apperr.ErrNotFound}
	if _, err := mustPublish(t, versions, testCatalog(t), testMachines(t)).Execute(ctx, "missing", "admin-1"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("missing version: error = %v, want apperr.ErrNotFound", err)
	}
	if len(versions.transitionCalls) != 0 {
		t.Errorf("Transition was called on a missing version")
	}
}
