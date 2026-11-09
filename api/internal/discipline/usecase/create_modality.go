package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// CreateModality creates administrator-defined modalities under an existing
// discipline.
type CreateModality struct {
	disciplines DisciplineRepository
	modalities  ModalityRepository
	now         func() time.Time
}

// NewCreateModality wires the create-modality use case.
func NewCreateModality(disciplines DisciplineRepository, modalities ModalityRepository) *CreateModality {
	return &CreateModality{disciplines: disciplines, modalities: modalities, now: time.Now}
}

// Execute validates and stores a new custom modality. The code is normalized,
// immutable and unique within the discipline. An unknown parent is
// apperr.ErrNotFound; an inactive parent is apperr.ErrConflict, because a
// retired discipline must not gain live variants. Built-in modalities are
// seeded at startup and never come through this use case. A non-empty
// clientID is kept as the id; the binding guarantees it is a UUID.
func (c *CreateModality) Execute(ctx context.Context, disciplineID, clientID, code, name, description string) (domain.Modality, error) {
	disciplineID = domain.NormalizeText(disciplineID)
	code = domain.NormalizeCode(code)
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if err := domain.ValidateModalityDefinition(disciplineID, code, name, description); err != nil {
		return domain.Modality{}, err
	}

	discipline, err := c.disciplines.ByID(ctx, disciplineID)
	if err != nil {
		return domain.Modality{}, err
	}
	if !discipline.Active {
		return domain.Modality{}, fmt.Errorf("create modality: %w", apperr.ErrConflict)
	}

	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	modality := domain.Modality{
		ID:           clientID,
		DisciplineID: disciplineID,
		Code:         code,
		Name:         name,
		Description:  description,
		Source:       domain.SourceCustom,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := c.modalities.Create(ctx, modality); err != nil {
		return domain.Modality{}, err
	}
	return modality, nil
}
