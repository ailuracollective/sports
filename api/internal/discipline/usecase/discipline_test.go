package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

type fakeDisciplineRepository struct {
	created   []domain.Discipline
	createErr error

	byID    domain.Discipline
	byIDErr error

	list    []domain.Discipline
	listErr error

	updatedID          string
	updatedName        string
	updatedDescription string
	updatedAt          time.Time
	updateResult       domain.Discipline
	updateErr          error

	deactivatedID    string
	deactivatedAt    time.Time
	deactivateResult domain.Discipline
	deactivateErr    error
}

func (f *fakeDisciplineRepository) Create(_ context.Context, discipline domain.Discipline) error {
	f.created = append(f.created, discipline)
	return f.createErr
}

func (f *fakeDisciplineRepository) ByID(_ context.Context, _ string) (domain.Discipline, error) {
	return f.byID, f.byIDErr
}

func (f *fakeDisciplineRepository) List(_ context.Context, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Discipline, int, error) {
	return f.list, len(f.list), f.listErr
}

func (f *fakeDisciplineRepository) Update(_ context.Context, id, name, description string, at time.Time) (domain.Discipline, error) {
	f.updatedID = id
	f.updatedName = name
	f.updatedDescription = description
	f.updatedAt = at
	return f.updateResult, f.updateErr
}

func (f *fakeDisciplineRepository) Deactivate(_ context.Context, id string, at time.Time) (domain.Discipline, error) {
	f.deactivatedID = id
	f.deactivatedAt = at
	return f.deactivateResult, f.deactivateErr
}

func fixedNow(now time.Time) func() time.Time {
	return func() time.Time { return now }
}

func TestCreateDisciplineStoresCustomDefinition(t *testing.T) {
	now := time.Date(2026, 11, 9, 16, 30, 0, 0, time.UTC)
	repo := &fakeDisciplineRepository{}
	create := NewCreateDiscipline(repo)
	create.now = fixedNow(now)

	got, err := create.Execute(context.Background(), "", "  Football ", " Football ", " Association football ")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := uuid.Parse(got.ID); err != nil {
		t.Errorf("ID = %q, want a UUID", got.ID)
	}
	if got.Code != "football" {
		t.Errorf("Code = %q, want %q", got.Code, "football")
	}
	if got.Name != "Football" {
		t.Errorf("Name = %q, want %q", got.Name, "Football")
	}
	if got.Description != "Association football" {
		t.Errorf("Description = %q, want %q", got.Description, "Association football")
	}
	if got.Source != domain.SourceCustom {
		t.Errorf("Source = %q, want %q", got.Source, domain.SourceCustom)
	}
	if !got.Active {
		t.Error("Active = false, want a new discipline to be active")
	}
	if !got.CreatedAt.Equal(now) || !got.UpdatedAt.Equal(now) {
		t.Errorf("timestamps = %v, %v; want %v", got.CreatedAt, got.UpdatedAt, now)
	}
	if len(repo.created) != 1 || repo.created[0].ID != got.ID {
		t.Fatalf("stored = %v, want the returned discipline", repo.created)
	}
}

func TestCreateDisciplineRejectsInvalidDefinition(t *testing.T) {
	repo := &fakeDisciplineRepository{}
	_, err := NewCreateDiscipline(repo).Execute(context.Background(), "", "1football", "Football", "")

	var validation *apperr.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("Execute() error = %v, want *apperr.ValidationError", err)
	}
	if len(repo.created) != 0 {
		t.Errorf("stored %d disciplines, want none", len(repo.created))
	}
}

func TestCreateDisciplinePropagatesDuplicateCode(t *testing.T) {
	repo := &fakeDisciplineRepository{createErr: apperr.ErrConflict}
	_, err := NewCreateDiscipline(repo).Execute(context.Background(), "", "football", "Football", "")
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Execute() error = %v, want apperr.ErrConflict", err)
	}
}

func TestGetDiscipline(t *testing.T) {
	want := domain.Discipline{ID: "discipline-1", Code: "football"}
	got, err := NewGetDiscipline(&fakeDisciplineRepository{byID: want}).Execute(context.Background(), "discipline-1")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.ID != want.ID {
		t.Errorf("ID = %q, want %q", got.ID, want.ID)
	}
}

func TestGetDisciplineNotFound(t *testing.T) {
	repo := &fakeDisciplineRepository{byIDErr: apperr.ErrNotFound}
	_, err := NewGetDiscipline(repo).Execute(context.Background(), "missing")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
}

func TestListDisciplines(t *testing.T) {
	want := []domain.Discipline{{ID: "1", Code: "football"}, {ID: "2", Code: "basketball"}}
	got, _, err := NewListDisciplines(&fakeDisciplineRepository{list: want}).Execute(context.Background(), query.Page{Number: 1, Size: 10}, nil, nil)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("len(list) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].ID != want[i].ID {
			t.Errorf("list[%d].ID = %q, want %q", i, got[i].ID, want[i].ID)
		}
	}
}

func TestListDisciplinesReturnsRepositoryError(t *testing.T) {
	wantErr := errors.New("database is down")
	_, _, err := NewListDisciplines(&fakeDisciplineRepository{listErr: wantErr}).Execute(context.Background(), query.Page{Number: 1, Size: 10}, nil, nil)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}

func TestDeactivateDiscipline(t *testing.T) {
	now := time.Date(2026, 11, 9, 18, 0, 0, 0, time.UTC)
	want := domain.Discipline{ID: "discipline-1", Code: "football", Active: false}
	repo := &fakeDisciplineRepository{deactivateResult: want}
	deactivate := NewDeactivateDiscipline(repo)
	deactivate.now = fixedNow(now)

	got, err := deactivate.Execute(context.Background(), "discipline-1")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.Active {
		t.Error("Active = true, want false")
	}
	if repo.deactivatedID != "discipline-1" {
		t.Errorf("deactivated id = %q, want %q", repo.deactivatedID, "discipline-1")
	}
	if !repo.deactivatedAt.Equal(now) {
		t.Errorf("deactivated at = %v, want %v", repo.deactivatedAt, now)
	}
}

func TestDeactivateDisciplineNotFound(t *testing.T) {
	repo := &fakeDisciplineRepository{deactivateErr: apperr.ErrNotFound}
	_, err := NewDeactivateDiscipline(repo).Execute(context.Background(), "missing")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want apperr.ErrNotFound", err)
	}
}

func TestUpdateDisciplineKeepsCodeAndNormalizes(t *testing.T) {
	now := time.Date(2026, 11, 9, 19, 0, 0, 0, time.UTC)
	stored := domain.Discipline{ID: "discipline-1", Code: "football", Name: "Football", Description: "old"}
	repo := &fakeDisciplineRepository{byID: stored, updateResult: stored}
	update := NewUpdateDiscipline(repo)
	update.now = fixedNow(now)

	got, err := update.Execute(context.Background(), stored.ID, " Soccer ", "")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.Code != stored.Code {
		t.Errorf("Execute() moved code: %+v", got)
	}
	if repo.updatedName != "Soccer" || repo.updatedDescription != "old" {
		t.Errorf("Update() recorded %q, %q; want normalized name and kept description", repo.updatedName, repo.updatedDescription)
	}
	if !repo.updatedAt.Equal(now) {
		t.Errorf("Update() at = %v, want %v", repo.updatedAt, now)
	}
}
