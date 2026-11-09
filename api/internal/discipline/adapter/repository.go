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

// Update changes the mutable metadata of a discipline. The code and the source
// are not updated, so an administrator cannot re-code a definition.
func (r *DisciplineRepository) Update(ctx context.Context, id, name, description string, at time.Time) (domain.Discipline, error) {
	if _, err := r.db.NewUpdate().
		Model((*disciplineModel)(nil)).
		Set("name = ?", name).
		Set("description = ?", description).
		Set("updated_at = ?", at.UTC()).
		Where("dis.id = ?", id).
		Exec(ctx); err != nil {
		return domain.Discipline{}, fmt.Errorf("update discipline: %w", err)
	}
	return r.ByID(ctx, id)
}

// Deactivate marks a discipline inactive, preserving the row. Deactivating an
// inactive discipline is a no-op that returns the stored row, so a retried
// request stays safe. A discipline with an active modality cannot be
// deactivated: the guard is part of the UPDATE, so the check and the write
// cannot diverge.
func (r *DisciplineRepository) Deactivate(ctx context.Context, id string, at time.Time) (domain.Discipline, error) {
	if _, err := r.db.NewUpdate().
		Model((*disciplineModel)(nil)).
		Set("active = ?", false).
		Set("updated_at = ?", at.UTC()).
		Where("dis.id = ?", id).
		Where("dis.active = ?", true).
		Where("NOT EXISTS (SELECT 1 FROM modalities WHERE discipline_id = ? AND active = ?)", id, true).
		Exec(ctx); err != nil {
		return domain.Discipline{}, fmt.Errorf("deactivate discipline: %w", err)
	}

	discipline, err := r.ByID(ctx, id)
	if err != nil {
		return domain.Discipline{}, err
	}
	if discipline.Active {
		return domain.Discipline{}, fmt.Errorf("deactivate discipline: %w", apperr.ErrConflict)
	}
	return discipline, nil
}

// ModalityRepository stores discipline modalities in the Bun database.
type ModalityRepository struct {
	db bun.IDB
}

// NewModalityRepository returns the discipline modality repository.
func NewModalityRepository(db *bun.DB) *ModalityRepository {
	return &ModalityRepository{db: db}
}

// Create inserts a new modality. A duplicate code within the discipline becomes
// apperr.ErrConflict; the same code under another discipline is a distinct
// modality.
func (r *ModalityRepository) Create(ctx context.Context, modality domain.Modality) error {
	model := toModalityModel(modality)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if database.IsConstraintViolation(err) {
			return fmt.Errorf("create modality: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create modality: %w", err)
	}
	return nil
}

// ByID returns the modality with the given id.
func (r *ModalityRepository) ByID(ctx context.Context, id string) (domain.Modality, error) {
	var model modalityModel
	if err := r.db.NewSelect().Model(&model).Where("mod.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Modality{}, fmt.Errorf("find modality by id: %w", apperr.ErrNotFound)
		}
		return domain.Modality{}, fmt.Errorf("find modality by id: %w", err)
	}
	return toModalityDomain(model), nil
}

// ListByDiscipline returns the modalities of one discipline, oldest first and
// by code within the same timestamp so the order is stable.
func (r *ModalityRepository) ListByDiscipline(ctx context.Context, disciplineID string) ([]domain.Modality, error) {
	var models []modalityModel
	if err := r.db.NewSelect().
		Model(&models).
		Where("mod.discipline_id = ?", disciplineID).
		Order("mod.created_at ASC", "mod.code ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("list modalities: %w", err)
	}

	modalities := make([]domain.Modality, 0, len(models))
	for _, model := range models {
		modalities = append(modalities, toModalityDomain(model))
	}
	return modalities, nil
}

// Update changes the mutable metadata of a modality. The code and the source
// are not updated, so an administrator cannot re-code a definition.
func (r *ModalityRepository) Update(ctx context.Context, id, name, description string, at time.Time) (domain.Modality, error) {
	if _, err := r.db.NewUpdate().
		Model((*modalityModel)(nil)).
		Set("name = ?", name).
		Set("description = ?", description).
		Set("updated_at = ?", at.UTC()).
		Where("mod.id = ?", id).
		Exec(ctx); err != nil {
		return domain.Modality{}, fmt.Errorf("update modality: %w", err)
	}
	return r.ByID(ctx, id)
}

// Deactivate marks a modality inactive, preserving the row. Deactivating an
// inactive modality is a no-op that returns the stored row, so a retried request
// stays safe.
func (r *ModalityRepository) Deactivate(ctx context.Context, id string, at time.Time) (domain.Modality, error) {
	if _, err := r.db.NewUpdate().
		Model((*modalityModel)(nil)).
		Set("active = ?", false).
		Set("updated_at = ?", at.UTC()).
		Where("mod.id = ?", id).
		Where("mod.active = ?", true).
		Exec(ctx); err != nil {
		return domain.Modality{}, fmt.Errorf("deactivate modality: %w", err)
	}
	return r.ByID(ctx, id)
}

// ActiveModality satisfies the ruleset slice's ModalityCatalog port: it
// reports apperr.ErrNotFound for an unknown id and apperr.ErrConflict for a
// retired modality, so a ruleset cannot be written under a retired parent.
func (r *ModalityRepository) ActiveModality(ctx context.Context, id string) error {
	modality, err := r.ByID(ctx, id)
	if err != nil {
		return err
	}
	if !modality.Active {
		return fmt.Errorf("modality: %w", apperr.ErrConflict)
	}
	return nil
}
