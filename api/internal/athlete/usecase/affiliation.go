package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/athlete/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// AssignAffiliation opens a new institutional period for an athlete and closes
// the previous open period the day before it.
type AssignAffiliation struct {
	athletes     AthleteRepository
	institutions InstitutionCatalog
	affiliations AffiliationRepository
	now          func() time.Time
}

// NewAssignAffiliation wires the assign-affiliation use case.
func NewAssignAffiliation(athletes AthleteRepository, institutions InstitutionCatalog, affiliations AffiliationRepository) *AssignAffiliation {
	return &AssignAffiliation{athletes: athletes, institutions: institutions, affiliations: affiliations, now: time.Now}
}

// Execute validates and stores a new open period. The athlete and the
// institution must exist, and the institution must be active. A start date
// that overlaps history is apperr.ErrConflict.
func (a *AssignAffiliation) Execute(ctx context.Context, athleteID, clientID, institutionID, startDate string) (domain.Affiliation, error) {
	athleteID = domain.NormalizeText(athleteID)
	institutionID = domain.NormalizeText(institutionID)
	startDate = domain.NormalizeText(startDate)
	if _, err := a.athletes.ByID(ctx, athleteID); err != nil {
		return domain.Affiliation{}, err
	}
	if err := domain.ValidateAffiliationAssignment(institutionID, startDate); err != nil {
		return domain.Affiliation{}, err
	}
	if err := a.institutions.ActiveInstitution(ctx, institutionID); err != nil {
		return domain.Affiliation{}, err
	}
	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := a.now().UTC()
	affiliation := domain.Affiliation{
		ID:            clientID,
		AthleteID:     athleteID,
		InstitutionID: institutionID,
		StartDate:     startDate,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := a.affiliations.Assign(ctx, affiliation); err != nil {
		return domain.Affiliation{}, err
	}
	return affiliation, nil
}

// ListAffiliations loads every institutional period of one athlete.
type ListAffiliations struct {
	athletes     AthleteRepository
	affiliations AffiliationRepository
}

// NewListAffiliations wires the list-affiliations use case.
func NewListAffiliations(athletes AthleteRepository, affiliations AffiliationRepository) *ListAffiliations {
	return &ListAffiliations{athletes: athletes, affiliations: affiliations}
}

// Execute returns one page of the athlete's periods, oldest first. An unknown
// athlete is apperr.ErrNotFound rather than an empty list.
func (l *ListAffiliations) Execute(ctx context.Context, athleteID string, page query.Page, sorts []query.Sort) ([]domain.Affiliation, int, error) {
	if _, err := l.athletes.ByID(ctx, athleteID); err != nil {
		return nil, 0, err
	}
	return l.affiliations.ListByAthlete(ctx, athleteID, page, sorts)
}

// EndAffiliation closes the athlete's open institutional period.
type EndAffiliation struct {
	affiliations AffiliationRepository
	now          func() time.Time
}

// NewEndAffiliation wires the end-affiliation use case.
func NewEndAffiliation(affiliations AffiliationRepository) *EndAffiliation {
	return &EndAffiliation{affiliations: affiliations, now: time.Now}
}

// Execute closes an open period at endDate. The period must belong to the
// athlete and be open; otherwise it is apperr.ErrNotFound or
// apperr.ErrConflict.
func (e *EndAffiliation) Execute(ctx context.Context, athleteID, affiliationID, endDate string) (domain.Affiliation, error) {
	athleteID = domain.NormalizeText(athleteID)
	affiliationID = domain.NormalizeText(affiliationID)
	endDate = domain.NormalizeText(endDate)
	current, err := e.affiliations.ByID(ctx, athleteID, affiliationID)
	if err != nil {
		return domain.Affiliation{}, err
	}
	if current.EndDate != nil {
		return domain.Affiliation{}, fmt.Errorf("affiliation is already closed: %w", apperr.ErrConflict)
	}
	if err := domain.ValidateAffiliationEnd(current.StartDate, endDate); err != nil {
		return domain.Affiliation{}, err
	}
	return e.affiliations.End(ctx, athleteID, affiliationID, endDate, e.now().UTC())
}
