package adapter

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/organization/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// NeighborhoodRepository stores neighborhoods in the Bun database.
type NeighborhoodRepository struct {
	db bun.IDB
}

// NewNeighborhoodRepository returns the neighborhood repository.
func NewNeighborhoodRepository(db *bun.DB) *NeighborhoodRepository {
	return &NeighborhoodRepository{db: db}
}

// Create inserts a new neighborhood.
func (r *NeighborhoodRepository) Create(ctx context.Context, neighborhood domain.Neighborhood) error {
	model := toNeighborhoodModel(neighborhood)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		return fmt.Errorf("create neighborhood: %w", err)
	}
	return nil
}

// ByID returns the neighborhood with the given id.
func (r *NeighborhoodRepository) ByID(ctx context.Context, id string) (domain.Neighborhood, error) {
	var model neighborhoodModel
	if err := r.db.NewSelect().Model(&model).Where("nbh.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Neighborhood{}, fmt.Errorf("find neighborhood by id: %w", apperr.ErrNotFound)
		}
		return domain.Neighborhood{}, fmt.Errorf("find neighborhood by id: %w", err)
	}
	return toNeighborhoodDomain(model), nil
}

var neighborhoodSortColumns = map[string]string{
	"name":       "LOWER(nbh.name)",
	"created_at": "nbh.created_at",
}

var neighborhoodFilterColumns = map[string]string{
	"name": "LOWER(nbh.name)",
}

// List returns one page of neighborhoods in the requested order.
func (r *NeighborhoodRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Neighborhood, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*neighborhoodModel)(nil)), filters, neighborhoodFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count neighborhoods: %w", err)
	}
	var models []neighborhoodModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, neighborhoodFilterColumns).
		OrderExpr(database.OrderBy(sorts, neighborhoodSortColumns, "nbh.created_at ASC, nbh.name ASC", "nbh.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list neighborhoods: %w", err)
	}
	neighborhoods := make([]domain.Neighborhood, 0, len(models))
	for _, model := range models {
		neighborhoods = append(neighborhoods, toNeighborhoodDomain(model))
	}
	return neighborhoods, int(total), nil
}

// Update changes the mutable metadata of a neighborhood.
func (r *NeighborhoodRepository) Update(ctx context.Context, id, name, description string, at time.Time) (domain.Neighborhood, error) {
	if _, err := r.db.NewUpdate().
		Model((*neighborhoodModel)(nil)).
		Set("name = ?", name).
		Set("description = ?", description).
		Set("updated_at = ?", at.UTC()).
		Where("nbh.id = ?", id).
		Exec(ctx); err != nil {
		return domain.Neighborhood{}, fmt.Errorf("update neighborhood: %w", err)
	}
	return r.ByID(ctx, id)
}

// InstitutionRepository stores institutions in the Bun database.
type InstitutionRepository struct {
	db bun.IDB
}

// NewInstitutionRepository returns the institution repository.
func NewInstitutionRepository(db *bun.DB) *InstitutionRepository {
	return &InstitutionRepository{db: db}
}

// Create inserts a new institution.
func (r *InstitutionRepository) Create(ctx context.Context, institution domain.Institution) error {
	model := toInstitutionModel(institution)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		return fmt.Errorf("create institution: %w", err)
	}
	return nil
}

// ByID returns the institution with the given id.
func (r *InstitutionRepository) ByID(ctx context.Context, id string) (domain.Institution, error) {
	var model institutionModel
	if err := r.db.NewSelect().Model(&model).Where("ins.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Institution{}, fmt.Errorf("find institution by id: %w", apperr.ErrNotFound)
		}
		return domain.Institution{}, fmt.Errorf("find institution by id: %w", err)
	}
	return toInstitutionDomain(model), nil
}

var institutionSortColumns = map[string]string{
	"name":       "LOWER(ins.name)",
	"created_at": "ins.created_at",
}

var institutionFilterColumns = map[string]string{
	"name": "LOWER(ins.name)",
}

// List returns one page of institutions in the requested order.
func (r *InstitutionRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Institution, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*institutionModel)(nil)), filters, institutionFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count institutions: %w", err)
	}
	var models []institutionModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, institutionFilterColumns).
		OrderExpr(database.OrderBy(sorts, institutionSortColumns, "ins.created_at ASC, ins.name ASC", "ins.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list institutions: %w", err)
	}
	institutions := make([]domain.Institution, 0, len(models))
	for _, model := range models {
		institutions = append(institutions, toInstitutionDomain(model))
	}
	return institutions, int(total), nil
}

// Update changes the mutable metadata and neighborhood of an institution.
func (r *InstitutionRepository) Update(ctx context.Context, id, neighborhoodID, name, description string, at time.Time) (domain.Institution, error) {
	if _, err := r.db.NewUpdate().
		Model((*institutionModel)(nil)).
		Set("neighborhood_id = ?", neighborhoodID).
		Set("name = ?", name).
		Set("description = ?", description).
		Set("updated_at = ?", at.UTC()).
		Where("ins.id = ?", id).
		Exec(ctx); err != nil {
		return domain.Institution{}, fmt.Errorf("update institution: %w", err)
	}
	return r.ByID(ctx, id)
}

// Deactivate marks an institution inactive, preserving the row. Its teams stay
// as they are; deactivating an inactive institution is a no-op that returns
// the stored row.
func (r *InstitutionRepository) Deactivate(ctx context.Context, id string, at time.Time) (domain.Institution, error) {
	if _, err := r.db.NewUpdate().
		Model((*institutionModel)(nil)).
		Set("active = ?", false).
		Set("updated_at = ?", at.UTC()).
		Where("ins.id = ?", id).
		Where("ins.active = ?", true).
		Exec(ctx); err != nil {
		return domain.Institution{}, fmt.Errorf("deactivate institution: %w", err)
	}
	institution, err := r.ByID(ctx, id)
	if err != nil {
		return domain.Institution{}, err
	}
	if institution.Active {
		return domain.Institution{}, fmt.Errorf("deactivate institution: %w", apperr.ErrConflict)
	}
	return institution, nil
}

// Reactivate marks an institution active, preserving the row. Reactivating an
// active institution is a no-op that returns the stored row.
func (r *InstitutionRepository) Reactivate(ctx context.Context, id string, at time.Time) (domain.Institution, error) {
	if _, err := r.db.NewUpdate().
		Model((*institutionModel)(nil)).
		Set("active = ?", true).
		Set("updated_at = ?", at.UTC()).
		Where("ins.id = ?", id).
		Where("ins.active = ?", false).
		Exec(ctx); err != nil {
		return domain.Institution{}, fmt.Errorf("reactivate institution: %w", err)
	}
	return r.ByID(ctx, id)
}

// TeamRepository stores teams in the Bun database.
type TeamRepository struct {
	db bun.IDB
}

// NewTeamRepository returns the team repository.
func NewTeamRepository(db *bun.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

// Create inserts a new team. A duplicate name within an institution becomes
// apperr.ErrConflict.
func (r *TeamRepository) Create(ctx context.Context, team domain.Team) error {
	model := toTeamModel(team)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if sqlite.IsConstraintViolation(err) {
			return fmt.Errorf("create team: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create team: %w", err)
	}
	return nil
}

// ByID returns the team with the given id.
func (r *TeamRepository) ByID(ctx context.Context, id string) (domain.Team, error) {
	var model teamModel
	if err := r.db.NewSelect().Model(&model).Where("tea.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Team{}, fmt.Errorf("find team by id: %w", apperr.ErrNotFound)
		}
		return domain.Team{}, fmt.Errorf("find team by id: %w", err)
	}
	return toTeamDomain(model), nil
}

var teamSortColumns = map[string]string{
	"name":       "LOWER(tea.name)",
	"created_at": "tea.created_at",
}

var teamFilterColumns = map[string]string{
	"name": "LOWER(tea.name)",
}

// ListByInstitution returns one page of the teams of one institution. An
// unknown parent is apperr.ErrNotFound; the count is the number of teams
// before paging.
func (r *TeamRepository) ListByInstitution(ctx context.Context, institutionID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Team, int, error) {
	var parent string
	if err := r.db.NewSelect().Model((*institutionModel)(nil)).
		Column("ins.id").
		Where("ins.id = ?", institutionID).
		Scan(ctx, &parent); err != nil {
		if database.IsNotFound(err) {
			return nil, 0, fmt.Errorf("list teams: %w", apperr.ErrNotFound)
		}
		return nil, 0, fmt.Errorf("find institution: %w", err)
	}

	total, err := applyFilters(
		r.db.NewSelect().Model((*teamModel)(nil)).Where("tea.institution_id = ?", institutionID),
		filters, teamFilterColumns,
	).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count teams: %w", err)
	}
	var models []teamModel
	if err := applyFilters(
		r.db.NewSelect().Model(&models).Where("tea.institution_id = ?", institutionID),
		filters, teamFilterColumns,
	).
		OrderExpr(database.OrderBy(sorts, teamSortColumns, "tea.created_at ASC, tea.name ASC", "tea.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list teams: %w", err)
	}
	teams := make([]domain.Team, 0, len(models))
	for _, model := range models {
		teams = append(teams, toTeamDomain(model))
	}
	return teams, int(total), nil
}

// Update changes the mutable metadata of a team. The owning institution never
// changes.
func (r *TeamRepository) Update(ctx context.Context, id, name, description string, at time.Time) (domain.Team, error) {
	if _, err := r.db.NewUpdate().
		Model((*teamModel)(nil)).
		Set("name = ?", name).
		Set("description = ?", description).
		Set("updated_at = ?", at.UTC()).
		Where("tea.id = ?", id).
		Exec(ctx); err != nil {
		if sqlite.IsConstraintViolation(err) {
			return domain.Team{}, fmt.Errorf("update team: %w", apperr.ErrConflict)
		}
		return domain.Team{}, fmt.Errorf("update team: %w", err)
	}
	return r.ByID(ctx, id)
}

var teamSummarySortColumns = map[string]string{
	"name":       "LOWER(tea.name)",
	"created_at": "tea.created_at",
	"roster":     "athletes_count",
}

// ListSummaries returns one page of teams across institutions, with the owning
// institution's name and the current roster size. Filters match name,
// institution_id and active; name is a case-insensitive contains match.
func (r *TeamRepository) ListSummaries(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.TeamSummary, int, error) {
	base := func() *bun.SelectQuery {
		return r.db.NewSelect().
			Model((*teamSummaryModel)(nil)).
			ColumnExpr("tea.*").
			ColumnExpr("ins.name AS institution_name").
			ColumnExpr(`(SELECT COUNT(*) FROM team_athletes AS ta WHERE ta.team_id = tea.id) AS athletes_count`).
			Join("JOIN institutions AS ins ON ins.id = tea.institution_id")
	}
	total, err := applyTeamSummaryFilters(base(), filters).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count teams: %w", err)
	}
	var models []teamSummaryModel
	if err := applyTeamSummaryFilters(base().Model(&models), filters).
		OrderExpr(database.OrderBy(sorts, teamSummarySortColumns, "LOWER(tea.name) ASC", "tea.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list teams: %w", err)
	}
	teams := make([]domain.TeamSummary, 0, len(models))
	for _, model := range models {
		teams = append(teams, toTeamSummaryDomain(model))
	}
	return teams, int(total), nil
}

// applyTeamSummaryFilters applies equality to institution_id and active and a
// contains match to name. Unknown fields are ignored because ParseList rejects
// them before this point.
func applyTeamSummaryFilters(q *bun.SelectQuery, filters []query.Filter) *bun.SelectQuery {
	for _, filter := range filters {
		switch filter.Field {
		case "name":
			q = q.Where("LOWER(tea.name) LIKE ?"+database.LikeEscape, database.LikeContains(filter.Value))
		case "institution_id":
			q = q.Where("tea.institution_id = ?", filter.Value)
		case "active":
			if value, err := strconv.ParseBool(filter.Value); err == nil {
				q = q.Where("tea.active = ?", value)
			}
		case "has_roster":
			expression := `EXISTS (SELECT 1 FROM team_athletes AS ta WHERE ta.team_id = tea.id)`
			if filter.Value == "false" || filter.Value == "no" {
				q = q.Where("NOT " + expression)
			} else if filter.Value == "true" || filter.Value == "yes" {
				q = q.Where(expression)
			}
		}
	}
	return q
}

// Deactivate marks a team inactive, preserving the row. Deactivating an
// inactive team is a no-op that returns the stored row.
func (r *TeamRepository) Deactivate(ctx context.Context, id string, at time.Time) (domain.Team, error) {
	if _, err := r.db.NewUpdate().
		Model((*teamModel)(nil)).
		Set("active = ?", false).
		Set("updated_at = ?", at.UTC()).
		Where("tea.id = ?", id).
		Where("tea.active = ?", true).
		Exec(ctx); err != nil {
		return domain.Team{}, fmt.Errorf("deactivate team: %w", err)
	}
	return r.ByID(ctx, id)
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

// SetCrest records that a new crest object was confirmed for the team.
func (r *TeamRepository) SetCrest(ctx context.Context, id string, at time.Time) (domain.Team, error) {
	if _, err := r.db.NewUpdate().
		Model((*teamModel)(nil)).
		Set("crest_updated_at = ?", at.UTC()).
		Set("updated_at = ?", at.UTC()).
		Where("tea.id = ?", id).
		Exec(ctx); err != nil {
		return domain.Team{}, fmt.Errorf("set team crest: %w", err)
	}
	return r.ByID(ctx, id)
}
