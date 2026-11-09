package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// UpdateModality changes the display name and description of a modality. The
// code and the parent never change, so re-coding a variant requires a new row.
type UpdateModality struct {
	modalities ModalityRepository
	now        func() time.Time
}

// NewUpdateModality wires the update-modality use case.
func NewUpdateModality(modalities ModalityRepository) *UpdateModality {
	return &UpdateModality{modalities: modalities, now: time.Now}
}

// Execute validates the new metadata against the stored definition and returns
// the updated row. An unknown id is apperr.ErrNotFound.
func (u *UpdateModality) Execute(ctx context.Context, id, name, description string) (domain.Modality, error) {
	current, err := u.modalities.ByID(ctx, id)
	if err != nil {
		return domain.Modality{}, err
	}

	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if name == "" {
		name = current.Name
	}
	if description == "" {
		description = current.Description
	}
	if err := domain.ValidateModalityDefinition(current.DisciplineID, current.Code, name, description); err != nil {
		return domain.Modality{}, err
	}
	return u.modalities.Update(ctx, id, name, description, u.now().UTC())
}
