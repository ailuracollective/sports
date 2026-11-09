package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// GetRuleset loads one regulation identity by id.
type GetRuleset struct {
	rulesets RulesetRepository
}

// NewGetRuleset wires the get-ruleset use case.
func NewGetRuleset(rulesets RulesetRepository) *GetRuleset {
	return &GetRuleset{rulesets: rulesets}
}

// Execute returns the ruleset with the given id, or apperr.ErrNotFound.
func (g *GetRuleset) Execute(ctx context.Context, id string) (domain.Ruleset, error) {
	return g.rulesets.ByID(ctx, id)
}

// ListTransitions loads the lifecycle audit of one revision, oldest first.
type ListTransitions struct {
	versions VersionRepository
}

// NewListTransitions wires the list-transitions use case.
func NewListTransitions(versions VersionRepository) *ListTransitions {
	return &ListTransitions{versions: versions}
}

// Execute returns the audit records of the revision. An unknown id is
// apperr.ErrNotFound instead of an empty list.
func (l *ListTransitions) Execute(ctx context.Context, versionID string) ([]domain.TransitionRecord, error) {
	if _, err := l.versions.ByID(ctx, versionID); err != nil {
		return nil, err
	}
	return l.versions.Transitions(ctx, versionID)
}
