package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// ListDisciplines loads every catalog entry, active or not, so an administrator
// can still see what was deactivated.
type ListDisciplines struct {
	disciplines DisciplineRepository
}

// NewListDisciplines wires the list-disciplines use case.
func NewListDisciplines(disciplines DisciplineRepository) *ListDisciplines {
	return &ListDisciplines{disciplines: disciplines}
}

// Execute returns every discipline in a stable order.
func (l *ListDisciplines) Execute(ctx context.Context) ([]domain.Discipline, error) {
	return l.disciplines.List(ctx)
}
