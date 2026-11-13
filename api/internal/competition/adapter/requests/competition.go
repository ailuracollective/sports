// Package requests defines competition HTTP request schemas.
package requests

import (
	"github.com/ailuracollective/sports/api/internal/competition/domain"
)

// CreateSeasonRequest is part of the competition adapter.
type CreateSeasonRequest struct {
	ID               string `jsonapi:"primary,seasons" json:"id" binding:"clientid"`
	Name             string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	AgeReferenceDate string `jsonapi:"attribute" json:"age_reference_date" binding:"required"`
	StartDate        string `jsonapi:"attribute" json:"start_date" binding:"omitempty"`
	EndDate          string `jsonapi:"attribute" json:"end_date" binding:"omitempty"`
	JuvenileMaxAge   *int   `jsonapi:"attribute" json:"juvenile_max_age" binding:"omitempty,min=1,max=100"`
}

// NormalizeRequest is part of the competition adapter.
func (r *CreateSeasonRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.AgeReferenceDate = domain.NormalizeText(r.AgeReferenceDate)
	r.StartDate = domain.NormalizeText(r.StartDate)
	r.EndDate = domain.NormalizeText(r.EndDate)
}

// UpdateSeasonRequest is part of the competition adapter.
type UpdateSeasonRequest struct {
	ID               string `jsonapi:"primary,seasons" json:"id" binding:"documentid"`
	Name             string `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
	AgeReferenceDate string `jsonapi:"attribute" json:"age_reference_date" binding:"omitempty"`
	StartDate        string `jsonapi:"attribute" json:"start_date" binding:"omitempty"`
	EndDate          string `jsonapi:"attribute" json:"end_date" binding:"omitempty"`
	JuvenileMaxAge   *int   `jsonapi:"attribute" json:"juvenile_max_age" binding:"omitempty,min=1,max=100"`
}

// NormalizeRequest is part of the competition adapter.
func (r *UpdateSeasonRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.AgeReferenceDate = domain.NormalizeText(r.AgeReferenceDate)
	r.StartDate = domain.NormalizeText(r.StartDate)
	r.EndDate = domain.NormalizeText(r.EndDate)
}

// CreateChampionshipRequest is part of the competition adapter.
type CreateChampionshipRequest struct {
	ID   string `jsonapi:"primary,championships" json:"id" binding:"clientid"`
	Name string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
}

// NormalizeRequest is part of the competition adapter.
func (r *CreateChampionshipRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
}

// UpdateChampionshipRequest is part of the competition adapter.
type UpdateChampionshipRequest struct {
	ID   string `jsonapi:"primary,championships" json:"id" binding:"documentid"`
	Name string `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
}

// NormalizeRequest is part of the competition adapter.
func (r *UpdateChampionshipRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
}

// CreateCompetitionRequest is part of the competition adapter.
type CreateCompetitionRequest struct {
	ID               string `jsonapi:"primary,competitions" json:"id" binding:"clientid"`
	Name             string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	ModalityID       string `jsonapi:"attribute" json:"modality_id" binding:"required"`
	RulesetVersionID string `jsonapi:"attribute" json:"ruleset_version_id" binding:"required"`
	Policy           string `jsonapi:"attribute" json:"policy" binding:"omitempty"`
}

// NormalizeRequest is part of the competition adapter.
func (r *CreateCompetitionRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.ModalityID = domain.NormalizeText(r.ModalityID)
	r.RulesetVersionID = domain.NormalizeText(r.RulesetVersionID)
	r.Policy = domain.NormalizeText(r.Policy)
}

// UpdateCompetitionRequest is part of the competition adapter.
type UpdateCompetitionRequest struct {
	ID     string `jsonapi:"primary,competitions" json:"id" binding:"documentid"`
	Name   string `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
	Policy string `jsonapi:"attribute" json:"policy" binding:"omitempty"`
}

// NormalizeRequest is part of the competition adapter.
func (r *UpdateCompetitionRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Policy = domain.NormalizeText(r.Policy)
}
