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
	"github.com/ailuracollective/sports/api/internal/platform/database"
)

// newTestDB opens an isolated in-memory database with the discipline schema.
func newTestDB(t *testing.T) *bun.DB {
	t.Helper()

	db, err := database.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db, migrations.Migrations()); err != nil {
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

	list, err := repo.List(ctx)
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

	list, err := repo.List(ctx)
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
