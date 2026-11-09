package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// DeactivateModality retires a modality without deleting it, so a ruleset or a
// competition that already references it keeps resolving.
type DeactivateModality struct {
	modalities ModalityRepository
	now        func() time.Time
}

// NewDeactivateModality wires the deactivate-modality use case.
func NewDeactivateModality(modalities ModalityRepository) *DeactivateModality {
	return &DeactivateModality{modalities: modalities, now: time.Now}
}

// Execute marks the modality inactive. It returns apperr.ErrNotFound for an
// unknown id and the stored row when the modality is already inactive.
func (d *DeactivateModality) Execute(ctx context.Context, id string) (domain.Modality, error) {
	return d.modalities.Deactivate(ctx, id, d.now().UTC())
}
