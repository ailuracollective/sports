package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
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
		if sqlite.IsConstraintViolation(err) {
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

// disciplineSortColumns maps the public sort fields of a discipline list to
// their SQL expressions.
var disciplineSortColumns = map[string]string{
	"code":       "dis.code",
	"name":       "LOWER(dis.name)",
	"created_at": "dis.created_at",
}

// disciplineFilterColumns maps the public filter fields of a discipline list to
// their SQL expressions.
var disciplineFilterColumns = map[string]string{
	"code": "LOWER(dis.code)",
	"name": "LOWER(dis.name)",
}

// applyFilters narrows a select with one case-insensitive contains condition
// per known filter. ParseList rejects unknown fields, so they are ignored here.
func applyFilters(q *bun.SelectQuery, filters []query.Filter, columns map[string]string) *bun.SelectQuery {
	for _, filter := range filters {
		if column, ok := columns[filter.Field]; ok {
			q = q.Where(column+` LIKE ?`+database.LikeEscape, database.LikeContains(filter.Value))
		}
	}
	return q
}

// List returns one page of disciplines in the requested order. The count is
// the number of disciplines before paging.
func (r *DisciplineRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Discipline, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*disciplineModel)(nil)), filters, disciplineFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count disciplines: %w", err)
	}
	var models []disciplineModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, disciplineFilterColumns).
		OrderExpr(database.OrderBy(sorts, disciplineSortColumns, "dis.created_at ASC, dis.code ASC", "dis.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list disciplines: %w", err)
	}

	disciplines := make([]domain.Discipline, 0, len(models))
	for _, model := range models {
		disciplines = append(disciplines, toDisciplineDomain(model))
	}
	return disciplines, int(total), nil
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
		if sqlite.IsConstraintViolation(err) {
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

// modalitySortColumns maps the public sort fields of a modality list to their
// SQL expressions.
var modalitySortColumns = map[string]string{
	"code":       "mod.code",
	"name":       "LOWER(mod.name)",
	"created_at": "mod.created_at",
}

// modalityFilterColumns maps the public filter fields of a modality list to
// their SQL expressions.
var modalityFilterColumns = map[string]string{
	"code": "LOWER(mod.code)",
	"name": "LOWER(mod.name)",
}

// ListByDiscipline returns one page of the modalities of one discipline. An
// unknown parent is apperr.ErrNotFound; the count is the number of modalities
// before paging.
func (r *ModalityRepository) ListByDiscipline(ctx context.Context, disciplineID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Modality, int, error) {
	// Parent existence is checked once: Count never reports a missing row, so a
	// SELECT is the reliable not-found signal for an unknown discipline.
	var parent string
	if err := r.db.NewSelect().Model((*disciplineModel)(nil)).
		Column("dis.id").
		Where("dis.id = ?", disciplineID).
		Scan(ctx, &parent); err != nil {
		if database.IsNotFound(err) {
			return nil, 0, fmt.Errorf("list modalities: %w", apperr.ErrNotFound)
		}
		return nil, 0, fmt.Errorf("find discipline: %w", err)
	}

	total, err := applyFilters(
		r.db.NewSelect().Model((*modalityModel)(nil)).
			Where("mod.discipline_id = ?", disciplineID),
		filters, modalityFilterColumns,
	).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count modalities: %w", err)
	}
	var models []modalityModel
	if err := applyFilters(
		r.db.NewSelect().
			Model(&models).
			Where("mod.discipline_id = ?", disciplineID),
		filters, modalityFilterColumns,
	).
		OrderExpr(database.OrderBy(sorts, modalitySortColumns, "mod.created_at ASC, mod.code ASC", "mod.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list modalities: %w", err)
	}

	modalities := make([]domain.Modality, 0, len(models))
	for _, model := range models {
		modalities = append(modalities, toModalityDomain(model))
	}
	return modalities, int(total), nil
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
