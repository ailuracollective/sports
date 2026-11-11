package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// DisciplineRepository stores the discipline catalog. Implementations return
// apperr.ErrNotFound when a lookup matches no row and apperr.ErrConflict when a
// write reuses a code.
type DisciplineRepository interface {
	Create(ctx context.Context, discipline domain.Discipline) error
	ByID(ctx context.Context, id string) (domain.Discipline, error)
	// List returns one page of disciplines in sort order. The count is the
	// number of disciplines before paging.
	List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Discipline, int, error)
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
	// ListByDiscipline returns one page of the modalities of one discipline in
	// sort order. The count is the number of modalities before paging.
	ListByDiscipline(ctx context.Context, disciplineID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Modality, int, error)
	// Update changes the display name and description and returns the stored
	// row. The code and the parent never change.
	Update(ctx context.Context, id, name, description string, at time.Time) (domain.Modality, error)
	// Deactivate marks a modality inactive. Deactivating an inactive modality
	// is a no-op that returns the stored row.
	Deactivate(ctx context.Context, id string, at time.Time) (domain.Modality, error)
}
