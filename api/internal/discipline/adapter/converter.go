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
