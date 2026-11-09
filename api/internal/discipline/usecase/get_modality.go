package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// GetModality loads one modality by id.
type GetModality struct {
	modalities ModalityRepository
}

// NewGetModality wires the read-modality use case.
func NewGetModality(modalities ModalityRepository) *GetModality {
	return &GetModality{modalities: modalities}
}

// Execute returns the modality with the given id, or apperr.ErrNotFound.
func (g *GetModality) Execute(ctx context.Context, id string) (domain.Modality, error) {
	return g.modalities.ByID(ctx, id)
}
