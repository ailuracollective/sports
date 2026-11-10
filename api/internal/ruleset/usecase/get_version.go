package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/platform/query"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// GetVersion loads one revision by id, draft or historical.
type GetVersion struct {
	versions VersionRepository
}

// NewGetVersion wires the get-version use case.
func NewGetVersion(versions VersionRepository) *GetVersion {
	return &GetVersion{versions: versions}
}

// Execute returns the revision with the given id, or apperr.ErrNotFound.
func (g *GetVersion) Execute(ctx context.Context, id string) (domain.Version, error) {
	return g.versions.ByID(ctx, id)
}

// GetRevision loads one revision by its ruleset and revision number.
type GetRevision struct {
	versions VersionRepository
}

// NewGetRevision wires the get-revision use case.
func NewGetRevision(versions VersionRepository) *GetRevision {
	return &GetRevision{versions: versions}
}

// Execute returns the numbered revision, or apperr.ErrNotFound.
func (g *GetRevision) Execute(ctx context.Context, rulesetID string, revision int) (domain.Version, error) {
	return g.versions.ByRevision(ctx, rulesetID, revision)
}

// ListVersions loads the full history of one ruleset, oldest first.
type ListVersions struct {
	rulesets RulesetRepository
	versions VersionRepository
}

// NewListVersions wires the list-versions use case.
func NewListVersions(rulesets RulesetRepository, versions VersionRepository) *ListVersions {
	return &ListVersions{rulesets: rulesets, versions: versions}
}

// Execute returns one page of revisions in the requested order. An unknown
// ruleset is apperr.ErrNotFound instead of an empty page.
func (l *ListVersions) Execute(ctx context.Context, rulesetID string, page query.Page, sorts []query.Sort) ([]domain.Version, int, error) {
	if _, err := l.rulesets.ByID(ctx, rulesetID); err != nil {
		return nil, 0, err
	}
	return l.versions.List(ctx, rulesetID, page, sorts)
}
