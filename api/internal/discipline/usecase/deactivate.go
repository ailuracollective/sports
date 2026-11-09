package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// DeactivateDiscipline retires a catalog entry without deleting it, so anything
// that already references it keeps resolving.
type DeactivateDiscipline struct {
	disciplines DisciplineRepository
	now         func() time.Time
}

// NewDeactivateDiscipline wires the deactivate-discipline use case.
func NewDeactivateDiscipline(disciplines DisciplineRepository) *DeactivateDiscipline {
	return &DeactivateDiscipline{disciplines: disciplines, now: time.Now}
}

// Execute marks the discipline inactive. It returns apperr.ErrNotFound for an
// unknown id and the stored row when the discipline is already inactive.
func (d *DeactivateDiscipline) Execute(ctx context.Context, id string) (domain.Discipline, error) {
	return d.disciplines.Deactivate(ctx, id, d.now().UTC())
}
