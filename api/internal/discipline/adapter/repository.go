package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
)

// DisciplineRepository stores the discipline catalog in the Bun database.
type DisciplineRepository struct {
	db bun.IDB
}

// NewDisciplineRepository returns the discipline catalog repository.
func NewDisciplineRepository(db *bun.DB) *DisciplineRepository {
	return &DisciplineRepository{db: db}
}

// Create inserts a new discipline. A duplicate code becomes apperr.ErrConflict.
func (r *DisciplineRepository) Create(ctx context.Context, discipline domain.Discipline) error {
	model := toDisciplineModel(discipline)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if database.IsConstraintViolation(err) {
			return fmt.Errorf("create discipline: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create discipline: %w", err)
	}
	return nil
}

// ByID returns the discipline with the given id.
func (r *DisciplineRepository) ByID(ctx context.Context, id string) (domain.Discipline, error) {
	var model disciplineModel
	if err := r.db.NewSelect().Model(&model).Where("dis.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Discipline{}, fmt.Errorf("find discipline by id: %w", apperr.ErrNotFound)
		}
		return domain.Discipline{}, fmt.Errorf("find discipline by id: %w", err)
	}
	return toDisciplineDomain(model), nil
}

// List returns every discipline, oldest first and by code within the same
// timestamp so the order is stable.
func (r *DisciplineRepository) List(ctx context.Context) ([]domain.Discipline, error) {
	var models []disciplineModel
	if err := r.db.NewSelect().
		Model(&models).
		Order("dis.created_at ASC", "dis.code ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("list disciplines: %w", err)
	}

	disciplines := make([]domain.Discipline, 0, len(models))
	for _, model := range models {
		disciplines = append(disciplines, toDisciplineDomain(model))
	}
	return disciplines, nil
}

// Deactivate marks a discipline inactive, preserving the row. Deactivating an
// inactive discipline is a no-op that returns the stored row, so a retried
// request stays safe.
func (r *DisciplineRepository) Deactivate(ctx context.Context, id string, at time.Time) (domain.Discipline, error) {
	if _, err := r.db.NewUpdate().
		Model((*disciplineModel)(nil)).
		Set("active = ?", false).
		Set("updated_at = ?", at.UTC()).
		Where("dis.id = ?", id).
		Where("dis.active = ?", true).
		Exec(ctx); err != nil {
		return domain.Discipline{}, fmt.Errorf("deactivate discipline: %w", err)
	}
	return r.ByID(ctx, id)
}
