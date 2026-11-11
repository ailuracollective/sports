package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

type fakeModalityRepository struct {
	created   []domain.Modality
	createErr error

	byID    domain.Modality
	byIDErr error

	list               []domain.Modality
	listErr            error
	listedDisciplineID string

	updatedID          string
	updatedName        string
	updatedDescription string
	updatedAt          time.Time
	updateResult       domain.Modality
	updateErr          error

	deactivatedID    string
	deactivatedAt    time.Time
	deactivateResult domain.Modality
	deactivateErr    error
}

func (f *fakeModalityRepository) Create(_ context.Context, modality domain.Modality) error {
	f.created = append(f.created, modality)
	return f.createErr
}

func (f *fakeModalityRepository) ByID(_ context.Context, _ string) (domain.Modality, error) {
	return f.byID, f.byIDErr
}

func (f *fakeModalityRepository) ListByDiscipline(_ context.Context, disciplineID string, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Modality, int, error) {
	f.listedDisciplineID = disciplineID
	return f.list, len(f.list), f.listErr
}

func (f *fakeModalityRepository) Update(_ context.Context, id, name, description string, at time.Time) (domain.Modality, error) {
	f.updatedID = id
	f.updatedName = name
	f.updatedDescription = description
	f.updatedAt = at
	return f.updateResult, f.updateErr
}

func (f *fakeModalityRepository) Deactivate(_ context.Context, id string, at time.Time) (domain.Modality, error) {
	f.deactivatedID = id
	f.deactivatedAt = at
	return f.deactivateResult, f.deactivateErr
}

func activeDiscipline() *fakeDisciplineRepository {
	return &fakeDisciplineRepository{byID: domain.Discipline{ID: "discipline-1", Code: "football", Active: true}}
}

func TestCreateModalityStoresCustomDefinition(t *testing.T) {
	now := time.Date(2026, 11, 9, 16, 30, 0, 0, time.UTC)
	modalities := &fakeModalityRepository{}
	create := NewCreateModality(activeDiscipline(), modalities)
	create.now = fixedNow(now)

	got, err := create.Execute(context.Background(), " discipline-1 ", "", " Football-7 ", " Football 7 ", " Seven a side ")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := uuid.Parse(got.ID); err != nil {
		t.Errorf("ID = %q, want a UUID", got.ID)
	}
	if got.DisciplineID != "discipline-1" {
		t.Errorf("DisciplineID = %q, want %q", got.DisciplineID, "discipline-1")
	}
	if got.Code != "football-7" {
		t.Errorf("Code = %q, want %q", got.Code, "football-7")
	}
	if got.Name != "Football 7" || got.Description != "Seven a side" {
		t.Errorf("metadata = %q, %q; want %q, %q", got.Name, got.Description, "Football 7", "Seven a side")
	}
	if got.Source != domain.SourceCustom {
		t.Errorf("Source = %q, want %q", got.Source, domain.SourceCustom)
	}
	if !got.Active {
		t.Error("Active = false, want a new modality to be active")
	}
	if !got.CreatedAt.Equal(now) || !got.UpdatedAt.Equal(now) {
		t.Errorf("timestamps = %v, %v; want %v", got.CreatedAt, got.UpdatedAt, now)
	}
	if len(modalities.created) != 1 || modalities.created[0].ID != got.ID {
		t.Fatalf("stored = %v, want the returned modality", modalities.created)
	}
}

func TestCreateModalityRejectsInvalidDefinition(t *testing.T) {
	cases := []struct {
		name         string
		disciplineID string
		code         string
	}{
		{name: "missing parent", disciplineID: "", code: "football-7"},
		{name: "invalid code", disciplineID: "discipline-1", code: "Football 7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			modalities := &fakeModalityRepository{}
			_, err := NewCreateModality(activeDiscipline(), modalities).Execute(context.Background(), tc.disciplineID, "", tc.code, "Football 7", "")

			var validation *apperr.ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("Execute() error = %v, want *apperr.ValidationError", err)
			}
			if len(modalities.created) != 0 {
				t.Errorf("stored %d modalities, want none", len(modalities.created))
			}
		})
	}
}

func TestCreateModalityRejectsUnknownDiscipline(t *testing.T) {
	disciplines := &fakeDisciplineRepository{byIDErr: apperr.ErrNotFound}
	modalities := &fakeModalityRepository{}
	_, err := NewCreateModality(disciplines, modalities).Execute(context.Background(), "missing", "", "football-7", "Football 7", "")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
	if len(modalities.created) != 0 {
		t.Errorf("stored %d modalities under a missing discipline", len(modalities.created))
	}
}

func TestCreateModalityRejectsInactiveDiscipline(t *testing.T) {
	disciplines := &fakeDisciplineRepository{byID: domain.Discipline{ID: "discipline-1", Active: false}}
	modalities := &fakeModalityRepository{}
	_, err := NewCreateModality(disciplines, modalities).Execute(context.Background(), "discipline-1", "", "football-7", "Football 7", "")
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Execute() error = %v, want apperr.ErrConflict", err)
	}
	if len(modalities.created) != 0 {
		t.Errorf("stored %d modalities under an inactive discipline", len(modalities.created))
	}
}

func TestCreateModalityPropagatesDuplicateCode(t *testing.T) {
	modalities := &fakeModalityRepository{createErr: apperr.ErrConflict}
	_, err := NewCreateModality(activeDiscipline(), modalities).Execute(context.Background(), "discipline-1", "", "football-7", "Football 7", "")
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Execute() error = %v, want apperr.ErrConflict", err)
	}
}

func TestGetModality(t *testing.T) {
	want := domain.Modality{ID: "modality-1", DisciplineID: "discipline-1", Code: "football-7"}
	got, err := NewGetModality(&fakeModalityRepository{byID: want}).Execute(context.Background(), "modality-1")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.ID != want.ID || got.DisciplineID != want.DisciplineID {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetModalityNotFound(t *testing.T) {
	repo := &fakeModalityRepository{byIDErr: apperr.ErrNotFound}
	if _, err := NewGetModality(repo).Execute(context.Background(), "missing"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
}

func TestListModalitiesScopesToTheDiscipline(t *testing.T) {
	want := []domain.Modality{
		{ID: "modality-1", DisciplineID: "discipline-1", Code: "football-7"},
		{ID: "modality-2", DisciplineID: "discipline-1", Code: "football-11"},
	}
	modalities := &fakeModalityRepository{list: want}
	got, _, err := NewListModalities(activeDiscipline(), modalities).Execute(context.Background(), "discipline-1", query.Page{Number: 1, Size: 10}, nil, nil)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("len(list) = %d, want %d", len(got), len(want))
	}
	if modalities.listedDisciplineID != "discipline-1" {
		t.Errorf("ListByDiscipline(%q), want %q", modalities.listedDisciplineID, "discipline-1")
	}
}

func TestListModalitiesRejectsUnknownDiscipline(t *testing.T) {
	disciplines := &fakeDisciplineRepository{byIDErr: apperr.ErrNotFound}
	modalities := &fakeModalityRepository{}
	_, _, err := NewListModalities(disciplines, modalities).Execute(context.Background(), "missing", query.Page{Number: 1, Size: 10}, nil, nil)
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
	if modalities.listedDisciplineID != "" {
		t.Errorf("ListByDiscipline was called for a missing discipline")
	}
}

func TestUpdateModalityNormalizesAndKeepsIdentity(t *testing.T) {
	now := time.Date(2026, 11, 9, 17, 0, 0, 0, time.UTC)
	stored := domain.Modality{ID: "modality-1", DisciplineID: "discipline-1", Code: "football-7"}
	modalities := &fakeModalityRepository{
		byID:         stored,
		updateResult: domain.Modality{ID: stored.ID, DisciplineID: stored.DisciplineID, Code: stored.Code, Name: "Football 7 a side", Description: "Indoor variant"},
	}
	update := NewUpdateModality(modalities)
	update.now = fixedNow(now)

	got, err := update.Execute(context.Background(), stored.ID, " Football 7 a side ", " Indoor variant ")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.Code != stored.Code || got.DisciplineID != stored.DisciplineID {
		t.Errorf("Execute() moved identity: %+v", got)
	}
	if modalities.updatedName != "Football 7 a side" || modalities.updatedDescription != "Indoor variant" {
		t.Errorf("Update() recorded %q, %q; want normalized metadata", modalities.updatedName, modalities.updatedDescription)
	}
	if !modalities.updatedAt.Equal(now) {
		t.Errorf("Update() at = %v, want %v", modalities.updatedAt, now)
	}
}

func TestUpdateModalityRejectsInvalidMetadata(t *testing.T) {
	modalities := &fakeModalityRepository{byID: domain.Modality{ID: "modality-1", DisciplineID: "discipline-1", Code: "football-7"}}
	_, err := NewUpdateModality(modalities).Execute(context.Background(), "modality-1", "Football 7", strings.Repeat("d", 256))

	var validation *apperr.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("Execute() error = %v, want *apperr.ValidationError", err)
	}
	if modalities.updatedID != "" {
		t.Errorf("Update() was called with invalid metadata")
	}
}

func TestUpdateModalityNotFound(t *testing.T) {
	modalities := &fakeModalityRepository{byIDErr: apperr.ErrNotFound}
	_, err := NewUpdateModality(modalities).Execute(context.Background(), "missing", "Football 7", "")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
}

func TestDeactivateModality(t *testing.T) {
	now := time.Date(2026, 11, 9, 18, 0, 0, 0, time.UTC)
	modalities := &fakeModalityRepository{deactivateResult: domain.Modality{ID: "modality-1", Active: false}}
	deactivate := NewDeactivateModality(modalities)
	deactivate.now = fixedNow(now)

	if _, err := deactivate.Execute(context.Background(), "modality-1"); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if modalities.deactivatedID != "modality-1" || !modalities.deactivatedAt.Equal(now) {
		t.Errorf("Deactivate(%q, %v), want (modality-1, %v)", modalities.deactivatedID, modalities.deactivatedAt, now)
	}
}

func TestDeactivateModalityNotFound(t *testing.T) {
	modalities := &fakeModalityRepository{deactivateErr: apperr.ErrNotFound}
	if _, err := NewDeactivateModality(modalities).Execute(context.Background(), "missing"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
}
