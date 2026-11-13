package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/athlete/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// AthleteRepository stores athlete identities. Implementations return
// apperr.ErrNotFound when a lookup matches no row.
type AthleteRepository interface {
	Create(ctx context.Context, athlete domain.Athlete) error
	ByID(ctx context.Context, id string) (domain.Athlete, error)
	// ByDocumentNumber returns the athlete with the given document number.
	ByDocumentNumber(ctx context.Context, documentNumber string) (domain.Athlete, error)
	// List returns one page of athletes in sort order. The count is the number
	// of athletes before paging.
	List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Athlete, int, error)
	Update(ctx context.Context, id, firstName, lastName, documentNumber string, foreigner bool, birthDate string, at time.Time) (domain.Athlete, error)
	// SetPhoto records that a new photo object was confirmed for the athlete.
	SetPhoto(ctx context.Context, id string, at time.Time) (domain.Athlete, error)
}

// AffiliationRepository stores affiliation periods. Implementations return
// apperr.ErrNotFound when a lookup matches no row and apperr.ErrConflict when
// a new period would overlap an existing one or an open period would be
// closed twice.
type AffiliationRepository interface {
	// Assign closes the open period the day before the new start and inserts
	// the new open period in one transaction.
	Assign(ctx context.Context, affiliation domain.Affiliation) error
	ByID(ctx context.Context, athleteID, id string) (domain.Affiliation, error)
	// ListByAthlete returns one page of the periods of one athlete in sort
	// order. The count is the number of periods before paging.
	ListByAthlete(ctx context.Context, athleteID string, page query.Page, sorts []query.Sort) ([]domain.Affiliation, int, error)
	// End closes an open period at endDate. An unknown or already closed
	// period is apperr.ErrNotFound or apperr.ErrConflict.
	End(ctx context.Context, athleteID, id, endDate string, at time.Time) (domain.Affiliation, error)
}

// InstitutionCatalog resolves the institution an athlete joins. It is
// satisfied by this slice's adapter; the athlete slice never imports another
// feature's internals. Unknown is apperr.ErrNotFound; retired is
// apperr.ErrConflict.
type InstitutionCatalog interface {
	ActiveInstitution(ctx context.Context, id string) error
}

// TeamCatalog resolves the owning institution of a team. Unknown is
// apperr.ErrNotFound; a retired team is apperr.ErrConflict.
type TeamCatalog interface {
	ActiveTeamInstitution(ctx context.Context, id string) (string, error)
}

// TeamRosterRepository stores the current roster of a team. An unknown team
// is apperr.ErrNotFound.
type TeamRosterRepository interface {
	Add(ctx context.Context, teamID string, athleteIDs []string, at time.Time) error
	// ListByTeam returns one page of the current roster of one team in sort
	// order. The count is the number of athletes before paging.
	ListByTeam(ctx context.Context, teamID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Athlete, int, error)
}

// AthleteSummaryRepository reads athletes together with their current
// institution and team. The count is the number of athletes before paging.
type AthleteSummaryRepository interface {
	ListSummaries(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.AthleteSummary, int, error)
}
