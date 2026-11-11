// Package usecase implements the neighborhood, institution and team use cases.
package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/organization/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// CreateNeighborhood creates administrator-defined neighborhoods.
type CreateNeighborhood struct {
	neighborhoods NeighborhoodRepository
	now           func() time.Time
}

// NewCreateNeighborhood wires the create-neighborhood use case.
func NewCreateNeighborhood(neighborhoods NeighborhoodRepository) *CreateNeighborhood {
	return &CreateNeighborhood{neighborhoods: neighborhoods, now: time.Now}
}

// Execute validates and stores a new neighborhood. A non-empty clientID is
// kept as the id; the binding guarantees it is a UUID.
func (c *CreateNeighborhood) Execute(ctx context.Context, clientID, name, description string) (domain.Neighborhood, error) {
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if err := domain.ValidateNeighborhood(name, description); err != nil {
		return domain.Neighborhood{}, err
	}
	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	neighborhood := domain.Neighborhood{
		ID:          clientID,
		Name:        name,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := c.neighborhoods.Create(ctx, neighborhood); err != nil {
		return domain.Neighborhood{}, err
	}
	return neighborhood, nil
}

// ListNeighborhoods loads every neighborhood, active or not.
type ListNeighborhoods struct {
	neighborhoods NeighborhoodRepository
}

// NewListNeighborhoods wires the list-neighborhoods use case.
func NewListNeighborhoods(neighborhoods NeighborhoodRepository) *ListNeighborhoods {
	return &ListNeighborhoods{neighborhoods: neighborhoods}
}

// Execute returns one page of neighborhoods in the requested order.
func (l *ListNeighborhoods) Execute(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Neighborhood, int, error) {
	return l.neighborhoods.List(ctx, page, sorts, filters)
}

// GetNeighborhood loads one neighborhood by id.
type GetNeighborhood struct {
	neighborhoods NeighborhoodRepository
}

// NewGetNeighborhood wires the read-neighborhood use case.
func NewGetNeighborhood(neighborhoods NeighborhoodRepository) *GetNeighborhood {
	return &GetNeighborhood{neighborhoods: neighborhoods}
}

// Execute returns the neighborhood with the given id, or apperr.ErrNotFound.
func (g *GetNeighborhood) Execute(ctx context.Context, id string) (domain.Neighborhood, error) {
	return g.neighborhoods.ByID(ctx, id)
}

// UpdateNeighborhood changes the display metadata of a neighborhood.
type UpdateNeighborhood struct {
	neighborhoods NeighborhoodRepository
	now           func() time.Time
}

// NewUpdateNeighborhood wires the update-neighborhood use case.
func NewUpdateNeighborhood(neighborhoods NeighborhoodRepository) *UpdateNeighborhood {
	return &UpdateNeighborhood{neighborhoods: neighborhoods, now: time.Now}
}

// Execute validates the new metadata against the stored row and returns it.
func (u *UpdateNeighborhood) Execute(ctx context.Context, id, name, description string) (domain.Neighborhood, error) {
	current, err := u.neighborhoods.ByID(ctx, id)
	if err != nil {
		return domain.Neighborhood{}, err
	}
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if name == "" {
		name = current.Name
	}
	if description == "" {
		description = current.Description
	}
	if err := domain.ValidateNeighborhood(name, description); err != nil {
		return domain.Neighborhood{}, err
	}
	return u.neighborhoods.Update(ctx, id, name, description, u.now().UTC())
}
