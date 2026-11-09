package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// UpdateDiscipline changes the display name and description of a
// discipline. The code never changes, so re-coding a definition requires
// a new row.
type UpdateDiscipline struct {
	disciplines DisciplineRepository
	now         func() time.Time
}

// NewUpdateDiscipline wires the update-discipline use case.
func NewUpdateDiscipline(disciplines DisciplineRepository) *UpdateDiscipline {
	return &UpdateDiscipline{disciplines: disciplines, now: time.Now}
}

// Execute validates the new metadata against the stored definition and returns
// the updated row. An unknown id is apperr.ErrNotFound.
func (u *UpdateDiscipline) Execute(ctx context.Context, id, name, description string) (domain.Discipline, error) {
	current, err := u.disciplines.ByID(ctx, id)
	if err != nil {
		return domain.Discipline{}, err
	}

	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if name == "" {
		name = current.Name
	}
	if description == "" {
		description = current.Description
	}
	if err := domain.ValidateDefinition(current.Code, name, description); err != nil {
		return domain.Discipline{}, err
	}
	return u.disciplines.Update(ctx, id, name, description, u.now().UTC())
}
