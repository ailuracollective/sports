package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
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

// Execute returns the modalities of the discipline in a stable order. An
// unknown parent is apperr.ErrNotFound instead of an empty list.
func (l *ListModalities) Execute(ctx context.Context, disciplineID string) ([]domain.Modality, error) {
	if _, err := l.disciplines.ByID(ctx, disciplineID); err != nil {
		return nil, err
	}
	return l.modalities.ListByDiscipline(ctx, disciplineID)
}
