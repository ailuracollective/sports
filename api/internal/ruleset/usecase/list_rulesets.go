package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/platform/query"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// ListRulesets loads every regulation identity, whatever the state of its
// revisions, so an administrator can reach a ruleset without knowing its id.
type ListRulesets struct {
	rulesets RulesetRepository
}

// NewListRulesets wires the list-rulesets use case.
func NewListRulesets(rulesets RulesetRepository) *ListRulesets {
	return &ListRulesets{rulesets: rulesets}
}

// Execute returns one page of rulesets in the requested order.
func (l *ListRulesets) Execute(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Ruleset, int, error) {
	return l.rulesets.List(ctx, page, sorts, filters)
}
