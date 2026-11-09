package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// DisciplineRepository stores the discipline catalog. Implementations return
// apperr.ErrNotFound when a lookup matches no row and apperr.ErrConflict when a
// write reuses a code.
type DisciplineRepository interface {
	Create(ctx context.Context, discipline domain.Discipline) error
	ByID(ctx context.Context, id string) (domain.Discipline, error)
	// List returns every discipline in a stable order.
	List(ctx context.Context) ([]domain.Discipline, error)
	// Update changes the display name and description and returns the stored
	// row. The code never changes.
	Update(ctx context.Context, id, name, description string, at time.Time) (domain.Discipline, error)
	// Deactivate marks a discipline inactive. Deactivating an inactive
	// discipline is a no-op that returns the stored row.
	Deactivate(ctx context.Context, id string, at time.Time) (domain.Discipline, error)
}

// ModalityRepository stores discipline modalities. Implementations return
// apperr.ErrNotFound when a lookup matches no row and apperr.ErrConflict when a
// write reuses a code within the same discipline.
type ModalityRepository interface {
	Create(ctx context.Context, modality domain.Modality) error
	ByID(ctx context.Context, id string) (domain.Modality, error)
	// ListByDiscipline returns the modalities of one discipline in a stable
	// order.
	ListByDiscipline(ctx context.Context, disciplineID string) ([]domain.Modality, error)
	// Update changes the display name and description and returns the stored
	// row. The code and the parent never change.
	Update(ctx context.Context, id, name, description string, at time.Time) (domain.Modality, error)
	// Deactivate marks a modality inactive. Deactivating an inactive modality
	// is a no-op that returns the stored row.
	Deactivate(ctx context.Context, id string, at time.Time) (domain.Modality, error)
}
