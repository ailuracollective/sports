// Package adapter implements the organization HTTP handlers and repositories.
package adapter

import (
	"time"

	"github.com/ailuracollective/sports/api/internal/organization/domain"
)

func toNeighborhoodModel(neighborhood domain.Neighborhood) neighborhoodModel {
	return neighborhoodModel{
		ID:          neighborhood.ID,
		Name:        neighborhood.Name,
		Description: neighborhood.Description,
		CreatedAt:   neighborhood.CreatedAt,
		UpdatedAt:   neighborhood.UpdatedAt,
	}
}

func toNeighborhoodDomain(model neighborhoodModel) domain.Neighborhood {
	return domain.Neighborhood{
		ID:          model.ID,
		Name:        model.Name,
		Description: model.Description,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}
}

func toInstitutionModel(institution domain.Institution) institutionModel {
	return institutionModel{
		ID:             institution.ID,
		NeighborhoodID: institution.NeighborhoodID,
		Name:           institution.Name,
		Description:    institution.Description,
		Active:         institution.Active,
		CreatedAt:      institution.CreatedAt,
		UpdatedAt:      institution.UpdatedAt,
	}
}

func toInstitutionDomain(model institutionModel) domain.Institution {
	return domain.Institution{
		ID:             model.ID,
		NeighborhoodID: model.NeighborhoodID,
		Name:           model.Name,
		Description:    model.Description,
		Active:         model.Active,
		CreatedAt:      model.CreatedAt,
		UpdatedAt:      model.UpdatedAt,
	}
}

func toTeamModel(team domain.Team) teamModel {
	return teamModel{
		ID:             team.ID,
		InstitutionID:  team.InstitutionID,
		Name:           team.Name,
		Description:    team.Description,
		Active:         team.Active,
		CrestUpdatedAt: team.CrestUpdatedAt,
		CreatedAt:      team.CreatedAt,
		UpdatedAt:      team.UpdatedAt,
	}
}

func toTeamDomain(model teamModel) domain.Team {
	return domain.Team{
		ID:             model.ID,
		InstitutionID:  model.InstitutionID,
		Name:           model.Name,
		Description:    model.Description,
		Active:         model.Active,
		CrestUpdatedAt: model.CrestUpdatedAt,
		CreatedAt:      model.CreatedAt,
		UpdatedAt:      model.UpdatedAt,
	}
}

func toTeamSummaryDomain(model teamSummaryModel) domain.TeamSummary {
	return domain.TeamSummary{
		Team: domain.Team{
			ID:             model.ID,
			InstitutionID:  model.InstitutionID,
			Name:           model.Name,
			Description:    model.Description,
			Active:         model.Active,
			CrestUpdatedAt: model.CrestUpdatedAt,
			CreatedAt:      model.CreatedAt,
			UpdatedAt:      model.UpdatedAt,
		},
		InstitutionName: model.InstitutionName,
		AthletesCount:   model.AthletesCount,
	}
}

func toNeighborhoodResource(neighborhood domain.Neighborhood) *neighborhoodResource {
	return &neighborhoodResource{
		ID:          neighborhood.ID,
		Name:        neighborhood.Name,
		Description: neighborhood.Description,
		CreatedAt:   neighborhood.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   neighborhood.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toNeighborhoodResources(neighborhoods []domain.Neighborhood) []*neighborhoodResource {
	resources := make([]*neighborhoodResource, 0, len(neighborhoods))
	for _, neighborhood := range neighborhoods {
		resources = append(resources, toNeighborhoodResource(neighborhood))
	}
	return resources
}

func toInstitutionResource(institution domain.Institution) *institutionResource {
	resource := &institutionResource{
		ID:          institution.ID,
		Name:        institution.Name,
		Description: institution.Description,
		Active:      institution.Active,
		CreatedAt:   institution.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   institution.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if institution.NeighborhoodID != "" {
		resource.Neighborhood = &neighborhoodRef{ID: institution.NeighborhoodID}
	}
	return resource
}

func toInstitutionResources(institutions []domain.Institution) []*institutionResource {
	resources := make([]*institutionResource, 0, len(institutions))
	for _, institution := range institutions {
		resources = append(resources, toInstitutionResource(institution))
	}
	return resources
}

func toTeamResource(team domain.Team) *teamResource {
	return &teamResource{
		ID:             team.ID,
		Name:           team.Name,
		Description:    team.Description,
		Active:         team.Active,
		CrestUpdatedAt: formatOptionalTime(team.CrestUpdatedAt),
		CreatedAt:      team.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:      team.UpdatedAt.UTC().Format(time.RFC3339),
		Institution:    &institutionRef{ID: team.InstitutionID},
	}
}

func toTeamSummaryResource(team domain.TeamSummary) *teamSummaryResource {
	return &teamSummaryResource{
		ID:              team.ID,
		Name:            team.Name,
		Description:     team.Description,
		Active:          team.Active,
		CrestUpdatedAt:  formatOptionalTime(team.CrestUpdatedAt),
		InstitutionName: team.InstitutionName,
		AthletesCount:   team.AthletesCount,
		CreatedAt:       team.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:       team.UpdatedAt.UTC().Format(time.RFC3339),
		Institution:     &institutionRef{ID: team.InstitutionID},
	}
}

func toTeamSummaryResources(teams []domain.TeamSummary) []*teamSummaryResource {
	resources := make([]*teamSummaryResource, 0, len(teams))
	for _, team := range teams {
		resources = append(resources, toTeamSummaryResource(team))
	}
	return resources
}

func toTeamResources(teams []domain.Team) []*teamResource {
	resources := make([]*teamResource, 0, len(teams))
	for _, team := range teams {
		resources = append(resources, toTeamResource(team))
	}
	return resources
}

func formatOptionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
