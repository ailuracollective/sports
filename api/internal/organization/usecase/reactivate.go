package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/organization/domain"
)

// ReactivateInstitution restores a retired institution.
type ReactivateInstitution struct {
	institutions InstitutionRepository
	now          func() time.Time
}

// NewReactivateInstitution wires the reactivate-institution use case.
func NewReactivateInstitution(institutions InstitutionRepository) *ReactivateInstitution {
	return &ReactivateInstitution{institutions: institutions, now: time.Now}
}

// Execute marks the institution active. It returns apperr.ErrNotFound for an
// unknown id and the stored row when the institution is already active.
func (r *ReactivateInstitution) Execute(ctx context.Context, id string) (domain.Institution, error) {
	return r.institutions.Reactivate(ctx, id, r.now().UTC())
}
