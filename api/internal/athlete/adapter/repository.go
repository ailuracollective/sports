package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/athlete/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// AthleteRepository stores athletes in the Bun database.
type AthleteRepository struct {
	db bun.IDB
}

// NewAthleteRepository returns the athlete repository.
func NewAthleteRepository(db *bun.DB) *AthleteRepository {
	return &AthleteRepository{db: db}
}

// Create inserts a new athlete. A duplicate document number becomes
// apperr.ErrConflict.
func (r *AthleteRepository) Create(ctx context.Context, athlete domain.Athlete) error {
	model := toAthleteModel(athlete)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if sqlite.IsConstraintViolation(err) {
			return fmt.Errorf("create athlete: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create athlete: %w", err)
	}
	return nil
}

// ByID returns the athlete with the given id.
func (r *AthleteRepository) ByID(ctx context.Context, id string) (domain.Athlete, error) {
	var model athleteModel
	if err := r.db.NewSelect().Model(&model).Where("ath.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Athlete{}, fmt.Errorf("find athlete by id: %w", apperr.ErrNotFound)
		}
		return domain.Athlete{}, fmt.Errorf("find athlete by id: %w", err)
	}
	return toAthleteDomain(model), nil
}

// ByDocumentNumber returns the athlete with the given document number.
func (r *AthleteRepository) ByDocumentNumber(ctx context.Context, documentNumber string) (domain.Athlete, error) {
	var model athleteModel
	if err := r.db.NewSelect().Model(&model).Where("ath.document_number = ?", documentNumber).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Athlete{}, fmt.Errorf("find athlete by document number: %w", apperr.ErrNotFound)
		}
		return domain.Athlete{}, fmt.Errorf("find athlete by document number: %w", err)
	}
	return toAthleteDomain(model), nil
}

var athleteSortColumns = map[string]string{
	"name":            "CASE WHEN ath.first_name = '' AND ath.last_name = '' THEN 1 ELSE 0 END, LOWER(ath.first_name || ' ' || ath.last_name)",
	"first_name":      "LOWER(ath.first_name)",
	"last_name":       "LOWER(ath.last_name)",
	"document_number": "ath.document_number",
	"birth_date":      "ath.birth_date",
	"created_at":      "ath.created_at",
}

var athleteFilterColumns = map[string]string{
	"name":            "LOWER(ath.first_name || ' ' || ath.last_name)",
	"first_name":      "LOWER(ath.first_name)",
	"last_name":       "LOWER(ath.last_name)",
	"document_number": "ath.document_number",
}

// List returns one page of athletes in the requested order.
func (r *AthleteRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Athlete, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*athleteModel)(nil)), filters, athleteFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count athletes: %w", err)
	}
	var models []athleteModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, athleteFilterColumns).
		OrderExpr(database.OrderBy(sorts, athleteSortColumns, "ath.created_at ASC, LOWER(ath.first_name || ' ' || ath.last_name) ASC", "ath.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list athletes: %w", err)
	}
	athletes := make([]domain.Athlete, 0, len(models))
	for _, model := range models {
		athletes = append(athletes, toAthleteDomain(model))
	}
	return athletes, int(total), nil
}

// Update changes the mutable metadata of an athlete.
func (r *AthleteRepository) Update(ctx context.Context, id, firstName, lastName, documentNumber string, foreigner bool, birthDate string, at time.Time) (domain.Athlete, error) {
	if _, err := r.db.NewUpdate().
		Model((*athleteModel)(nil)).
		Set("first_name = ?", firstName).
		Set("last_name = ?", lastName).
		Set("document_number = ?", documentNumber).
		Set("foreigner = ?", foreigner).
		Set("birth_date = ?", birthDate).
		Set("updated_at = ?", at.UTC()).
		Where("ath.id = ?", id).
		Exec(ctx); err != nil {
		if sqlite.IsConstraintViolation(err) {
			return domain.Athlete{}, fmt.Errorf("update athlete: %w", apperr.ErrConflict)
		}
		return domain.Athlete{}, fmt.Errorf("update athlete: %w", err)
	}
	return r.ByID(ctx, id)
}

// ListSummaries returns one page of athletes with the names of their current
// institution and team. The current institution is the open affiliation; the
// current team is the most recent roster entry. Filters match name,
// document_number, a free-text search over both, institution_id, team_id and
// affiliation (active or none).
//
// shortcut: correlated subqueries keep this read model simple and correct at
// the current catalog size; move to a joined aggregate when athletes outgrow a
// few thousand rows.
func (r *AthleteRepository) ListSummaries(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.AthleteSummary, int, error) {
	base := func() *bun.SelectQuery {
		return r.db.NewSelect().
			Model((*athleteSummaryModel)(nil)).
			ColumnExpr("ath.*").
			ColumnExpr(`COALESCE((SELECT aff.institution_id FROM athlete_affiliations AS aff WHERE aff.athlete_id = ath.id AND aff.end_date IS NULL ORDER BY aff.start_date DESC, aff.id ASC LIMIT 1), '') AS institution_id`).
			ColumnExpr(`COALESCE((SELECT ins.name FROM athlete_affiliations AS aff JOIN institutions AS ins ON ins.id = aff.institution_id WHERE aff.athlete_id = ath.id AND aff.end_date IS NULL ORDER BY aff.start_date DESC, aff.id ASC LIMIT 1), '') AS institution_name`).
			ColumnExpr(`COALESCE((SELECT ta.team_id FROM team_athletes AS ta WHERE ta.athlete_id = ath.id ORDER BY ta.created_at DESC, ta.team_id ASC LIMIT 1), '') AS team_id`).
			ColumnExpr(`COALESCE((SELECT tea.name FROM team_athletes AS ta JOIN teams AS tea ON tea.id = ta.team_id WHERE ta.athlete_id = ath.id ORDER BY ta.created_at DESC, ta.team_id ASC LIMIT 1), '') AS team_name`)
	}
	total, err := applyAthleteSummaryFilters(base(), filters).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count athletes: %w", err)
	}
	var models []athleteSummaryModel
	if err := applyAthleteSummaryFilters(base().Model(&models), filters).
		OrderExpr(database.OrderBy(sorts, athleteSortColumns, "ath.created_at ASC, LOWER(ath.first_name || ' ' || ath.last_name) ASC", "ath.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list athletes: %w", err)
	}
	athletes := make([]domain.AthleteSummary, 0, len(models))
	for _, model := range models {
		athletes = append(athletes, toAthleteSummaryDomain(model))
	}
	return athletes, int(total), nil
}

// applyAthleteSummaryFilters applies the text, identity and affiliation filters
// of the global athlete list. Unknown fields are ignored because ParseList
// rejects them before this point.
func applyAthleteSummaryFilters(q *bun.SelectQuery, filters []query.Filter) *bun.SelectQuery {
	for _, filter := range filters {
		switch filter.Field {
		case "name":
			q = q.Where("LOWER(ath.first_name || ' ' || ath.last_name) LIKE ?"+database.LikeEscape, database.LikeContains(filter.Value))
		case "first_name":
			q = q.Where("LOWER(ath.first_name) LIKE ?"+database.LikeEscape, database.LikeContains(filter.Value))
		case "last_name":
			q = q.Where("LOWER(ath.last_name) LIKE ?"+database.LikeEscape, database.LikeContains(filter.Value))
		case "document_number":
			q = q.Where("ath.document_number LIKE ?"+database.LikeEscape, database.LikeContains(filter.Value))
		case "search":
			term := database.LikeContains(filter.Value)
			q = q.Where("(LOWER(ath.first_name || ' ' || ath.last_name) LIKE ?"+database.LikeEscape+" OR ath.document_number LIKE ?"+database.LikeEscape+")", term, term)
		case "institution_id":
			q = q.Where(`EXISTS (SELECT 1 FROM athlete_affiliations AS aff WHERE aff.athlete_id = ath.id AND aff.end_date IS NULL AND aff.institution_id = ?)`, filter.Value)
		case "team_id":
			q = q.Where(`EXISTS (SELECT 1 FROM team_athletes AS ta WHERE ta.athlete_id = ath.id AND ta.team_id = ?)`, filter.Value)
		case "affiliation":
			if filter.Value == "active" {
				q = q.Where(`EXISTS (SELECT 1 FROM athlete_affiliations AS aff WHERE aff.athlete_id = ath.id AND aff.end_date IS NULL)`)
			} else if filter.Value == "none" {
				q = q.Where(`NOT EXISTS (SELECT 1 FROM athlete_affiliations AS aff WHERE aff.athlete_id = ath.id AND aff.end_date IS NULL)`)
			}
		}
	}
	return q
}

// AffiliationRepository stores affiliation periods in the Bun database.
type AffiliationRepository struct {
	db *bun.DB
}

// NewAffiliationRepository returns the affiliation repository.
func NewAffiliationRepository(db *bun.DB) *AffiliationRepository {
	return &AffiliationRepository{db: db}
}

// Assign closes the athlete's open period the day before the new start and
// inserts the new open period in one transaction. A start date that overlaps
// existing history, or that races another open period, is
// apperr.ErrConflict.
//
// shortcut: SQLite cannot express a period-exclusion constraint, so overlap
// with closed history is checked in this transaction; the partial unique index
// only guarantees one open period. Revisit on a server database with range
// constraints.
func (r *AffiliationRepository) Assign(ctx context.Context, affiliation domain.Affiliation) error {
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var open affiliationModel
		err := tx.NewSelect().Model(&open).
			Where("aff.athlete_id = ?", affiliation.AthleteID).
			Where("aff.end_date IS NULL").
			OrderExpr("aff.start_date DESC, aff.id ASC").
			Limit(1).
			Scan(ctx)
		switch {
		case err == nil:
			if affiliation.StartDate <= open.StartDate {
				return fmt.Errorf("affiliation start %s is not after %s: %w", affiliation.StartDate, open.StartDate, apperr.ErrConflict)
			}
			endDate, err := domain.PreviousDay(affiliation.StartDate)
			if err != nil {
				return fmt.Errorf("close open affiliation: %w", err)
			}
			if _, err := tx.NewUpdate().
				Model((*affiliationModel)(nil)).
				Set("end_date = ?", endDate).
				Set("updated_at = ?", affiliation.CreatedAt.UTC()).
				Where("aff.id = ?", open.ID).
				Where("aff.end_date IS NULL").
				Exec(ctx); err != nil {
				return fmt.Errorf("close open affiliation: %w", err)
			}
		case !database.IsNotFound(err):
			return fmt.Errorf("find open affiliation: %w", err)
		}

		overlaps, err := tx.NewSelect().Model((*affiliationModel)(nil)).
			Where("aff.athlete_id = ?", affiliation.AthleteID).
			Where("aff.start_date <= ?", affiliation.StartDate).
			Where("(aff.end_date IS NULL OR aff.end_date >= ?)", affiliation.StartDate).
			Count(ctx)
		if err != nil {
			return fmt.Errorf("check affiliation overlap: %w", err)
		}
		if overlaps > 0 {
			return fmt.Errorf("affiliation overlaps history: %w", apperr.ErrConflict)
		}

		model := toAffiliationModel(affiliation)
		if _, err := tx.NewInsert().Model(&model).Exec(ctx); err != nil {
			if sqlite.IsConstraintViolation(err) {
				return fmt.Errorf("assign affiliation: %w", apperr.ErrConflict)
			}
			return fmt.Errorf("assign affiliation: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

// ByID returns one affiliation period of one athlete.
func (r *AffiliationRepository) ByID(ctx context.Context, athleteID, id string) (domain.Affiliation, error) {
	var model affiliationModel
	if err := r.db.NewSelect().Model(&model).
		Where("aff.athlete_id = ?", athleteID).
		Where("aff.id = ?", id).
		Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Affiliation{}, fmt.Errorf("find affiliation by id: %w", apperr.ErrNotFound)
		}
		return domain.Affiliation{}, fmt.Errorf("find affiliation by id: %w", err)
	}
	return toAffiliationDomain(model), nil
}

var affiliationSortColumns = map[string]string{
	"start_date": "aff.start_date",
	"created_at": "aff.created_at",
}

// ListByAthlete returns one page of the periods of one athlete in sort order.
func (r *AffiliationRepository) ListByAthlete(ctx context.Context, athleteID string, page query.Page, sorts []query.Sort) ([]domain.Affiliation, int, error) {
	total, err := r.db.NewSelect().Model((*affiliationModel)(nil)).
		Where("aff.athlete_id = ?", athleteID).
		Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count affiliations: %w", err)
	}
	var models []affiliationModel
	if err := r.db.NewSelect().Model(&models).
		Where("aff.athlete_id = ?", athleteID).
		OrderExpr(database.OrderBy(sorts, affiliationSortColumns, "aff.start_date ASC, aff.created_at ASC", "aff.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list affiliations: %w", err)
	}
	affiliations := make([]domain.Affiliation, 0, len(models))
	for _, model := range models {
		affiliations = append(affiliations, toAffiliationDomain(model))
	}
	return affiliations, int(total), nil
}

// End closes an open period at endDate. An unknown or already closed period
// is apperr.ErrNotFound or apperr.ErrConflict.
func (r *AffiliationRepository) End(ctx context.Context, athleteID, id, endDate string, at time.Time) (domain.Affiliation, error) {
	result, err := r.db.NewUpdate().
		Model((*affiliationModel)(nil)).
		Set("end_date = ?", endDate).
		Set("updated_at = ?", at.UTC()).
		Where("aff.athlete_id = ?", athleteID).
		Where("aff.id = ?", id).
		Where("aff.end_date IS NULL").
		Where("aff.start_date <= ?", endDate).
		Exec(ctx)
	if err != nil {
		return domain.Affiliation{}, fmt.Errorf("end affiliation: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return domain.Affiliation{}, fmt.Errorf("end affiliation: %w", err)
	}
	if affected == 0 {
		if _, err := r.ByID(ctx, athleteID, id); err != nil {
			return domain.Affiliation{}, err
		}
		return domain.Affiliation{}, fmt.Errorf("affiliation is closed or ends before its start: %w", apperr.ErrConflict)
	}
	return r.ByID(ctx, athleteID, id)
}

// InstitutionCatalog resolves institution lifecycle state for the athlete
// slice without importing another feature's internals.
type InstitutionCatalog struct {
	db bun.IDB
}

// NewInstitutionCatalog returns the institution catalog.
func NewInstitutionCatalog(db *bun.DB) *InstitutionCatalog {
	return &InstitutionCatalog{db: db}
}

// ActiveInstitution reports apperr.ErrNotFound for an unknown institution and
// apperr.ErrConflict for a retired one.
func (c *InstitutionCatalog) ActiveInstitution(ctx context.Context, id string) error {
	var model institutionModel
	if err := c.db.NewSelect().Model(&model).Column("ins.id", "ins.active").Where("ins.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return fmt.Errorf("find institution: %w", apperr.ErrNotFound)
		}
		return fmt.Errorf("find institution: %w", err)
	}
	if !model.Active {
		return fmt.Errorf("institution is inactive: %w", apperr.ErrConflict)
	}
	return nil
}

// TeamCatalog resolves the institution that owns a team. It is satisfied by
// this slice's adapter; the athlete slice never imports another feature's
// internals. Unknown is apperr.ErrNotFound; retired is apperr.ErrConflict.
type TeamCatalog struct {
	db bun.IDB
}

// NewTeamCatalog returns the team catalog.
func NewTeamCatalog(db *bun.DB) *TeamCatalog {
	return &TeamCatalog{db: db}
}

// ActiveTeamInstitution returns the owning institution of an active team.
func (c *TeamCatalog) ActiveTeamInstitution(ctx context.Context, id string) (string, error) {
	var model teamModel
	if err := c.db.NewSelect().Model(&model).Column("tea.id", "tea.institution_id", "tea.active").Where("tea.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return "", fmt.Errorf("find team: %w", apperr.ErrNotFound)
		}
		return "", fmt.Errorf("find team: %w", err)
	}
	if !model.Active {
		return "", fmt.Errorf("team is inactive: %w", apperr.ErrConflict)
	}
	return model.InstitutionID, nil
}

// TeamRosterRepository stores the current roster of a team.
type TeamRosterRepository struct {
	db *bun.DB
}

// NewTeamRosterRepository returns the team roster repository.
func NewTeamRosterRepository(db *bun.DB) *TeamRosterRepository {
	return &TeamRosterRepository{db: db}
}

// Add inserts the athletes into the team roster. Adding an athlete already in
// the roster is a no-op.
func (r *TeamRosterRepository) Add(ctx context.Context, teamID string, athleteIDs []string, at time.Time) error {
	if len(athleteIDs) == 0 {
		return nil
	}
	models := make([]teamAthleteModel, 0, len(athleteIDs))
	for _, athleteID := range athleteIDs {
		models = append(models, teamAthleteModel{TeamID: teamID, AthleteID: athleteID, CreatedAt: at.UTC()})
	}
	if _, err := r.db.NewInsert().Model(&models).On("CONFLICT DO NOTHING").Exec(ctx); err != nil {
		return fmt.Errorf("add team roster: %w", err)
	}
	return nil
}

var rosterSortColumns = map[string]string{
	"name":            "CASE WHEN ath.first_name = '' AND ath.last_name = '' THEN 1 ELSE 0 END, LOWER(ath.first_name || ' ' || ath.last_name)",
	"document_number": "ath.document_number",
	"birth_date":      "ath.birth_date",
	"created_at":      "ath.created_at",
}

// ListByTeam returns one page of the current roster of one team. An unknown
// team is apperr.ErrNotFound; the count is the number of athletes before
// paging.
func (r *TeamRosterRepository) ListByTeam(ctx context.Context, teamID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Athlete, int, error) {
	var found string
	if err := r.db.NewSelect().Model((*teamModel)(nil)).
		Column("tea.id").
		Where("tea.id = ?", teamID).
		Scan(ctx, &found); err != nil {
		if database.IsNotFound(err) {
			return nil, 0, fmt.Errorf("list team roster: %w", apperr.ErrNotFound)
		}
		return nil, 0, fmt.Errorf("find team: %w", err)
	}

	total, err := applyFilters(
		r.db.NewSelect().Model((*athleteModel)(nil)).
			Join("JOIN team_athletes AS ta ON ta.athlete_id = ath.id").
			Where("ta.team_id = ?", teamID),
		filters, athleteFilterColumns,
	).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count team roster: %w", err)
	}

	var models []athleteModel
	if err := applyFilters(
		r.db.NewSelect().Model(&models).
			Join("JOIN team_athletes AS ta ON ta.athlete_id = ath.id").
			Where("ta.team_id = ?", teamID),
		filters, athleteFilterColumns,
	).
		OrderExpr(database.OrderBy(sorts, rosterSortColumns, "LOWER(ath.first_name || ' ' || ath.last_name) ASC", "ath.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list team roster: %w", err)
	}
	athletes := make([]domain.Athlete, 0, len(models))
	for _, model := range models {
		athletes = append(athletes, toAthleteDomain(model))
	}
	return athletes, int(total), nil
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

// SetPhoto records that a new photo object was confirmed for the athlete.
func (r *AthleteRepository) SetPhoto(ctx context.Context, id string, at time.Time) (domain.Athlete, error) {
	if _, err := r.db.NewUpdate().
		Model((*athleteModel)(nil)).
		Set("photo_updated_at = ?", at.UTC()).
		Set("updated_at = ?", at.UTC()).
		Where("ath.id = ?", id).
		Exec(ctx); err != nil {
		return domain.Athlete{}, fmt.Errorf("set athlete photo: %w", err)
	}
	return r.ByID(ctx, id)
}
