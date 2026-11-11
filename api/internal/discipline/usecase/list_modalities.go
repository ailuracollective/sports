package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// ListModalities loads the modalities of one discipline, active or not, so an
// administrator can still see what was deactivated.
type ListModalities struct {
	disciplines DisciplineRepository
	modalities  ModalityRepository
}

// NewListModalities wires the list-modalities use case.
func NewListModalities(disciplines DisciplineRepository, modalities ModalityRepository) *ListModalities {
	return &ListModalities{disciplines: disciplines, modalities: modalities}
}

// Execute returns one page of the modalities of the discipline. An unknown
// parent is apperr.ErrNotFound.
func (l *ListModalities) Execute(ctx context.Context, disciplineID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Modality, int, error) {
	if _, err := l.disciplines.ByID(ctx, disciplineID); err != nil {
		return nil, 0, err
	}
	return l.modalities.ListByDiscipline(ctx, disciplineID, page, sorts, filters)
}
