package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/organization/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// CreateInstitution creates administrator-defined institutions.
type CreateInstitution struct {
	institutions  InstitutionRepository
	neighborhoods NeighborhoodRepository
	now           func() time.Time
}

// NewCreateInstitution wires the create-institution use case.
func NewCreateInstitution(institutions InstitutionRepository, neighborhoods NeighborhoodRepository) *CreateInstitution {
	return &CreateInstitution{institutions: institutions, neighborhoods: neighborhoods, now: time.Now}
}

// Execute validates and stores a new institution. The required neighborhood
// must reference an active neighborhood. A non-empty clientID is kept as the
// id; the binding guarantees it is a UUID.
func (c *CreateInstitution) Execute(ctx context.Context, clientID, name, description, neighborhoodID string) (domain.Institution, error) {
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	neighborhoodID = domain.NormalizeText(neighborhoodID)
	if err := domain.ValidateInstitution(neighborhoodID, name, description); err != nil {
		return domain.Institution{}, err
	}
	neighborhood, err := resolveNeighborhood(ctx, c.neighborhoods, neighborhoodID)
	if err != nil {
		return domain.Institution{}, err
	}
	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	institution := domain.Institution{
		ID:             clientID,
		NeighborhoodID: neighborhood,
		Name:           name,
		Description:    description,
		Active:         true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := c.institutions.Create(ctx, institution); err != nil {
		return domain.Institution{}, err
	}
	return institution, nil
}

// ListInstitutions loads every institution, active or not.
type ListInstitutions struct {
	institutions InstitutionRepository
}

// NewListInstitutions wires the list-institutions use case.
func NewListInstitutions(institutions InstitutionRepository) *ListInstitutions {
	return &ListInstitutions{institutions: institutions}
}

// Execute returns one page of institutions in the requested order.
func (l *ListInstitutions) Execute(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Institution, int, error) {
	return l.institutions.List(ctx, page, sorts, filters)
}

// GetInstitution loads one institution by id.
type GetInstitution struct {
	institutions InstitutionRepository
}

// NewGetInstitution wires the read-institution use case.
func NewGetInstitution(institutions InstitutionRepository) *GetInstitution {
	return &GetInstitution{institutions: institutions}
}

// Execute returns the institution with the given id, or apperr.ErrNotFound.
func (g *GetInstitution) Execute(ctx context.Context, id string) (domain.Institution, error) {
	return g.institutions.ByID(ctx, id)
}

// UpdateInstitution changes the display metadata and the optional neighborhood
// of an institution.
type UpdateInstitution struct {
	institutions  InstitutionRepository
	neighborhoods NeighborhoodRepository
	now           func() time.Time
}

// NewUpdateInstitution wires the update-institution use case.
func NewUpdateInstitution(institutions InstitutionRepository, neighborhoods NeighborhoodRepository) *UpdateInstitution {
	return &UpdateInstitution{institutions: institutions, neighborhoods: neighborhoods, now: time.Now}
}

// Execute validates the new metadata against the stored row and returns it. A
// nil neighborhood keeps the current one; a non-empty one must be an active
// neighborhood. The neighborhood cannot be cleared.
func (u *UpdateInstitution) Execute(ctx context.Context, id, name, description string, neighborhoodID *string) (domain.Institution, error) {
	current, err := u.institutions.ByID(ctx, id)
	if err != nil {
		return domain.Institution{}, err
	}
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if name == "" {
		name = current.Name
	}
	if description == "" {
		description = current.Description
	}
	neighborhood := current.NeighborhoodID
	if neighborhoodID != nil {
		neighborhood = domain.NormalizeText(*neighborhoodID)
	}
	if err := domain.ValidateInstitution(neighborhood, name, description); err != nil {
		return domain.Institution{}, err
	}
	if neighborhoodID != nil {
		neighborhood, err = resolveNeighborhood(ctx, u.neighborhoods, neighborhood)
		if err != nil {
			return domain.Institution{}, err
		}
	}
	return u.institutions.Update(ctx, id, neighborhood, name, description, u.now().UTC())
}

// DeactivateInstitution retires an institution without deleting it, so teams
// that reference it keep resolving.
type DeactivateInstitution struct {
	institutions InstitutionRepository
	now          func() time.Time
}

// NewDeactivateInstitution wires the deactivate-institution use case.
func NewDeactivateInstitution(institutions InstitutionRepository) *DeactivateInstitution {
	return &DeactivateInstitution{institutions: institutions, now: time.Now}
}

// Execute marks the institution inactive. It returns apperr.ErrNotFound for an
// unknown id and the stored row when the institution is already inactive.
func (d *DeactivateInstitution) Execute(ctx context.Context, id string) (domain.Institution, error) {
	return d.institutions.Deactivate(ctx, id, d.now().UTC())
}

// resolveNeighborhood returns the normalized neighborhood id after checking
// that it exists. Neighborhoods have no retired state.
func resolveNeighborhood(ctx context.Context, neighborhoods NeighborhoodRepository, requested string) (string, error) {
	id := domain.NormalizeText(requested)
	if _, err := neighborhoods.ByID(ctx, id); err != nil {
		return "", err
	}
	return id, nil
}
