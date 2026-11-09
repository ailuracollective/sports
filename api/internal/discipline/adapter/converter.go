package adapter

import (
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
