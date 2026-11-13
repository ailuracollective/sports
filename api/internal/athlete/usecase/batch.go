package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/ailuracollective/sports/api/internal/athlete/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// BulkAthlete is one new identity in a batch registration.
type BulkAthlete struct {
	FirstName      string
	LastName       string
	DocumentNumber string
	Foreigner      bool
	BirthDate      string
}

// BulkCreateAthletes registers several new athletes, affiliates each one to
// the institution that owns the team, and adds them to the team roster.
type BulkCreateAthletes struct {
	athletes AthleteRepository
	create   *CreateAthlete
	assign   *AssignAffiliation
	teams    TeamCatalog
	roster   TeamRosterRepository
	now      func() time.Time
}

// NewBulkCreateAthletes wires the batch registration.
func NewBulkCreateAthletes(athletes AthleteRepository, create *CreateAthlete, assign *AssignAffiliation, teams TeamCatalog, roster TeamRosterRepository) *BulkCreateAthletes {
	return &BulkCreateAthletes{athletes: athletes, create: create, assign: assign, teams: teams, roster: roster, now: time.Now}
}

// Execute validates the batch, then creates and affiliates each athlete and
// adds them to the team roster. A document number repeated within the batch is
// a validation error.
//
// shortcut: the batch is not atomic; a mid-batch failure leaves the athletes
// created before it. Upgrade to one repository transaction when partial batches
// must roll back.
func (b *BulkCreateAthletes) Execute(ctx context.Context, teamID, startDate string, inputs []BulkAthlete) ([]domain.Athlete, error) {
	if len(inputs) == 0 {
		return nil, apperr.Validation(apperr.FieldError{Field: "athletes", Detail: "must contain at least one athlete"})
	}
	institutionID, err := b.teams.ActiveTeamInstitution(ctx, teamID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(inputs))
	for _, input := range inputs {
		document := domain.NormalizeText(input.DocumentNumber)
		if document == "" {
			continue
		}
		if _, ok := seen[document]; ok {
			return nil, apperr.Validation(apperr.FieldError{
				Field:  "athletes",
				Detail: "document_number is repeated: " + document,
			})
		}
		seen[document] = struct{}{}
	}

	created := make([]domain.Athlete, 0, len(inputs))
	ids := make([]string, 0, len(inputs))
	for _, input := range inputs {
		athlete, err := b.create.Execute(ctx, "", input.FirstName, input.LastName, input.DocumentNumber, input.BirthDate, input.Foreigner)
		if err != nil {
			// A document number repeated across a retried batch is not fatal:
			// reuse the already stored athlete instead of failing the whole
			// request.
			if !errors.Is(err, apperr.ErrConflict) {
				return created, err
			}
			existing, lookupErr := b.athletes.ByDocumentNumber(ctx, domain.NormalizeText(input.DocumentNumber))
			if lookupErr != nil {
				return created, err
			}
			athlete = existing
		}
		if _, err := b.assign.Execute(ctx, athlete.ID, "", institutionID, startDate); err != nil && !errors.Is(err, apperr.ErrConflict) {
			return created, err
		}
		created = append(created, athlete)
		ids = append(ids, athlete.ID)
	}
	if err := b.roster.Add(ctx, teamID, ids, b.now().UTC()); err != nil {
		return created, err
	}
	return created, nil
}
