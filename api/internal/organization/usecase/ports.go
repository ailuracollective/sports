package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/organization/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// NeighborhoodRepository stores neighborhoods. Implementations return
// apperr.ErrNotFound when a lookup matches no row.
type NeighborhoodRepository interface {
	Create(ctx context.Context, neighborhood domain.Neighborhood) error
	ByID(ctx context.Context, id string) (domain.Neighborhood, error)
	// List returns one page of neighborhoods in sort order. The count is the
	// number of neighborhoods before paging.
	List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Neighborhood, int, error)
	Update(ctx context.Context, id, name, description string, at time.Time) (domain.Neighborhood, error)
}

// InstitutionRepository stores institutions. Implementations return
// apperr.ErrNotFound when a lookup matches no row.
type InstitutionRepository interface {
	Create(ctx context.Context, institution domain.Institution) error
	ByID(ctx context.Context, id string) (domain.Institution, error)
	// List returns one page of institutions in sort order. The count is the
	// number of institutions before paging.
	List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Institution, int, error)
	// Update changes the mutable metadata and returns the stored row. An empty
	// neighborhood clears the association.
	Update(ctx context.Context, id, neighborhoodID, name, description string, at time.Time) (domain.Institution, error)
	// Deactivate marks an institution inactive. Deactivating an inactive
	// institution is a no-op that returns the stored row.
	Deactivate(ctx context.Context, id string, at time.Time) (domain.Institution, error)
	// Reactivate marks an institution active. Reactivating an active
	// institution is a no-op that returns the stored row.
	Reactivate(ctx context.Context, id string, at time.Time) (domain.Institution, error)
}

// TeamRepository stores teams. Implementations return apperr.ErrNotFound when
// a lookup matches no row and apperr.ErrConflict when a write reuses a team
// name within an institution.
type TeamRepository interface {
	Create(ctx context.Context, team domain.Team) error
	ByID(ctx context.Context, id string) (domain.Team, error)
	// ListByInstitution returns one page of the teams of one institution in
	// sort order. The count is the number of teams before paging.
	ListByInstitution(ctx context.Context, institutionID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Team, int, error)
	// Update changes the name and description and returns the stored row. The
	// owning institution never changes.
	Update(ctx context.Context, id, name, description string, at time.Time) (domain.Team, error)
	// Deactivate marks a team inactive. Deactivating an inactive team is a
	// no-op that returns the stored row.
	Deactivate(ctx context.Context, id string, at time.Time) (domain.Team, error)
	// SetCrest records that a new crest object was confirmed for the team.
	SetCrest(ctx context.Context, id string, at time.Time) (domain.Team, error)
}

// TeamSummaryRepository reads teams across institutions. The count is the
// number of teams before paging.
type TeamSummaryRepository interface {
	ListSummaries(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.TeamSummary, int, error)
}
