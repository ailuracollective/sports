package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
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

// Execute returns one page of disciplines in the requested order.
func (l *ListDisciplines) Execute(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Discipline, int, error) {
	return l.disciplines.List(ctx, page, sorts, filters)
}
