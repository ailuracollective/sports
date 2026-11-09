package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// GetDiscipline loads one discipline by id.
type GetDiscipline struct {
	disciplines DisciplineRepository
}

// NewGetDiscipline wires the read-discipline use case.
func NewGetDiscipline(disciplines DisciplineRepository) *GetDiscipline {
	return &GetDiscipline{disciplines: disciplines}
}

// Execute returns the discipline with the given id, or apperr.ErrNotFound.
func (g *GetDiscipline) Execute(ctx context.Context, id string) (domain.Discipline, error) {
	return g.disciplines.ByID(ctx, id)
}
