package adapter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/discipline/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// newTestDB opens an isolated in-memory database with the discipline schema.
func newTestDB(t *testing.T) *bun.DB {
	t.Helper()

	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := sqlite.Migrate(context.Background(), db, migrations.Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	return db
}

func testDiscipline(id, code string, createdAt time.Time) domain.Discipline {
	return domain.Discipline{
		ID:          id,
		Code:        code,
		Name:        code,
		Description: "seeded by the test",
		Source:      domain.SourceCustom,
		Active:      true,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
	}
}

func TestDisciplineRepositoryRoundTrip(t *testing.T) {
	repo := NewDisciplineRepository(newTestDB(t))
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

	if err := repo.Create(ctx, testDiscipline("discipline-1", "football", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.ByID(ctx, "discipline-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if got.Code != "football" || got.Name != "football" || got.Source != domain.SourceCustom || !got.Active {
		t.Errorf("ByID() = %+v, want the stored row", got)
	}
	if !got.CreatedAt.Equal(createdAt) || !got.UpdatedAt.Equal(createdAt) {
		t.Errorf("timestamps = %v, %v; want %v", got.CreatedAt, got.UpdatedAt, createdAt)
	}

	// The source is a schema branch too: a built-in row must round-trip as
	// builtin, not fall back to the custom default.
	builtin := testDiscipline("discipline-2", "basketball", createdAt)
	builtin.Source = domain.SourceBuiltin
	if err := repo.Create(ctx, builtin); err != nil {
		t.Fatalf("Create(builtin) error = %v", err)
	}
	got, err = repo.ByID(ctx, "discipline-2")
	if err != nil {
		t.Fatalf("ByID(builtin) error = %v", err)
	}
	if got.Source != domain.SourceBuiltin {
		t.Errorf("Source = %q, want %q", got.Source, domain.SourceBuiltin)
	}
}

func TestDisciplineRepositoryRejectsDuplicateCode(t *testing.T) {
	repo := NewDisciplineRepository(newTestDB(t))
	ctx := context.Background()
	createdAt := time.Now().UTC()

	if err := repo.Create(ctx, testDiscipline("discipline-1", "football", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	err := repo.Create(ctx, testDiscipline("discipline-2", "football", createdAt))
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Create(duplicate code) error = %v, want apperr.ErrConflict", err)
	}
}

func TestDisciplineRepositoryNotFound(t *testing.T) {
	repo := NewDisciplineRepository(newTestDB(t))
	if _, err := repo.ByID(context.Background(), "missing"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("ByID(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestDisciplineRepositoryListKeepsStableOrder(t *testing.T) {
	repo := NewDisciplineRepository(newTestDB(t))
	ctx := context.Background()
	earlier := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	later := earlier.Add(time.Minute)

	if err := repo.Create(ctx, testDiscipline("discipline-2", "basketball", later)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := repo.Create(ctx, testDiscipline("discipline-1", "football", earlier)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	list, _, err := repo.List(ctx, query.Page{Number: 1, Size: 100}, nil, nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("len(list) = %d, want 2", len(list))
	}
	if list[0].Code != "football" || list[1].Code != "basketball" {
		t.Errorf("list order = %q, %q; want football, basketball", list[0].Code, list[1].Code)
	}
}

func TestDisciplineRepositoryDeactivateIsSafeToRepeat(t *testing.T) {
	repo := NewDisciplineRepository(newTestDB(t))
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	deactivatedAt := createdAt.Add(time.Hour)

	if err := repo.Create(ctx, testDiscipline("discipline-1", "football", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.Deactivate(ctx, "discipline-1", deactivatedAt)
	if err != nil {
		t.Fatalf("Deactivate() error = %v", err)
	}
	if got.Active {
		t.Error("Active = true, want false")
	}
	if !got.UpdatedAt.Equal(deactivatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, deactivatedAt)
	}
	// Deactivation must not touch anything but the lifecycle fields.
	if got.Code != "football" || got.Name != "football" || got.Description != "seeded by the test" ||
		got.Source != domain.SourceCustom || !got.CreatedAt.Equal(createdAt) {
		t.Errorf("deactivated row = %+v, want every other field preserved", got)
	}

	list, _, err := repo.List(ctx, query.Page{Number: 1, Size: 100}, nil, nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != 1 || list[0].Active {
		t.Errorf("List() = %+v, want the inactive row in the list", list)
	}

	// A retried deactivation must not fail and must not move the timestamp.
	again, err := repo.Deactivate(ctx, "discipline-1", deactivatedAt.Add(time.Hour))
	if err != nil {
		t.Fatalf("Deactivate(again) error = %v", err)
	}
	if again.Active {
		t.Error("Active = true after the retried deactivation")
	}
	if !again.UpdatedAt.Equal(deactivatedAt) {
		t.Errorf("UpdatedAt = %v after the retry, want %v", again.UpdatedAt, deactivatedAt)
	}

	if _, err := repo.Deactivate(ctx, "missing", deactivatedAt); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Deactivate(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func seedDiscipline(t *testing.T, repo *DisciplineRepository, id, code string, at time.Time) {
	t.Helper()
	if err := repo.Create(context.Background(), testDiscipline(id, code, at)); err != nil {
		t.Fatalf("seed discipline %q: %v", code, err)
	}
}

func testModality(id, disciplineID, code string, createdAt time.Time) domain.Modality {
	return domain.Modality{
		ID:           id,
		DisciplineID: disciplineID,
		Code:         code,
		Name:         code,
		Description:  "seeded by the test",
		Source:       domain.SourceCustom,
		Active:       true,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}
}

func TestModalityRepositoryRoundTrip(t *testing.T) {
	db := newTestDB(t)
	disciplines := NewDisciplineRepository(db)
	repo := NewModalityRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	seedDiscipline(t, disciplines, "discipline-1", "football", createdAt)

	if err := repo.Create(ctx, testModality("modality-1", "discipline-1", "football-7", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.ByID(ctx, "modality-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if got.DisciplineID != "discipline-1" || got.Code != "football-7" || got.Name != "football-7" ||
		got.Source != domain.SourceCustom || !got.Active {
		t.Errorf("ByID() = %+v, want the stored row", got)
	}
	if !got.CreatedAt.Equal(createdAt) || !got.UpdatedAt.Equal(createdAt) {
		t.Errorf("timestamps = %v, %v; want %v", got.CreatedAt, got.UpdatedAt, createdAt)
	}

	// The source is a schema branch too: a built-in modality must round-trip as
	// builtin, not fall back to the custom default.
	builtin := testModality("modality-2", "discipline-1", "football-11", createdAt)
	builtin.Source = domain.SourceBuiltin
	if err := repo.Create(ctx, builtin); err != nil {
		t.Fatalf("Create(builtin) error = %v", err)
	}
	got, err = repo.ByID(ctx, "modality-2")
	if err != nil {
		t.Fatalf("ByID(builtin) error = %v", err)
	}
	if got.Source != domain.SourceBuiltin {
		t.Errorf("Source = %q, want %q", got.Source, domain.SourceBuiltin)
	}
}

func TestModalityRepositoryScopesCodesToTheDiscipline(t *testing.T) {
	db := newTestDB(t)
	disciplines := NewDisciplineRepository(db)
	repo := NewModalityRepository(db)
	ctx := context.Background()
	createdAt := time.Now().UTC()
	seedDiscipline(t, disciplines, "football", "football", createdAt)
	seedDiscipline(t, disciplines, "basketball", "basketball", createdAt)

	if err := repo.Create(ctx, testModality("football-7", "football", "seven-a-side", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	err := repo.Create(ctx, testModality("football-7-again", "football", "seven-a-side", createdAt))
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Create(duplicate code) error = %v, want apperr.ErrConflict", err)
	}

	// The same code under another discipline is a distinct modality.
	if err := repo.Create(ctx, testModality("basketball-7", "basketball", "seven-a-side", createdAt)); err != nil {
		t.Fatalf("Create(same code, other discipline) error = %v", err)
	}
}

func TestModalityRepositoryNotFound(t *testing.T) {
	repo := NewModalityRepository(newTestDB(t))
	if _, err := repo.ByID(context.Background(), "missing"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("ByID(missing) error = %v, want apperr.ErrNotFound", err)
	}
	if _, err := repo.Update(context.Background(), "missing", "Football 7", "", time.Now().UTC()); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Update(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestModalityRepositoryListByDisciplineParentAndEmpty(t *testing.T) {
	db := newTestDB(t)
	disciplines := NewDisciplineRepository(db)
	repo := NewModalityRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	seedDiscipline(t, disciplines, "discipline-1", "football", createdAt)

	// Unknown discipline keeps the not-found semantics.
	if _, _, err := repo.ListByDiscipline(ctx, "missing", query.Page{Number: 1, Size: 100}, nil, nil); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("ListByDiscipline(missing) error = %v, want apperr.ErrNotFound", err)
	}

	// Known discipline with no modalities returns an empty page.
	list, total, err := repo.ListByDiscipline(ctx, "discipline-1", query.Page{Number: 1, Size: 100}, nil, nil)
	if err != nil {
		t.Fatalf("ListByDiscipline(empty) error = %v", err)
	}
	if len(list) != 0 || total != 0 {
		t.Fatalf("ListByDiscipline(empty) = %d items, total %d; want 0", len(list), total)
	}
}

func TestModalityRepositoryListIsScopedAndOrdered(t *testing.T) {
	db := newTestDB(t)
	disciplines := NewDisciplineRepository(db)
	repo := NewModalityRepository(db)
	ctx := context.Background()
	earlier := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	later := earlier.Add(time.Minute)
	seedDiscipline(t, disciplines, "football", "football", earlier)
	seedDiscipline(t, disciplines, "basketball", "basketball", earlier)

	if err := repo.Create(ctx, testModality("modality-2", "football", "football-11", later)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := repo.Create(ctx, testModality("modality-1", "football", "football-7", earlier)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	// The same timestamp as football-7 proves the code tie-break.
	if err := repo.Create(ctx, testModality("modality-4", "football", "football-3x3", earlier)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := repo.Create(ctx, testModality("modality-3", "basketball", "basketball-3x3", earlier)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	list, _, err := repo.ListByDiscipline(ctx, "football", query.Page{Number: 1, Size: 100}, nil, nil)
	if err != nil {
		t.Fatalf("ListByDiscipline() error = %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("len(list) = %d, want 3", len(list))
	}
	want := []string{"football-3x3", "football-7", "football-11"}
	for i, code := range want {
		if list[i].Code != code {
			t.Fatalf("list order = %q, %q, %q; want %v", list[0].Code, list[1].Code, list[2].Code, want)
		}
	}
}

func TestModalityRepositoryUpdateChangesOnlyMetadata(t *testing.T) {
	db := newTestDB(t)
	disciplines := NewDisciplineRepository(db)
	repo := NewModalityRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	seedDiscipline(t, disciplines, "discipline-1", "football", createdAt)

	if err := repo.Create(ctx, testModality("modality-1", "discipline-1", "football-7", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.Update(ctx, "modality-1", "Football 7 a side", "Indoor variant", updatedAt)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got.Name != "Football 7 a side" || got.Description != "Indoor variant" {
		t.Errorf("Update() = %+v, want the new metadata", got)
	}
	if !got.UpdatedAt.Equal(updatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, updatedAt)
	}
	// The code and the parent are identity: an update must never move them.
	if got.Code != "football-7" || got.DisciplineID != "discipline-1" || got.Source != domain.SourceCustom ||
		!got.Active || !got.CreatedAt.Equal(createdAt) {
		t.Errorf("updated row = %+v, want every identity field preserved", got)
	}
}

func TestModalityRepositoryDeactivateIsSafeToRepeat(t *testing.T) {
	db := newTestDB(t)
	disciplines := NewDisciplineRepository(db)
	repo := NewModalityRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	deactivatedAt := createdAt.Add(time.Hour)
	seedDiscipline(t, disciplines, "discipline-1", "football", createdAt)

	if err := repo.Create(ctx, testModality("modality-1", "discipline-1", "football-7", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.Deactivate(ctx, "modality-1", deactivatedAt)
	if err != nil {
		t.Fatalf("Deactivate() error = %v", err)
	}
	if got.Active {
		t.Error("Active = true, want false")
	}
	if !got.UpdatedAt.Equal(deactivatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, deactivatedAt)
	}
	// Deactivation must not touch anything but the lifecycle fields.
	if got.Code != "football-7" || got.DisciplineID != "discipline-1" || got.Source != domain.SourceCustom ||
		!got.CreatedAt.Equal(createdAt) {
		t.Errorf("deactivated row = %+v, want every other field preserved", got)
	}

	list, _, err := repo.ListByDiscipline(ctx, "discipline-1", query.Page{Number: 1, Size: 100}, nil, nil)
	if err != nil {
		t.Fatalf("ListByDiscipline() error = %v", err)
	}
	if len(list) != 1 || list[0].Active {
		t.Errorf("ListByDiscipline() = %+v, want the inactive row in the list", list)
	}

	// A retried deactivation must not fail and must not move the timestamp.
	again, err := repo.Deactivate(ctx, "modality-1", deactivatedAt.Add(time.Hour))
	if err != nil {
		t.Fatalf("Deactivate(again) error = %v", err)
	}
	if again.Active {
		t.Error("Active = true after the retried deactivation")
	}
	if !again.UpdatedAt.Equal(deactivatedAt) {
		t.Errorf("UpdatedAt = %v after the retry, want %v", again.UpdatedAt, deactivatedAt)
	}

	if _, err := repo.Deactivate(ctx, "missing", deactivatedAt); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Deactivate(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestDisciplineRepositoryRejectsDeactivationWithActiveModality(t *testing.T) {
	db := newTestDB(t)
	disciplines := NewDisciplineRepository(db)
	modalities := NewModalityRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	seedDiscipline(t, disciplines, "discipline-1", "football", createdAt)

	if err := modalities.Create(ctx, testModality("modality-1", "discipline-1", "football-7", createdAt)); err != nil {
		t.Fatalf("Create(modality) error = %v", err)
	}

	// The active child blocks the retirement and leaves the discipline intact.
	if _, err := disciplines.Deactivate(ctx, "discipline-1", createdAt.Add(time.Hour)); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Deactivate(with active modality) error = %v, want apperr.ErrConflict", err)
	}
	got, err := disciplines.ByID(ctx, "discipline-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if !got.Active {
		t.Error("Active = false after a rejected deactivation")
	}
	if !got.UpdatedAt.Equal(createdAt) {
		t.Errorf("UpdatedAt = %v after a rejected deactivation, want %v", got.UpdatedAt, createdAt)
	}

	// Once the child is retired, the parent can retire too.
	if _, err := modalities.Deactivate(ctx, "modality-1", createdAt.Add(2*time.Hour)); err != nil {
		t.Fatalf("Deactivate(modality) error = %v", err)
	}
	got, err = disciplines.Deactivate(ctx, "discipline-1", createdAt.Add(3*time.Hour))
	if err != nil {
		t.Fatalf("Deactivate(after retiring the modality) error = %v", err)
	}
	if got.Active {
		t.Error("Active = true, want the discipline retired")
	}
}
