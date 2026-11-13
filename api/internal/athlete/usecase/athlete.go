// Package usecase implements the athlete and affiliation use cases.
package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/athlete/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// CreateAthlete registers a new athlete identity.
type CreateAthlete struct {
	athletes AthleteRepository
	now      func() time.Time
}

// NewCreateAthlete wires the create-athlete use case.
func NewCreateAthlete(athletes AthleteRepository) *CreateAthlete {
	return &CreateAthlete{athletes: athletes, now: time.Now}
}

// Execute validates and stores a new athlete. A non-empty clientID is kept as
// the id; the binding guarantees it is a UUID.
func (c *CreateAthlete) Execute(ctx context.Context, clientID, firstName, lastName, documentNumber, birthDate string, foreigner bool) (domain.Athlete, error) {
	firstName = domain.NormalizeText(firstName)
	lastName = domain.NormalizeText(lastName)
	documentNumber = domain.NormalizeText(documentNumber)
	birthDate = domain.NormalizeText(birthDate)
	if err := domain.ValidateAthlete(firstName, lastName, documentNumber, birthDate); err != nil {
		return domain.Athlete{}, err
	}
	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	athlete := domain.Athlete{
		ID:             clientID,
		FirstName:      firstName,
		LastName:       lastName,
		DocumentNumber: documentNumber,
		Foreigner:      foreigner,
		BirthDate:      birthDate,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := c.athletes.Create(ctx, athlete); err != nil {
		return domain.Athlete{}, err
	}
	return athlete, nil
}

// ListAthletes loads every athlete.
type ListAthletes struct {
	athletes AthleteSummaryRepository
}

// NewListAthletes wires the list-athletes use case.
func NewListAthletes(athletes AthleteSummaryRepository) *ListAthletes {
	return &ListAthletes{athletes: athletes}
}

// Execute returns one page of athletes in the requested order.
func (l *ListAthletes) Execute(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.AthleteSummary, int, error) {
	return l.athletes.ListSummaries(ctx, page, sorts, filters)
}

// GetAthlete loads one athlete by id.
type GetAthlete struct {
	athletes AthleteRepository
}

// NewGetAthlete wires the read-athlete use case.
func NewGetAthlete(athletes AthleteRepository) *GetAthlete {
	return &GetAthlete{athletes: athletes}
}

// Execute returns the athlete with the given id, or apperr.ErrNotFound.
func (g *GetAthlete) Execute(ctx context.Context, id string) (domain.Athlete, error) {
	return g.athletes.ByID(ctx, id)
}

// UpdateAthlete changes the display name or corrects the birth date of an
// athlete.
type UpdateAthlete struct {
	athletes AthleteRepository
	now      func() time.Time
}

// NewUpdateAthlete wires the update-athlete use case.
func NewUpdateAthlete(athletes AthleteRepository) *UpdateAthlete {
	return &UpdateAthlete{athletes: athletes, now: time.Now}
}

// Execute validates the new metadata against the stored row and returns it.
// Omitted values keep their current value.
func (u *UpdateAthlete) Execute(ctx context.Context, id, firstName, lastName string, documentNumber *string, foreigner *bool, birthDate *string) (domain.Athlete, error) {
	current, err := u.athletes.ByID(ctx, id)
	if err != nil {
		return domain.Athlete{}, err
	}
	firstName = domain.NormalizeText(firstName)
	lastName = domain.NormalizeText(lastName)
	if firstName == "" {
		firstName = current.FirstName
	}
	if lastName == "" {
		lastName = current.LastName
	}
	document := current.DocumentNumber
	if documentNumber != nil {
		document = domain.NormalizeText(*documentNumber)
	}
	foreign := current.Foreigner
	if foreigner != nil {
		foreign = *foreigner
	}
	birth := current.BirthDate
	if birthDate != nil {
		birth = domain.NormalizeText(*birthDate)
	}
	if err := domain.ValidateAthlete(firstName, lastName, document, birth); err != nil {
		return domain.Athlete{}, err
	}
	return u.athletes.Update(ctx, id, firstName, lastName, document, foreign, birth, u.now().UTC())
}

// SetPhoto records a confirmed photo upload for an athlete.
type SetPhoto struct {
	athletes AthleteRepository
	now      func() time.Time
}

// NewSetPhoto wires the photo confirmation use case.
func NewSetPhoto(athletes AthleteRepository) *SetPhoto {
	return &SetPhoto{athletes: athletes, now: time.Now}
}

// Execute stores the photo version timestamp and returns the stored athlete.
func (s *SetPhoto) Execute(ctx context.Context, id string) (domain.Athlete, error) {
	return s.athletes.SetPhoto(ctx, id, s.now().UTC())
}
