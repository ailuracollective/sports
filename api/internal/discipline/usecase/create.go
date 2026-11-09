// Package usecase implements the discipline use cases.
package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// CreateDiscipline creates administrator-defined catalog entries.
type CreateDiscipline struct {
	disciplines DisciplineRepository
	now         func() time.Time
}

// NewCreateDiscipline wires the create-discipline use case.
func NewCreateDiscipline(disciplines DisciplineRepository) *CreateDiscipline {
	return &CreateDiscipline{disciplines: disciplines, now: time.Now}
}

// Execute validates and stores a new custom discipline. The code is normalized
// and immutable; a duplicate code is apperr.ErrConflict. Built-in definitions
// are seeded at startup and never come through this use case. A non-empty
// clientID is kept as the id; the binding guarantees it is a UUID.
func (c *CreateDiscipline) Execute(ctx context.Context, clientID, code, name, description string) (domain.Discipline, error) {
	code = domain.NormalizeCode(code)
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if err := domain.ValidateDefinition(code, name, description); err != nil {
		return domain.Discipline{}, err
	}

	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	discipline := domain.Discipline{
		ID:          clientID,
		Code:        code,
		Name:        name,
		Description: description,
		Source:      domain.SourceCustom,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := c.disciplines.Create(ctx, discipline); err != nil {
		return domain.Discipline{}, err
	}
	return discipline, nil
}
