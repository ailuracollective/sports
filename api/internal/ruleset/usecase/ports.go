package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/query"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// ModalityCatalog resolves ruleset parent references. It is satisfied by the
// discipline adapter when the routes are wired; ruleset never imports
// discipline internals. Unknown modalities are apperr.ErrNotFound; retired
// ones are apperr.ErrConflict.
type ModalityCatalog interface {
	ActiveModality(ctx context.Context, modalityID string) error
}

// RulesetRepository stores ruleset identities.
type RulesetRepository interface {
	Create(ctx context.Context, ruleset domain.Ruleset) error
	ByID(ctx context.Context, id string) (domain.Ruleset, error)
	// List returns one page of ruleset identities in sort order. The count is
	// the number of identities before paging.
	List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Ruleset, int, error)
}

// VersionRepository stores revision history and drafts. Implementations
// return apperr.ErrNotFound when a lookup matches no row and
// apperr.ErrConflict when a write races another writer or touches an
// immutable revision.
type VersionRepository interface {
	// Create assigns the next revision within the ruleset and stores the
	// version with its capability parameters in one transaction.
	Create(ctx context.Context, version domain.Version) (domain.Version, error)
	ByID(ctx context.Context, id string) (domain.Version, error)
	ByRevision(ctx context.Context, rulesetID string, revision int) (domain.Version, error)
	// List returns one page of the revisions of one ruleset in sort order.
	// The count is the number of revisions before paging.
	List(ctx context.Context, rulesetID string, page query.Page, sorts []query.Sort) ([]domain.Version, int, error)
	// UpdateDraft replaces the draft parameters when the stored state is
	// still draft and the counter still equals expectedVersion.
	UpdateDraft(ctx context.Context, id string, expectedVersion int, capabilities []domain.CapabilityValue, at time.Time) (domain.Version, error)
	// Transition moves a revision from its stored state to the next state
	// when the counter still equals expectedVersion, and appends one audit
	// record. A state or counter mismatch is apperr.ErrConflict; a missing
	// row is apperr.ErrNotFound.
	Transition(ctx context.Context, id, from, to, event, actor string, expectedVersion int, at time.Time) (domain.Version, error)
	// Transitions lists one page of the audit records of one revision, oldest
	// first. The count is the number of records before paging.
	Transitions(ctx context.Context, versionID string, page query.Page, sorts []query.Sort) ([]domain.TransitionRecord, int, error)
}
