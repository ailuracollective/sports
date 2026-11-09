package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// UpdateDraft replaces the parameters of a draft revision. expectedVersion is
// the optimistic-concurrency counter the caller last read; a stale value is
// apperr.ErrConflict, so a lost update cannot silently overwrite.
type UpdateDraft struct {
	versions VersionRepository
	catalog  capability.Catalog
	now      func() time.Time
}

// NewUpdateDraft wires the update-draft use case.
func NewUpdateDraft(versions VersionRepository, catalog capability.Catalog) *UpdateDraft {
	return &UpdateDraft{versions: versions, catalog: catalog, now: time.Now}
}

// Execute validates the new parameters and replaces the draft snapshot.
// Revisions that left draft are immutable and return apperr.ErrConflict.
func (u *UpdateDraft) Execute(ctx context.Context, id string, expectedVersion int, capabilities []domain.CapabilityValue) (domain.Version, error) {
	current, err := u.versions.ByID(ctx, id)
	if err != nil {
		return domain.Version{}, err
	}
	if !current.Editable() {
		return domain.Version{}, fmt.Errorf("update draft: revision is %s: %w", current.State, apperr.ErrConflict)
	}
	capabilities = normalizeCapabilities(capabilities)
	if err := validateAgainstCatalog(u.catalog, capabilities); err != nil {
		return domain.Version{}, err
	}
	return u.versions.UpdateDraft(ctx, id, expectedVersion, capabilities, u.now().UTC())
}
