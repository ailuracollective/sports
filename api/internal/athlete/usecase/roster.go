package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/athlete/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// ListTeamAthletes loads the current roster of one team.
type ListTeamAthletes struct {
	roster TeamRosterRepository
}

// NewListTeamAthletes wires the list-team-roster use case.
func NewListTeamAthletes(roster TeamRosterRepository) *ListTeamAthletes {
	return &ListTeamAthletes{roster: roster}
}

// Execute returns one page of the team's current athletes in the requested
// order. An unknown team is apperr.ErrNotFound rather than an empty list.
func (l *ListTeamAthletes) Execute(ctx context.Context, teamID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Athlete, int, error) {
	return l.roster.ListByTeam(ctx, teamID, page, sorts, filters)
}
