// Package usecase implements competition operations.
package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/competition/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// CreateChampionship creates a championship inside a season.
type CreateChampionship struct {
	championships ChampionshipRepository
	seasons       SeasonCatalog
	now           func() time.Time
}

// NewCreateChampionship wires the use case.
func NewCreateChampionship(championships ChampionshipRepository, seasons SeasonCatalog) *CreateChampionship {
	return &CreateChampionship{championships: championships, seasons: seasons, now: time.Now}
}

// Execute validates references and stores a new championship.
func (c *CreateChampionship) Execute(ctx context.Context, clientID, seasonID, name string) (domain.Championship, error) {
	seasonID = domain.NormalizeText(seasonID)
	name = domain.NormalizeText(name)
	if err := domain.ValidateChampionship(name); err != nil {
		return domain.Championship{}, err
	}
	ok, err := c.seasons.Exists(ctx, seasonID)
	if err != nil {
		return domain.Championship{}, err
	}
	if !ok {
		return domain.Championship{}, apperr.ErrNotFound
	}
	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	championship := domain.Championship{
		ID:        clientID,
		SeasonID:  seasonID,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := c.championships.Create(ctx, championship); err != nil {
		return domain.Championship{}, err
	}
	return championship, nil
}

// ListChampionships loads championships of a season.
type ListChampionships struct {
	championships ChampionshipRepository
}

// NewListChampionships wires the use case.
func NewListChampionships(championships ChampionshipRepository) *ListChampionships {
	return &ListChampionships{championships: championships}
}

// Execute returns one page of championships.
func (l *ListChampionships) Execute(ctx context.Context, seasonID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Championship, int, error) {
	return l.championships.List(ctx, seasonID, page, sorts, filters)
}

// GetChampionship loads one championship.
type GetChampionship struct {
	championships ChampionshipRepository
}

// NewGetChampionship wires the use case.
func NewGetChampionship(championships ChampionshipRepository) *GetChampionship {
	return &GetChampionship{championships: championships}
}

// Execute returns the championship with the given id.
func (g *GetChampionship) Execute(ctx context.Context, id string) (domain.Championship, error) {
	return g.championships.ByID(ctx, id)
}

// UpdateChampionship changes championship metadata.
type UpdateChampionship struct {
	championships ChampionshipRepository
	now           func() time.Time
}

// NewUpdateChampionship wires the use case.
func NewUpdateChampionship(championships ChampionshipRepository) *UpdateChampionship {
	return &UpdateChampionship{championships: championships, now: time.Now}
}

// Execute validates and updates a championship.
func (u *UpdateChampionship) Execute(ctx context.Context, id, name string) (domain.Championship, error) {
	current, err := u.championships.ByID(ctx, id)
	if err != nil {
		return domain.Championship{}, err
	}
	name = domain.NormalizeText(name)
	if name == "" {
		name = current.Name
	}
	if err := domain.ValidateChampionship(name); err != nil {
		return domain.Championship{}, err
	}
	return u.championships.Update(ctx, id, name, u.now().UTC())
}
