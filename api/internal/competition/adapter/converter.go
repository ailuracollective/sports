// Package adapter implements the competition HTTP and persistence adapters.
package adapter

import (
	"time"

	"github.com/ailuracollective/sports/api/internal/competition/domain"
)

func toSeasonModel(s domain.Season) seasonModel {
	return seasonModel{
		ID:               s.ID,
		Name:             s.Name,
		AgeReferenceDate: s.AgeReferenceDate,
		StartDate:        s.StartDate,
		EndDate:          s.EndDate,
		JuvenileMaxAge:   s.JuvenileMaxAge,
		CreatedAt:        s.CreatedAt.UTC(),
		UpdatedAt:        s.UpdatedAt.UTC(),
	}
}

func toSeasonDomain(m seasonModel) domain.Season {
	return domain.Season{
		ID:               m.ID,
		Name:             m.Name,
		AgeReferenceDate: m.AgeReferenceDate,
		StartDate:        m.StartDate,
		EndDate:          m.EndDate,
		JuvenileMaxAge:   m.JuvenileMaxAge,
		CreatedAt:        m.CreatedAt.UTC(),
		UpdatedAt:        m.UpdatedAt.UTC(),
	}
}

func toChampionshipModel(c domain.Championship) championshipModel {
	return championshipModel{
		ID:        c.ID,
		SeasonID:  c.SeasonID,
		Name:      c.Name,
		CreatedAt: c.CreatedAt.UTC(),
		UpdatedAt: c.UpdatedAt.UTC(),
	}
}

func toChampionshipDomain(m championshipModel) domain.Championship {
	return domain.Championship{
		ID:                m.ID,
		SeasonID:          m.SeasonID,
		Name:              m.Name,
		CompetitionsCount: m.CompetitionsCount,
		CreatedAt:         m.CreatedAt.UTC(),
		UpdatedAt:         m.UpdatedAt.UTC(),
	}
}

func toCompetitionModel(c domain.Competition) competitionModel {
	return competitionModel{
		ID:               c.ID,
		ChampionshipID:   c.ChampionshipID,
		ModalityID:       c.ModalityID,
		RulesetVersionID: c.RulesetVersionID,
		Name:             c.Name,
		Policy:           c.Policy,
		CreatedAt:        c.CreatedAt.UTC(),
		UpdatedAt:        c.UpdatedAt.UTC(),
	}
}

func toCompetitionDomain(m competitionModel) domain.Competition {
	return domain.Competition{
		ID:               m.ID,
		ChampionshipID:   m.ChampionshipID,
		ModalityID:       m.ModalityID,
		RulesetVersionID: m.RulesetVersionID,
		Name:             m.Name,
		Policy:           m.Policy,
		ModalityName:     m.ModalityName,
		RulesetCode:      m.RulesetCode,
		RulesetRevision:  m.RulesetRevision,
		RulesetState:     m.RulesetState,
		CreatedAt:        m.CreatedAt.UTC(),
		UpdatedAt:        m.UpdatedAt.UTC(),
	}
}

func toSeasonResource(s domain.Season) *seasonResource {
	return &seasonResource{
		ID:               s.ID,
		Name:             s.Name,
		AgeReferenceDate: s.AgeReferenceDate,
		StartDate:        s.StartDate,
		EndDate:          s.EndDate,
		JuvenileMaxAge:   s.JuvenileMaxAge,
		CreatedAt:        s.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        s.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toSeasonResources(ss []domain.Season) []*seasonResource {
	out := make([]*seasonResource, 0, len(ss))
	for _, s := range ss {
		out = append(out, toSeasonResource(s))
	}
	return out
}

func toChampionshipResource(c domain.Championship) *championshipResource {
	return &championshipResource{
		ID:                c.ID,
		Name:              c.Name,
		CompetitionsCount: c.CompetitionsCount,
		CreatedAt:         c.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:         c.UpdatedAt.UTC().Format(time.RFC3339),
		Season:            &seasonRef{ID: c.SeasonID},
	}
}

func toChampionshipResources(cs []domain.Championship) []*championshipResource {
	out := make([]*championshipResource, 0, len(cs))
	for _, c := range cs {
		out = append(out, toChampionshipResource(c))
	}
	return out
}

func toCompetitionResource(c domain.Competition) *competitionResource {
	return &competitionResource{
		ID:               c.ID,
		Name:             c.Name,
		ModalityID:       c.ModalityID,
		ModalityName:     c.ModalityName,
		RulesetVersionID: c.RulesetVersionID,
		RulesetCode:      c.RulesetCode,
		RulesetRevision:  c.RulesetRevision,
		RulesetState:     c.RulesetState,
		Policy:           c.Policy,
		CreatedAt:        c.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        c.UpdatedAt.UTC().Format(time.RFC3339),
		Championship:     &championshipRef{ID: c.ChampionshipID},
	}
}

func toCompetitionResources(cs []domain.Competition) []*competitionResource {
	out := make([]*competitionResource, 0, len(cs))
	for _, c := range cs {
		out = append(out, toCompetitionResource(c))
	}
	return out
}

var _ = time.Now
