// Package adapter implements the discipline HTTP handlers and repository.
package adapter

import (
	"time"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

func toDisciplineModel(discipline domain.Discipline) disciplineModel {
	return disciplineModel{
		ID:          discipline.ID,
		Code:        discipline.Code,
		Name:        discipline.Name,
		Description: discipline.Description,
		Source:      string(discipline.Source),
		Active:      discipline.Active,
		CreatedAt:   discipline.CreatedAt,
		UpdatedAt:   discipline.UpdatedAt,
	}
}

func toDisciplineDomain(model disciplineModel) domain.Discipline {
	return domain.Discipline{
		ID:          model.ID,
		Code:        model.Code,
		Name:        model.Name,
		Description: model.Description,
		Source:      domain.Source(model.Source),
		Active:      model.Active,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}
}

func toModalityModel(modality domain.Modality) modalityModel {
	return modalityModel{
		ID:           modality.ID,
		DisciplineID: modality.DisciplineID,
		Code:         modality.Code,
		Name:         modality.Name,
		Description:  modality.Description,
		Source:       string(modality.Source),
		Active:       modality.Active,
		CreatedAt:    modality.CreatedAt,
		UpdatedAt:    modality.UpdatedAt,
	}
}

func toModalityDomain(model modalityModel) domain.Modality {
	return domain.Modality{
		ID:           model.ID,
		DisciplineID: model.DisciplineID,
		Code:         model.Code,
		Name:         model.Name,
		Description:  model.Description,
		Source:       domain.Source(model.Source),
		Active:       model.Active,
		CreatedAt:    model.CreatedAt,
		UpdatedAt:    model.UpdatedAt,
	}
}

func toDisciplineResource(discipline domain.Discipline) *disciplineResource {
	return &disciplineResource{
		ID:          discipline.ID,
		Code:        discipline.Code,
		Name:        discipline.Name,
		Description: discipline.Description,
		Source:      string(discipline.Source),
		Active:      discipline.Active,
		CreatedAt:   discipline.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   discipline.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toDisciplineResources(disciplines []domain.Discipline) []*disciplineResource {
	resources := make([]*disciplineResource, 0, len(disciplines))
	for _, discipline := range disciplines {
		resources = append(resources, toDisciplineResource(discipline))
	}
	return resources
}

func toModalityResource(modality domain.Modality) *modalityResource {
	return &modalityResource{
		ID:          modality.ID,
		Code:        modality.Code,
		Name:        modality.Name,
		Description: modality.Description,
		Source:      string(modality.Source),
		Active:      modality.Active,
		CreatedAt:   modality.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   modality.UpdatedAt.UTC().Format(time.RFC3339),
		Discipline:  &disciplineRef{ID: modality.DisciplineID},
	}
}

func toModalityResources(modalities []domain.Modality) []*modalityResource {
	resources := make([]*modalityResource, 0, len(modalities))
	for _, modality := range modalities {
		resources = append(resources, toModalityResource(modality))
	}
	return resources
}
