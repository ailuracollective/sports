package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// RulesetRepository stores ruleset identities in the Bun database.
type RulesetRepository struct {
	db bun.IDB
}

// NewRulesetRepository returns the ruleset identity repository.
func NewRulesetRepository(db *bun.DB) *RulesetRepository {
	return &RulesetRepository{db: db}
}

// Create inserts a new ruleset. A duplicate code within the modality becomes
// apperr.ErrConflict; the same code under another modality is distinct.
func (r *RulesetRepository) Create(ctx context.Context, ruleset domain.Ruleset) error {
	model := toRulesetModel(ruleset)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if sqlite.IsConstraintViolation(err) {
			return fmt.Errorf("create ruleset: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create ruleset: %w", err)
	}
	return nil
}

// ByID returns the ruleset with the given id.
func (r *RulesetRepository) ByID(ctx context.Context, id string) (domain.Ruleset, error) {
	var model rulesetModel
	if err := r.db.NewSelect().Model(&model).Where("rs.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Ruleset{}, fmt.Errorf("find ruleset by id: %w", apperr.ErrNotFound)
		}
		return domain.Ruleset{}, fmt.Errorf("find ruleset by id: %w", err)
	}
	return toRulesetDomain(model), nil
}

// rulesetSortColumns maps the public sort fields of a ruleset list to their
// SQL expressions.
var rulesetSortColumns = map[string]string{
	"code":       "rs.code",
	"name":       "LOWER(rs.name)",
	"created_at": "rs.created_at",
}

// rulesetFilterColumns maps the public filter fields of a ruleset list to their
// SQL expressions.
var rulesetFilterColumns = map[string]string{
	"code": "LOWER(rs.code)",
	"name": "LOWER(rs.name)",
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

// List returns one page of ruleset identities in the requested order. The
// count is the number of identities before paging.
func (r *RulesetRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Ruleset, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*rulesetModel)(nil)), filters, rulesetFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count rulesets: %w", err)
	}
	var models []rulesetModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, rulesetFilterColumns).
		OrderExpr(database.OrderBy(sorts, rulesetSortColumns, "rs.created_at ASC, rs.code ASC", "rs.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list rulesets: %w", err)
	}

	rulesets := make([]domain.Ruleset, 0, len(models))
	for _, model := range models {
		rulesets = append(rulesets, toRulesetDomain(model))
	}
	return rulesets, int(total), nil
}

// VersionRepository stores revision history and drafts in the Bun database.
type VersionRepository struct {
	db bun.IDB
}

// NewVersionRepository returns the revision history repository.
func NewVersionRepository(db *bun.DB) *VersionRepository {
	return &VersionRepository{db: db}
}

// Create stores a new revision with the next revision number of its ruleset.
// The number and the capability rows are written in one transaction, so a
// failure cannot leave a revision without its parameters. With more than one
// database connection, concurrent creators can collide on the read-then-write
// of the number: a busy write or a raced duplicate becomes
// apperr.ErrConflict instead of an internal error.
func (r *VersionRepository) Create(ctx context.Context, version domain.Version) (domain.Version, error) {
	stored := domain.Version{}
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var next int
		if err := tx.NewRaw("SELECT COALESCE(MAX(revision), 0) + 1 FROM ruleset_versions WHERE ruleset_id = ?", version.RulesetID).Scan(ctx, &next); err != nil {
			return fmt.Errorf("next revision: %w", err)
		}
		version.Revision = next
		model := toVersionModel(version)
		if _, err := tx.NewInsert().Model(&model).Exec(ctx); err != nil {
			if sqlite.IsConstraintViolation(err) {
				return fmt.Errorf("create version: %w", apperr.ErrConflict)
			}
			return fmt.Errorf("create version: %w", err)
		}
		for _, value := range version.Capabilities {
			capabilityModel, err := toCapabilityModel(version.ID, value)
			if err != nil {
				return err
			}
			if _, err := tx.NewInsert().Model(&capabilityModel).Exec(ctx); err != nil {
				if sqlite.IsConstraintViolation(err) {
					return fmt.Errorf("create version parameters: %w", apperr.ErrConflict)
				}
				return fmt.Errorf("create version parameters: %w", err)
			}
		}
		loaded, err := r.load(ctx, tx, version.ID)
		if err != nil {
			return err
		}
		stored = loaded
		return nil
	})
	if err != nil {
		if sqlite.IsBusy(err) {
			return domain.Version{}, fmt.Errorf("create version: %w", apperr.ErrConflict)
		}
		return domain.Version{}, err
	}
	return stored, nil
}

// ByID returns the revision with the given id, draft or historical.
func (r *VersionRepository) ByID(ctx context.Context, id string) (domain.Version, error) {
	return r.load(ctx, r.db, id)
}

// ByRevision returns the numbered revision of a ruleset.
func (r *VersionRepository) ByRevision(ctx context.Context, rulesetID string, revision int) (domain.Version, error) {
	var model versionModel
	if err := r.db.NewSelect().Model(&model).
		Where("rv.ruleset_id = ?", rulesetID).Where("rv.revision = ?", revision).
		Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Version{}, fmt.Errorf("find ruleset revision: %w", apperr.ErrNotFound)
		}
		return domain.Version{}, fmt.Errorf("find ruleset revision: %w", err)
	}
	return r.attach(ctx, r.db, model)
}

// versionSortColumns maps the public sort fields of a version list to their
// SQL expressions.
var versionSortColumns = map[string]string{
	"revision": "rv.revision",
}

// List returns one page of the revisions of one ruleset in the requested
// order. The count is the number of revisions before paging.
func (r *VersionRepository) List(ctx context.Context, rulesetID string, page query.Page, sorts []query.Sort) ([]domain.Version, int, error) {
	total, err := r.db.NewSelect().Model((*versionModel)(nil)).
		Where("rv.ruleset_id = ?", rulesetID).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count ruleset versions: %w", err)
	}
	var models []versionModel
	if err := r.db.NewSelect().Model(&models).
		Where("rv.ruleset_id = ?", rulesetID).
		OrderExpr(database.OrderBy(sorts, versionSortColumns, "rv.revision ASC", "rv.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list ruleset versions: %w", err)
	}
	versions := make([]domain.Version, 0, len(models))
	for _, model := range models {
		version, err := r.attach(ctx, r.db, model)
		if err != nil {
			return nil, 0, err
		}
		versions = append(versions, version)
	}
	return versions, int(total), nil
}

// UpdateDraft replaces the parameters of a draft revision. The counter and
// the state are part of the UPDATE, so a stale caller or a published
// revision cannot overwrite the row: zero affected rows becomes
// apperr.ErrConflict, and a missing row stays apperr.ErrNotFound. This
// guard lives in the repository, not a database trigger, because this
// slice is the only writer of the table; a second writer must get its own
// guard. Do not add another edit path without it.
func (r *VersionRepository) UpdateDraft(ctx context.Context, id string, expectedVersion int, capabilities []domain.CapabilityValue, at time.Time) (domain.Version, error) {
	stored := domain.Version{}
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		result, err := tx.NewUpdate().Model((*versionModel)(nil)).
			Set("version = version + 1").
			Set("updated_at = ?", at.UTC()).
			Where("rv.id = ?", id).
			Where("rv.state = ?", domain.StateDraft).
			Where("rv.version = ?", expectedVersion).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update draft: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("update draft: %w", err)
		}
		if affected == 0 {
			if _, err := r.load(ctx, tx, id); err != nil {
				return err
			}
			return fmt.Errorf("update draft: %w", apperr.ErrConflict)
		}
		if _, err := tx.NewDelete().Model((*capabilityModel)(nil)).Where("rvc.ruleset_version_id = ?", id).Exec(ctx); err != nil {
			return fmt.Errorf("update draft parameters: %w", err)
		}
		for _, value := range capabilities {
			capabilityModel, err := toCapabilityModel(id, value)
			if err != nil {
				return err
			}
			if _, err := tx.NewInsert().Model(&capabilityModel).Exec(ctx); err != nil {
				if sqlite.IsConstraintViolation(err) {
					return fmt.Errorf("update draft parameters: %w", apperr.ErrConflict)
				}
				return fmt.Errorf("update draft parameters: %w", err)
			}
		}
		loaded, err := r.load(ctx, tx, id)
		if err != nil {
			return err
		}
		stored = loaded
		return nil
	})
	if err != nil {
		return domain.Version{}, err
	}
	return stored, nil
}

// Transition moves a revision from one lifecycle state to the next. The
// stored state and the counter are part of the UPDATE, so concurrent
// publication attempts cannot silently overwrite each other: zero affected
// rows becomes apperr.ErrConflict, and a missing row stays
// apperr.ErrNotFound. The audit record is appended in the same
// transaction, so a move without its actor, event and time cannot persist.
// Publishing records actor and time on the revision itself.
func (r *VersionRepository) Transition(ctx context.Context, id, from, to, event, actor string, expectedVersion int, at time.Time) (domain.Version, error) {
	stored := domain.Version{}
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		update := tx.NewUpdate().Model((*versionModel)(nil)).
			Set("state = ?", to).
			Set("version = version + 1").
			Set("updated_at = ?", at.UTC()).
			Where("rv.id = ?", id).
			Where("rv.state = ?", from).
			Where("rv.version = ?", expectedVersion)
		if to == domain.StatePublished {
			update = update.Set("published_by = ?", actor).Set("published_at = ?", at.UTC())
		}
		result, err := update.Exec(ctx)
		if err != nil {
			return fmt.Errorf("transition version: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("transition version: %w", err)
		}
		if affected == 0 {
			if _, err := r.load(ctx, tx, id); err != nil {
				return err
			}
			return fmt.Errorf("transition version: %w", apperr.ErrConflict)
		}
		audit := transitionModel{
			VersionID: id,
			FromState: from,
			ToState:   to,
			Event:     event,
			Actor:     actor,
			CreatedAt: at.UTC(),
		}
		if _, err := tx.NewInsert().Model(&audit).Exec(ctx); err != nil {
			return fmt.Errorf("record transition audit: %w", err)
		}
		loaded, err := r.load(ctx, tx, id)
		if err != nil {
			return err
		}
		stored = loaded
		return nil
	})
	if err != nil {
		if sqlite.IsBusy(err) {
			return domain.Version{}, fmt.Errorf("transition version: %w", apperr.ErrConflict)
		}
		return domain.Version{}, err
	}
	return stored, nil
}

// transitionSortColumns maps the public sort fields of a transition list to
// their SQL expressions.
var transitionSortColumns = map[string]string{
	"created_at": "rvt.id",
}

// Transitions returns one page of the audit records of one revision. The
// count is the number of records before paging.
func (r *VersionRepository) Transitions(ctx context.Context, versionID string, page query.Page, sorts []query.Sort) ([]domain.TransitionRecord, int, error) {
	total, err := r.db.NewSelect().Model((*transitionModel)(nil)).
		Where("rvt.ruleset_version_id = ?", versionID).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count transition audit: %w", err)
	}
	var rows []transitionModel
	if err := r.db.NewSelect().Model(&rows).
		Where("rvt.ruleset_version_id = ?", versionID).
		OrderExpr(database.OrderBy(sorts, transitionSortColumns, "rvt.id ASC", "rvt.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list transition audit: %w", err)
	}
	records := make([]domain.TransitionRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, domain.TransitionRecord{
			ID:        row.ID,
			VersionID: row.VersionID,
			From:      row.FromState,
			To:        row.ToState,
			Event:     row.Event,
			Actor:     row.Actor,
			At:        row.CreatedAt,
		})
	}
	return records, int(total), nil
}

// load returns one revision with its capability parameters.
func (r *VersionRepository) load(ctx context.Context, db bun.IDB, id string) (domain.Version, error) {
	var model versionModel
	if err := db.NewSelect().Model(&model).Where("rv.id = ?", id).Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return domain.Version{}, fmt.Errorf("find ruleset version by id: %w", apperr.ErrNotFound)
		}
		return domain.Version{}, fmt.Errorf("find ruleset version by id: %w", err)
	}
	return r.attach(ctx, db, model)
}

// attach decodes a revision row and its parameter snapshot, ordered by
// capability code so reads are deterministic.
func (r *VersionRepository) attach(ctx context.Context, db bun.IDB, model versionModel) (domain.Version, error) {
	version := domain.Version{
		ID:           model.ID,
		RulesetID:    model.RulesetID,
		Revision:     model.Revision,
		State:        model.State,
		Version:      model.Version,
		CreatedBy:    model.CreatedBy,
		PublishedBy:  model.PublishedBy,
		PublishedAt:  model.PublishedAt,
		CreatedAt:    model.CreatedAt,
		UpdatedAt:    model.UpdatedAt,
		Capabilities: []domain.CapabilityValue{},
	}
	var rows []capabilityModel
	if err := db.NewSelect().Model(&rows).
		Where("rvc.ruleset_version_id = ?", model.ID).
		Order("rvc.capability_code ASC").
		Scan(ctx); err != nil {
		return domain.Version{}, fmt.Errorf("load version parameters: %w", err)
	}
	for _, row := range rows {
		value, err := toCapabilityDomain(row)
		if err != nil {
			return domain.Version{}, err
		}
		version.Capabilities = append(version.Capabilities, value)
	}
	return version, nil
}

func toVersionModel(version domain.Version) versionModel {
	return versionModel{
		ID:          version.ID,
		RulesetID:   version.RulesetID,
		Revision:    version.Revision,
		State:       version.State,
		Version:     version.Version,
		CreatedBy:   version.CreatedBy,
		PublishedBy: version.PublishedBy,
		PublishedAt: version.PublishedAt,
		CreatedAt:   version.CreatedAt,
		UpdatedAt:   version.UpdatedAt,
	}
}
