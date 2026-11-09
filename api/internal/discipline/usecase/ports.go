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
	// Deactivate marks a discipline inactive. Deactivating an inactive
	// discipline is a no-op that returns the stored row.
	Deactivate(ctx context.Context, id string, at time.Time) (domain.Discipline, error)
}
