package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/query"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

type fakeModalities struct {
	err error
}

func (f *fakeModalities) ActiveModality(_ context.Context, _ string) error {
	return f.err
}

type fakeRulesets struct {
	created   []domain.Ruleset
	createErr error

	byID    domain.Ruleset
	byIDErr error

	list       []domain.Ruleset
	listTotal  int
	listErr    error
	listedPage query.Page
}

func (f *fakeRulesets) Create(_ context.Context, ruleset domain.Ruleset) error {
	f.created = append(f.created, ruleset)
	return f.createErr
}

func (f *fakeRulesets) ByID(_ context.Context, _ string) (domain.Ruleset, error) {
	return f.byID, f.byIDErr
}

func (f *fakeRulesets) List(_ context.Context, page query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Ruleset, int, error) {
	f.listedPage = page
	return f.list, f.listTotal, f.listErr
}

type fakeVersions struct {
	created []domain.Version
	create  func(domain.Version) (domain.Version, error)

	byID    domain.Version
	byIDErr error

	byRevision domain.Version

	list   []domain.Version
	listed string

	updatedID      string
	updatedVersion int
	updatedCaps    []domain.CapabilityValue
	updatedAt      time.Time
	updatedResult  domain.Version
	updatedErr     error

	transitionCalls []transitionCall

	transitionResult domain.Version
	transitionErr    error
	audit            []domain.TransitionRecord
}

type transitionCall struct {
	id              string
	from            string
	to              string
	event           string
	actor           string
	expectedVersion int
	at              time.Time
}

func (f *fakeVersions) Create(_ context.Context, version domain.Version) (domain.Version, error) {
	f.created = append(f.created, version)
	if f.create != nil {
		return f.create(version)
	}
	return version, nil
}

func (f *fakeVersions) ByID(_ context.Context, _ string) (domain.Version, error) {
	return f.byID, f.byIDErr
}

func (f *fakeVersions) ByRevision(_ context.Context, _ string, _ int) (domain.Version, error) {
	return f.byRevision, nil
}

func (f *fakeVersions) List(_ context.Context, rulesetID string, _ query.Page, _ []query.Sort) ([]domain.Version, int, error) {
	f.listed = rulesetID
	return f.list, len(f.list), nil
}

func (f *fakeVersions) UpdateDraft(_ context.Context, id string, expectedVersion int, capabilities []domain.CapabilityValue, at time.Time) (domain.Version, error) {
	f.updatedID = id
	f.updatedVersion = expectedVersion
	f.updatedCaps = capabilities
	f.updatedAt = at
	return f.updatedResult, f.updatedErr
}

func (f *fakeVersions) Transitions(_ context.Context, _ string, _ query.Page, _ []query.Sort) ([]domain.TransitionRecord, int, error) {
	return f.audit, len(f.audit), nil
}

func (f *fakeVersions) Transition(_ context.Context, id, from, to, event, actor string, expectedVersion int, at time.Time) (domain.Version, error) {
	f.transitionCalls = append(f.transitionCalls, transitionCall{
		id: id, from: from, to: to, event: event, actor: actor,
		expectedVersion: expectedVersion, at: at,
	})
	if f.transitionErr != nil {
		return domain.Version{}, f.transitionErr
	}
	if f.transitionResult.ID != "" {
		return f.transitionResult, nil
	}
	return domain.Version{ID: id, State: to, Version: expectedVersion + 1}, nil
}

func fixedNow(now time.Time) func() time.Time {
	return func() time.Time { return now }
}

func testCatalog(t *testing.T) *capability.Registry {
	t.Helper()

	registry := capability.NewRegistry()
	err := registry.Register(
		capability.Definition{
			Code:       "participants.sides",
			Version:    1,
			Name:       "Participant sides",
			Parameters: []capability.Parameter{{Name: "per_side", Type: capability.ParameterTypeInteger, Required: true}},
		},
		capability.Definition{
			Code:       "scoring.points",
			Version:    1,
			Name:       "Point scoring",
			Parameters: []capability.Parameter{{Name: "points_per_set", Type: capability.ParameterTypeInteger}},
		},
	)
	if err != nil {
		t.Fatalf("register test capabilities: %v", err)
	}
	if err := registry.Freeze(); err != nil {
		t.Fatalf("freeze test capabilities: %v", err)
	}
	return registry
}

func TestCreateRulesetStoresIdentity(t *testing.T) {
	now := time.Date(2026, 11, 9, 18, 0, 0, 0, time.UTC)
	rulesets := &fakeRulesets{}
	create := NewCreateRuleset(&fakeModalities{}, rulesets)
	create.now = fixedNow(now)

	got, err := create.Execute(context.Background(), "", " modality-1 ", " Fifa-2026 ", " FIFA 2026 ", " Outdoor ")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := uuid.Parse(got.ID); err != nil {
		t.Errorf("ID = %q, want a UUID", got.ID)
	}
	if got.ModalityID != "modality-1" || got.Code != "fifa-2026" || got.Name != "FIFA 2026" {
		t.Errorf("Execute() = %+v, want normalized identity", got)
	}
	if !got.CreatedAt.Equal(now) || !got.UpdatedAt.Equal(now) {
		t.Errorf("timestamps = %v, %v; want %v", got.CreatedAt, got.UpdatedAt, now)
	}
	if len(rulesets.created) != 1 || rulesets.created[0].ID != got.ID {
		t.Fatalf("stored = %v, want the returned ruleset", rulesets.created)
	}
}

func TestCreateRulesetRejectsUnknownModality(t *testing.T) {
	rulesets := &fakeRulesets{}
	_, err := NewCreateRuleset(&fakeModalities{err: apperr.ErrNotFound}, rulesets).
		Execute(context.Background(), "", "missing", "fifa-2026", "FIFA 2026", "")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
	if len(rulesets.created) != 0 {
		t.Errorf("stored %d rulesets under a missing modality", len(rulesets.created))
	}
}

func TestCreateRulesetRejectsRetiredModality(t *testing.T) {
	_, err := NewCreateRuleset(&fakeModalities{err: apperr.ErrConflict}, &fakeRulesets{}).
		Execute(context.Background(), "", "retired", "fifa-2026", "FIFA 2026", "")
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Execute() error = %v, want apperr.ErrConflict", err)
	}
}

func TestListRulesetsReturnsPage(t *testing.T) {
	stored := []domain.Ruleset{
		{ID: "ruleset-1", Code: "fifa-2026"},
		{ID: "ruleset-2", Code: "default"},
	}
	rulesets := &fakeRulesets{list: stored, listTotal: 2}
	page := query.Page{Number: 2, Size: 10}

	got, total, err := NewListRulesets(rulesets).Execute(context.Background(), page, []query.Sort{{Field: "code"}}, nil)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if total != 2 || len(got) != 2 {
		t.Errorf("Execute() = %d rulesets of %d, want 2 of 2", len(got), total)
	}
	if rulesets.listedPage != page {
		t.Errorf("listed page = %+v, want %+v", rulesets.listedPage, page)
	}
}

func TestCreateDraftRevisionStoresTypedParameters(t *testing.T) {
	now := time.Date(2026, 11, 9, 18, 30, 0, 0, time.UTC)
	versions := &fakeVersions{}
	create := NewCreateDraftRevision(&fakeRulesets{byID: domain.Ruleset{ID: "ruleset-1"}}, versions, testCatalog(t))
	create.now = fixedNow(now)

	got, err := create.Execute(context.Background(), "", " ruleset-1 ", []domain.CapabilityValue{
		{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": float64(11)}},
		{Code: "scoring.points", Version: 1},
	}, " admin-1 ")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.State != domain.StateDraft || got.Version != 1 {
		t.Errorf("Execute() = state %q version %d, want draft 1", got.State, got.Version)
	}
	if got.CreatedBy != "admin-1" || !got.CreatedAt.Equal(now) {
		t.Errorf("Execute() = created_by %q at %v, want admin-1 at %v", got.CreatedBy, got.CreatedAt, now)
	}
	if len(versions.created) != 1 {
		t.Fatalf("stored %d versions, want 1", len(versions.created))
	}
	// A capability without parameters stores an empty map, not nil.
	stored := versions.created[0].Capabilities
	if len(stored) != 2 || stored[1].Parameters == nil {
		t.Errorf("capabilities = %+v, want scoring.points with an empty map", stored)
	}
}

func TestCreateDraftRevisionRejectsUnknownRuleset(t *testing.T) {
	versions := &fakeVersions{}
	_, err := NewCreateDraftRevision(&fakeRulesets{byIDErr: apperr.ErrNotFound}, versions, testCatalog(t)).
		Execute(context.Background(), "", "missing", nil, "")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
	if len(versions.created) != 0 {
		t.Errorf("stored %d versions under a missing ruleset", len(versions.created))
	}
}

func TestCreateDraftRevisionRejectsInvalidParameters(t *testing.T) {
	cases := []struct {
		name         string
		capabilities []domain.CapabilityValue
	}{
		{name: "unknown capability", capabilities: []domain.CapabilityValue{{Code: "match.whatever", Version: 1}}},
		{name: "wrong version", capabilities: []domain.CapabilityValue{{Code: "participants.sides", Version: 2, Parameters: map[string]any{"per_side": 11}}}},
		{name: "unknown parameter", capabilities: []domain.CapabilityValue{{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 11, "extra": 1}}}},
		{name: "wrong type", capabilities: []domain.CapabilityValue{{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": "eleven"}}}},
		{name: "missing required", capabilities: []domain.CapabilityValue{{Code: "participants.sides", Version: 1}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			versions := &fakeVersions{}
			_, err := NewCreateDraftRevision(&fakeRulesets{byID: domain.Ruleset{ID: "ruleset-1"}}, versions, testCatalog(t)).
				Execute(context.Background(), "", "ruleset-1", tc.capabilities, "")

			var invalid *apperr.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("Execute() error = %v, want *apperr.ValidationError", err)
			}
			if len(versions.created) != 0 {
				t.Errorf("stored %d versions with invalid parameters", len(versions.created))
			}
		})
	}
}

func TestUpdateDraftReplacesParametersAndKeepsCounterCheck(t *testing.T) {
	now := time.Date(2026, 11, 9, 19, 0, 0, 0, time.UTC)
	stored := domain.Version{ID: "version-1", RulesetID: "ruleset-1", Revision: 1, State: domain.StateDraft, Version: 3}
	versions := &fakeVersions{byID: stored, updatedResult: domain.Version{ID: "version-1", Version: 4}}
	update := NewUpdateDraft(versions, testCatalog(t))
	update.now = fixedNow(now)

	if _, err := update.Execute(context.Background(), "version-1", 3, []domain.CapabilityValue{
		{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 11}},
	}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if versions.updatedID != "version-1" || versions.updatedVersion != 3 {
		t.Errorf("UpdateDraft(%q, %d), want (version-1, 3)", versions.updatedID, versions.updatedVersion)
	}
	if !versions.updatedAt.Equal(now) {
		t.Errorf("UpdateDraft at = %v, want %v", versions.updatedAt, now)
	}
}

func TestUpdateDraftRejectsImmutableRevision(t *testing.T) {
	for _, state := range []string{domain.StateValidated, domain.StatePublished, domain.StateSuperseded} {
		versions := &fakeVersions{byID: domain.Version{ID: "version-1", State: state, Version: 1}}
		_, err := NewUpdateDraft(versions, testCatalog(t)).
			Execute(context.Background(), "version-1", 1, []domain.CapabilityValue{
				{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 11}},
			})
		if !errors.Is(err, apperr.ErrConflict) {
			t.Errorf("%s: Execute() error = %v, want apperr.ErrConflict", state, err)
		}
		if versions.updatedID != "" {
			t.Errorf("%s: UpdateDraft was called on an immutable revision", state)
		}
	}
}

func TestUpdateDraftPropagatesVersionConflict(t *testing.T) {
	versions := &fakeVersions{
		byID:       domain.Version{ID: "version-1", State: domain.StateDraft, Version: 3},
		updatedErr: apperr.ErrConflict,
	}
	_, err := NewUpdateDraft(versions, testCatalog(t)).Execute(context.Background(), "version-1", 2, []domain.CapabilityValue{
		{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 11}},
	})
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Execute() error = %v, want apperr.ErrConflict", err)
	}
}

func TestGetAndListVersions(t *testing.T) {
	want := domain.Version{ID: "version-1", RulesetID: "ruleset-1", Revision: 2}
	got, err := NewGetVersion(&fakeVersions{byID: want}).Execute(context.Background(), "version-1")
	if err != nil {
		t.Fatalf("GetVersion error = %v", err)
	}
	if got.ID != want.ID || got.Revision != want.Revision {
		t.Errorf("GetVersion = %+v, want %+v", got, want)
	}

	got, err = NewGetRevision(&fakeVersions{byRevision: want}).Execute(context.Background(), "ruleset-1", 2)
	if err != nil {
		t.Fatalf("GetRevision error = %v", err)
	}
	if got.ID != want.ID {
		t.Errorf("GetRevision = %+v, want %+v", got, want)
	}

	history := []domain.Version{{ID: "v1", Revision: 1}, {ID: "v2", Revision: 2}}
	versions := &fakeVersions{list: history}
	list, _, err := NewListVersions(&fakeRulesets{byID: domain.Ruleset{ID: "ruleset-1"}}, versions).Execute(context.Background(), "ruleset-1", query.Page{Number: 1, Size: 10}, nil)
	if err != nil {
		t.Fatalf("ListVersions error = %v", err)
	}
	if len(list) != len(history) || versions.listed != "ruleset-1" {
		t.Errorf("ListVersions = %+v, want history of ruleset-1", list)
	}

	if _, _, err := NewListVersions(&fakeRulesets{byIDErr: apperr.ErrNotFound}, &fakeVersions{}).
		Execute(context.Background(), "missing", query.Page{Number: 1, Size: 10}, nil); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("ListVersions(missing) error = %v, want apperr.ErrNotFound", err)
	}
}
