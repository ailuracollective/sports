// Package adapter implements the competition HTTP and persistence adapters.
package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/competition/domain"
	"github.com/ailuracollective/sports/api/internal/competition/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// SeasonRepository stores seasons.
type SeasonRepository struct {
	db bun.IDB
}

// NewSeasonRepository is part of the competition adapter.
func NewSeasonRepository(db *bun.DB) *SeasonRepository { return &SeasonRepository{db: db} }

// Create is part of the competition adapter.
func (r *SeasonRepository) Create(ctx context.Context, s domain.Season) error {
	m := toSeasonModel(s)
	if _, err := r.db.NewInsert().Model(&m).Exec(ctx); err != nil {
		return fmt.Errorf("create season: %w", err)
	}
	return nil
}

// ByID is part of the competition adapter.
func (r *SeasonRepository) ByID(ctx context.Context, id string) (domain.Season, error) {
	var m seasonModel
	if err := r.db.NewSelect().Model(&m).Where("sea.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Season{}, fmt.Errorf("find season: %w", apperr.ErrNotFound)
		}
		return domain.Season{}, fmt.Errorf("find season: %w", err)
	}
	return toSeasonDomain(m), nil
}

var seasonSortColumns = map[string]string{"name": "LOWER(sea.name)", "created_at": "sea.created_at"}
var seasonFilterColumns = map[string]string{"name": "LOWER(sea.name)"}

// List is part of the competition adapter.
func (r *SeasonRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Season, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*seasonModel)(nil)), filters, seasonFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count seasons: %w", err)
	}
	var models []seasonModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, seasonFilterColumns).
		OrderExpr(database.OrderBy(sorts, seasonSortColumns, "sea.created_at ASC, sea.name ASC", "sea.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list seasons: %w", err)
	}
	out := make([]domain.Season, 0, len(models))
	for _, m := range models {
		out = append(out, toSeasonDomain(m))
	}
	return out, int(total), nil
}

// Update is part of the competition adapter.
func (r *SeasonRepository) Update(ctx context.Context, id, name, ageReferenceDate, startDate, endDate string, juvenileMaxAge *int, at time.Time) (domain.Season, error) {
	if _, err := r.db.NewUpdate().Model((*seasonModel)(nil)).
		Set("name = ?", name).
		Set("age_reference_date = ?", ageReferenceDate).
		Set("start_date = ?", startDate).
		Set("end_date = ?", endDate).
		Set("juvenile_max_age = ?", juvenileMaxAge).
		Set("updated_at = ?", at.UTC()).
		Where("sea.id = ?", id).Exec(ctx); err != nil {
		return domain.Season{}, fmt.Errorf("update season: %w", err)
	}
	return r.ByID(ctx, id)
}

// ChampionshipRepository stores championships.
type ChampionshipRepository struct {
	db bun.IDB
}

// NewChampionshipRepository is part of the competition adapter.
func NewChampionshipRepository(db *bun.DB) *ChampionshipRepository {
	return &ChampionshipRepository{db: db}
}

// Create is part of the competition adapter.
func (r *ChampionshipRepository) Create(ctx context.Context, c domain.Championship) error {
	m := toChampionshipModel(c)
	if _, err := r.db.NewInsert().Model(&m).Exec(ctx); err != nil {
		return fmt.Errorf("create championship: %w", err)
	}
	return nil
}

// ByID is part of the competition adapter.
func (r *ChampionshipRepository) ByID(ctx context.Context, id string) (domain.Championship, error) {
	var m championshipModel
	if err := r.db.NewSelect().Model(&m).
		ColumnExpr("cha.*").
		ColumnExpr("(SELECT COUNT(*) FROM competitions AS com WHERE com.championship_id = cha.id) AS competitions_count").
		Where("cha.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Championship{}, fmt.Errorf("find championship: %w", apperr.ErrNotFound)
		}
		return domain.Championship{}, fmt.Errorf("find championship: %w", err)
	}
	return toChampionshipDomain(m), nil
}

var championshipSortColumns = map[string]string{"name": "LOWER(cha.name)", "created_at": "cha.created_at"}
var championshipFilterColumns = map[string]string{"name": "LOWER(cha.name)"}

// List is part of the competition adapter. An empty seasonID lists every
// season.
func (r *ChampionshipRepository) List(ctx context.Context, seasonID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Championship, int, error) {
	countQuery := r.db.NewSelect().Model((*championshipModel)(nil))
	if seasonID != "" {
		countQuery = countQuery.Where("cha.season_id = ?", seasonID)
	}
	total, err := applyChampionshipFilters(countQuery, filters).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count championships: %w", err)
	}
	var models []championshipModel
	dataQuery := r.db.NewSelect().Model(&models).
		ColumnExpr("cha.*").
		ColumnExpr("(SELECT COUNT(*) FROM competitions AS com WHERE com.championship_id = cha.id) AS competitions_count")
	if seasonID != "" {
		dataQuery = dataQuery.Where("cha.season_id = ?", seasonID)
	}
	if err := applyChampionshipFilters(dataQuery, filters).
		OrderExpr(database.OrderBy(sorts, championshipSortColumns, "cha.created_at DESC, cha.name ASC", "cha.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list championships: %w", err)
	}
	out := make([]domain.Championship, 0, len(models))
	for _, m := range models {
		out = append(out, toChampionshipDomain(m))
	}
	return out, int(total), nil
}

// applyChampionshipFilters applies the name contains filter and the derived
// has_competitions filter. Unknown fields are ignored because ParseList rejects
// them before this point.
func applyChampionshipFilters(q *bun.SelectQuery, filters []query.Filter) *bun.SelectQuery {
	q = applyFilters(q, filters, championshipFilterColumns)
	for _, filter := range filters {
		if filter.Field != "has_competitions" {
			continue
		}
		expression := `EXISTS (SELECT 1 FROM competitions AS com WHERE com.championship_id = cha.id)`
		if filter.Value == "false" || filter.Value == "no" {
			q = q.Where("NOT " + expression)
		} else if filter.Value == "true" || filter.Value == "yes" {
			q = q.Where(expression)
		}
	}
	return q
}

// Update is part of the competition adapter.
func (r *ChampionshipRepository) Update(ctx context.Context, id, name string, at time.Time) (domain.Championship, error) {
	if _, err := r.db.NewUpdate().Model((*championshipModel)(nil)).
		Set("name = ?", name).
		Set("updated_at = ?", at.UTC()).
		Where("cha.id = ?", id).Exec(ctx); err != nil {
		return domain.Championship{}, fmt.Errorf("update championship: %w", err)
	}
	return r.ByID(ctx, id)
}

// CompetitionRepository stores competitions.
type CompetitionRepository struct {
	db bun.IDB
}

// NewCompetitionRepository is part of the competition adapter.
func NewCompetitionRepository(db *bun.DB) *CompetitionRepository {
	return &CompetitionRepository{db: db}
}

// Create is part of the competition adapter.
func (r *CompetitionRepository) Create(ctx context.Context, c domain.Competition) error {
	m := toCompetitionModel(c)
	if _, err := r.db.NewInsert().Model(&m).Exec(ctx); err != nil {
		return fmt.Errorf("create competition: %w", err)
	}
	return nil
}

// ByID is part of the competition adapter.
func (r *CompetitionRepository) ByID(ctx context.Context, id string) (domain.Competition, error) {
	var m competitionModel
	if err := competitionSelect(r.db, &m).
		Where("com.id = ?", id).
		Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Competition{}, fmt.Errorf("find competition: %w", apperr.ErrNotFound)
		}
		return domain.Competition{}, fmt.Errorf("find competition: %w", err)
	}
	return toCompetitionDomain(m), nil
}

// competitionSelect adds the read-model labels the competition screens show.
func competitionSelect(db bun.IDB, model any) *bun.SelectQuery {
	return db.NewSelect().
		Model(model).
		ColumnExpr("com.*").
		ColumnExpr("mod.name AS modality_name").
		ColumnExpr("rs.code AS ruleset_code").
		ColumnExpr("rv.revision AS ruleset_revision").
		ColumnExpr("rv.state AS ruleset_state").
		Join("JOIN modalities AS mod ON mod.id = com.modality_id").
		Join("JOIN ruleset_versions AS rv ON rv.id = com.ruleset_version_id").
		Join("JOIN rulesets AS rs ON rs.id = rv.ruleset_id")
}

var competitionSortColumns = map[string]string{"name": "LOWER(com.name)", "created_at": "com.created_at"}
var competitionFilterColumns = map[string]string{"name": "LOWER(com.name)"}

// List is part of the competition adapter.
func (r *CompetitionRepository) List(ctx context.Context, championshipID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Competition, int, error) {
	q := r.db.NewSelect().Model((*competitionModel)(nil))
	if championshipID != "" {
		q = q.Where("com.championship_id = ?", championshipID)
	}
	total, err := applyFilters(q, filters, competitionFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count competitions: %w", err)
	}
	var models []competitionModel
	sel := competitionSelect(r.db, &models)
	if championshipID != "" {
		sel = sel.Where("com.championship_id = ?", championshipID)
	}
	if err := applyFilters(sel, filters, competitionFilterColumns).
		OrderExpr(database.OrderBy(sorts, competitionSortColumns, "com.created_at ASC, com.name ASC", "com.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list competitions: %w", err)
	}
	out := make([]domain.Competition, 0, len(models))
	for _, m := range models {
		out = append(out, toCompetitionDomain(m))
	}
	return out, int(total), nil
}

// Update is part of the competition adapter.
func (r *CompetitionRepository) Update(ctx context.Context, id, name, policy string, at time.Time) (domain.Competition, error) {
	if _, err := r.db.NewUpdate().Model((*competitionModel)(nil)).
		Set("name = ?", name).
		Set("policy = ?", policy).
		Set("updated_at = ?", at.UTC()).
		Where("com.id = ?", id).Exec(ctx); err != nil {
		return domain.Competition{}, fmt.Errorf("update competition: %w", err)
	}
	return r.ByID(ctx, id)
}

// SeasonCatalogAdapter validates season references.
type SeasonCatalogAdapter struct {
	db bun.IDB
}

// NewSeasonCatalog is part of the competition adapter.
func NewSeasonCatalog(db *bun.DB) *SeasonCatalogAdapter { return &SeasonCatalogAdapter{db: db} }

// Exists is part of the competition adapter.
func (a *SeasonCatalogAdapter) Exists(ctx context.Context, id string) (bool, error) {
	n, err := a.db.NewSelect().Model((*seasonModel)(nil)).Where("sea.id = ?", id).Count(ctx)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ModalityCatalogAdapter validates modality references.
type ModalityCatalogAdapter struct {
	db bun.IDB
}

// NewModalityCatalog is part of the competition adapter.
func NewModalityCatalog(db *bun.DB) *ModalityCatalogAdapter { return &ModalityCatalogAdapter{db: db} }

// Exists is part of the competition adapter.
func (a *ModalityCatalogAdapter) Exists(ctx context.Context, id string) (bool, error) {
	n, err := a.db.NewSelect().TableExpr("modalities AS mod").Where("mod.id = ?", id).Count(ctx)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// RulesetVersionCatalogAdapter validates pinned ruleset revisions.
type RulesetVersionCatalogAdapter struct {
	db bun.IDB
}

// NewRulesetVersionCatalog is part of the competition adapter.
func NewRulesetVersionCatalog(db *bun.DB) *RulesetVersionCatalogAdapter {
	return &RulesetVersionCatalogAdapter{db: db}
}

// Version is part of the competition adapter.
func (a *RulesetVersionCatalogAdapter) Version(ctx context.Context, id string) (string, string, error) {
	type row struct {
		State      string `bun:"state"`
		ModalityID string `bun:"modality_id"`
	}
	var r row
	err := a.db.NewSelect().
		TableExpr("ruleset_versions AS rv").
		ColumnExpr("rv.state").
		Join("JOIN rulesets AS rs ON rs.id = rv.ruleset_id").
		ColumnExpr("rs.modality_id").
		Where("rv.id = ?", id).
		Scan(ctx, &r)
	if err != nil {
		if database.IsNotFound(err) {
			return "", "", fmt.Errorf("find ruleset version: %w", apperr.ErrNotFound)
		}
		return "", "", fmt.Errorf("find ruleset version: %w", err)
	}
	return r.State, r.ModalityID, nil
}

// SeasonRepository must satisfy usecase.SeasonRepository.
var _ usecase.SeasonRepository = (*SeasonRepository)(nil)
var _ usecase.ChampionshipRepository = (*ChampionshipRepository)(nil)
var _ usecase.CompetitionRepository = (*CompetitionRepository)(nil)
var _ usecase.SeasonCatalog = (*SeasonCatalogAdapter)(nil)
var _ usecase.ModalityCatalog = (*ModalityCatalogAdapter)(nil)
var _ usecase.RulesetVersionCatalog = (*RulesetVersionCatalogAdapter)(nil)

func applyFilters(q *bun.SelectQuery, filters []query.Filter, columns map[string]string) *bun.SelectQuery {
	for _, filter := range filters {
		if column, ok := columns[filter.Field]; ok {
			q = q.Where(column+` LIKE ?`+database.LikeEscape, database.LikeContains(filter.Value))
		}
	}
	return q
}

var _ = sqlite.Open
var _ = time.Now
