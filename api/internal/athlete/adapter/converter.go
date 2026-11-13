// Package adapter implements the athlete HTTP handlers and repositories.
package adapter

import (
	"time"

	"github.com/ailuracollective/sports/api/internal/athlete/domain"
)

func toAthleteModel(athlete domain.Athlete) athleteModel {
	return athleteModel{
		ID:             athlete.ID,
		FirstName:      athlete.FirstName,
		LastName:       athlete.LastName,
		DocumentNumber: athlete.DocumentNumber,
		Foreigner:      athlete.Foreigner,
		BirthDate:      athlete.BirthDate,
		PhotoUpdatedAt: athlete.PhotoUpdatedAt,
		CreatedAt:      athlete.CreatedAt,
		UpdatedAt:      athlete.UpdatedAt,
	}
}

func toAthleteDomain(model athleteModel) domain.Athlete {
	return domain.Athlete{
		ID:             model.ID,
		FirstName:      model.FirstName,
		LastName:       model.LastName,
		DocumentNumber: model.DocumentNumber,
		Foreigner:      model.Foreigner,
		BirthDate:      model.BirthDate,
		PhotoUpdatedAt: model.PhotoUpdatedAt,
		CreatedAt:      model.CreatedAt,
		UpdatedAt:      model.UpdatedAt,
	}
}

func toAthleteSummaryDomain(model athleteSummaryModel) domain.AthleteSummary {
	return domain.AthleteSummary{
		Athlete: domain.Athlete{
			ID:             model.ID,
			FirstName:      model.FirstName,
			LastName:       model.LastName,
			DocumentNumber: model.DocumentNumber,
			Foreigner:      model.Foreigner,
			BirthDate:      model.BirthDate,
			PhotoUpdatedAt: model.PhotoUpdatedAt,
			CreatedAt:      model.CreatedAt,
			UpdatedAt:      model.UpdatedAt,
		},
		InstitutionID:   model.InstitutionID,
		InstitutionName: model.InstitutionName,
		TeamID:          model.TeamID,
		TeamName:        model.TeamName,
	}
}

func toAffiliationModel(affiliation domain.Affiliation) affiliationModel {
	return affiliationModel{
		ID:            affiliation.ID,
		AthleteID:     affiliation.AthleteID,
		InstitutionID: affiliation.InstitutionID,
		StartDate:     affiliation.StartDate,
		EndDate:       affiliation.EndDate,
		CreatedAt:     affiliation.CreatedAt,
		UpdatedAt:     affiliation.UpdatedAt,
	}
}

func toAffiliationDomain(model affiliationModel) domain.Affiliation {
	return domain.Affiliation{
		ID:            model.ID,
		AthleteID:     model.AthleteID,
		InstitutionID: model.InstitutionID,
		StartDate:     model.StartDate,
		EndDate:       model.EndDate,
		CreatedAt:     model.CreatedAt,
		UpdatedAt:     model.UpdatedAt,
	}
}

func toAthleteResource(athlete domain.Athlete) *athleteResource {
	return &athleteResource{
		ID:             athlete.ID,
		FirstName:      athlete.FirstName,
		LastName:       athlete.LastName,
		Name:           athlete.FullName(),
		DocumentNumber: athlete.DocumentNumber,
		Foreigner:      athlete.Foreigner,
		BirthDate:      athlete.BirthDate,
		PhotoUpdatedAt: formatOptionalTime(athlete.PhotoUpdatedAt),
		CreatedAt:      athlete.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:      athlete.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toAthleteResources(athletes []domain.Athlete) []*athleteResource {
	resources := make([]*athleteResource, 0, len(athletes))
	for _, athlete := range athletes {
		resources = append(resources, toAthleteResource(athlete))
	}
	return resources
}

func toAthleteSummaryResource(athlete domain.AthleteSummary) *athleteSummaryResource {
	resource := &athleteSummaryResource{
		ID:              athlete.ID,
		FirstName:       athlete.FirstName,
		LastName:        athlete.LastName,
		Name:            athlete.FullName(),
		DocumentNumber:  athlete.DocumentNumber,
		Foreigner:       athlete.Foreigner,
		BirthDate:       athlete.BirthDate,
		PhotoUpdatedAt:  formatOptionalTime(athlete.PhotoUpdatedAt),
		InstitutionID:   athlete.InstitutionID,
		InstitutionName: athlete.InstitutionName,
		TeamID:          athlete.TeamID,
		TeamName:        athlete.TeamName,
		CreatedAt:       athlete.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:       athlete.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if athlete.InstitutionID != "" {
		resource.Institution = &institutionRef{ID: athlete.InstitutionID}
	}
	if athlete.TeamID != "" {
		resource.Team = &teamRef{ID: athlete.TeamID}
	}
	return resource
}

func toAthleteSummaryResources(athletes []domain.AthleteSummary) []*athleteSummaryResource {
	resources := make([]*athleteSummaryResource, 0, len(athletes))
	for _, athlete := range athletes {
		resources = append(resources, toAthleteSummaryResource(athlete))
	}
	return resources
}

func toAffiliationResource(affiliation domain.Affiliation) *affiliationResource {
	return &affiliationResource{
		ID:          affiliation.ID,
		StartDate:   affiliation.StartDate,
		EndDate:     affiliation.EndDate,
		CreatedAt:   affiliation.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   affiliation.UpdatedAt.UTC().Format(time.RFC3339),
		Athlete:     &athleteRef{ID: affiliation.AthleteID},
		Institution: &institutionRef{ID: affiliation.InstitutionID},
	}
}

func toAffiliationResources(affiliations []domain.Affiliation) []*affiliationResource {
	resources := make([]*affiliationResource, 0, len(affiliations))
	for _, affiliation := range affiliations {
		resources = append(resources, toAffiliationResource(affiliation))
	}
	return resources
}

func formatOptionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
