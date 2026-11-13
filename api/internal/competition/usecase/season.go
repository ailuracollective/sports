// Package usecase implements competition operations.
package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/competition/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// CreateSeason creates a season.
type CreateSeason struct {
	seasons SeasonRepository
	now     func() time.Time
}

// NewCreateSeason wires the use case.
func NewCreateSeason(seasons SeasonRepository) *CreateSeason {
	return &CreateSeason{seasons: seasons, now: time.Now}
}

// Execute validates and stores a new season.
func (c *CreateSeason) Execute(ctx context.Context, clientID, name, ageReferenceDate, startDate, endDate string, juvenileMaxAge *int) (domain.Season, error) {
	name = domain.NormalizeText(name)
	ageReferenceDate = domain.NormalizeText(ageReferenceDate)
	startDate = domain.NormalizeText(startDate)
	endDate = domain.NormalizeText(endDate)
	if err := domain.ValidateSeason(name, ageReferenceDate, juvenileMaxAge); err != nil {
		return domain.Season{}, err
	}
	if err := domain.ValidateSeasonDates(startDate, endDate); err != nil {
		return domain.Season{}, err
	}
	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	season := domain.Season{
		ID:               clientID,
		Name:             name,
		AgeReferenceDate: ageReferenceDate,
		StartDate:        startDate,
		EndDate:          endDate,
		JuvenileMaxAge:   juvenileMaxAge,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := c.seasons.Create(ctx, season); err != nil {
		return domain.Season{}, err
	}
	return season, nil
}

// ListSeasons loads seasons.
type ListSeasons struct {
	seasons SeasonRepository
}

// NewListSeasons wires the use case.
func NewListSeasons(seasons SeasonRepository) *ListSeasons {
	return &ListSeasons{seasons: seasons}
}

// Execute returns one page of seasons.
func (l *ListSeasons) Execute(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Season, int, error) {
	return l.seasons.List(ctx, page, sorts, filters)
}

// GetSeason loads one season.
type GetSeason struct {
	seasons SeasonRepository
}

// NewGetSeason wires the use case.
func NewGetSeason(seasons SeasonRepository) *GetSeason {
	return &GetSeason{seasons: seasons}
}

// Execute returns the season with the given id.
func (g *GetSeason) Execute(ctx context.Context, id string) (domain.Season, error) {
	return g.seasons.ByID(ctx, id)
}

// UpdateSeason changes season metadata.
type UpdateSeason struct {
	seasons SeasonRepository
	now     func() time.Time
}

// NewUpdateSeason wires the use case.
func NewUpdateSeason(seasons SeasonRepository) *UpdateSeason {
	return &UpdateSeason{seasons: seasons, now: time.Now}
}

// Execute validates and updates a season.
func (u *UpdateSeason) Execute(ctx context.Context, id, name, ageReferenceDate, startDate, endDate string, juvenileMaxAge *int) (domain.Season, error) {
	current, err := u.seasons.ByID(ctx, id)
	if err != nil {
		return domain.Season{}, err
	}
	name = domain.NormalizeText(name)
	ageReferenceDate = domain.NormalizeText(ageReferenceDate)
	startDate = domain.NormalizeText(startDate)
	endDate = domain.NormalizeText(endDate)
	if name == "" {
		name = current.Name
	}
	if ageReferenceDate == "" {
		ageReferenceDate = current.AgeReferenceDate
	}
	if startDate == "" {
		startDate = current.StartDate
	}
	if endDate == "" {
		endDate = current.EndDate
	}
	if err := domain.ValidateSeason(name, ageReferenceDate, juvenileMaxAge); err != nil {
		return domain.Season{}, err
	}
	if err := domain.ValidateSeasonDates(startDate, endDate); err != nil {
		return domain.Season{}, err
	}
	return u.seasons.Update(ctx, id, name, ageReferenceDate, startDate, endDate, juvenileMaxAge, u.now().UTC())
}
