// Package requests defines the HTTP request schemas for the athlete slice.
// Validation tags cover structure; the domain stays authoritative for dates
// and business rules.
package requests

import "github.com/ailuracollective/sports/api/internal/athlete/domain"

// CreateAthleteRequest is the JSON:API document that registers an athlete.
// The id is optional; when present it must be a UUID.
type CreateAthleteRequest struct {
	ID             string `jsonapi:"primary,athletes" json:"id" binding:"clientid"`
	Name           string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	DocumentNumber string `jsonapi:"attribute" json:"document_number" binding:"required,max=30"`
	Foreigner      bool   `jsonapi:"attribute" json:"foreigner"`
	BirthDate      string `jsonapi:"attribute" json:"birth_date" binding:"required"`
}

// NormalizeRequest trims the fields before validation.
func (r *CreateAthleteRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.DocumentNumber = domain.NormalizeText(r.DocumentNumber)
	r.BirthDate = domain.NormalizeText(r.BirthDate)
}

// UpdateAthleteRequest is the JSON:API document that patches an athlete.
// Omitted attributes keep their current value.
type UpdateAthleteRequest struct {
	ID             string  `jsonapi:"primary,athletes" json:"id" binding:"documentid"`
	Name           string  `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
	DocumentNumber *string `jsonapi:"attribute" json:"document_number" binding:"omitempty"`
	Foreigner      *bool   `jsonapi:"attribute" json:"foreigner"`
	BirthDate      *string `jsonapi:"attribute" json:"birth_date" binding:"omitempty"`
}

// NormalizeRequest trims the fields before validation.
func (r *UpdateAthleteRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	if r.DocumentNumber != nil {
		trimmed := domain.NormalizeText(*r.DocumentNumber)
		r.DocumentNumber = &trimmed
	}
	if r.BirthDate != nil {
		trimmed := domain.NormalizeText(*r.BirthDate)
		r.BirthDate = &trimmed
	}
}

// BatchAthlete is one new identity in a batch registration.
type BatchAthlete struct {
	Name           string `json:"name" binding:"required,max=120"`
	DocumentNumber string `json:"document_number" binding:"required,max=30"`
	Foreigner      bool   `json:"foreigner"`
	BirthDate      string `json:"birth_date" binding:"required"`
}

// BatchAthleteRequest registers several new athletes, affiliates each one to
// the team's institution and adds them to the team roster.
type BatchAthleteRequest struct {
	TeamID    string         `jsonapi:"attribute" json:"team_id" binding:"required"`
	StartDate string         `jsonapi:"attribute" json:"start_date" binding:"required"`
	Athletes  []BatchAthlete `jsonapi:"attribute" json:"athletes" binding:"required,min=1,max=50,dive"`
}

// NormalizeRequest trims the fields before validation.
func (r *BatchAthleteRequest) NormalizeRequest() {
	r.TeamID = domain.NormalizeText(r.TeamID)
	r.StartDate = domain.NormalizeText(r.StartDate)
	for i := range r.Athletes {
		r.Athletes[i].Name = domain.NormalizeText(r.Athletes[i].Name)
		r.Athletes[i].DocumentNumber = domain.NormalizeText(r.Athletes[i].DocumentNumber)
		r.Athletes[i].BirthDate = domain.NormalizeText(r.Athletes[i].BirthDate)
	}
}

// AssignAffiliationRequest opens one institutional period for the athlete
// named by the URL.
type AssignAffiliationRequest struct {
	ID            string `jsonapi:"primary,affiliations" json:"id" binding:"clientid"`
	InstitutionID string `jsonapi:"attribute" json:"institution_id" binding:"required"`
	StartDate     string `jsonapi:"attribute" json:"start_date" binding:"required"`
}

// NormalizeRequest trims the fields before validation.
func (r *AssignAffiliationRequest) NormalizeRequest() {
	r.InstitutionID = domain.NormalizeText(r.InstitutionID)
	r.StartDate = domain.NormalizeText(r.StartDate)
}

// EndAffiliationRequest closes an open affiliation period at an explicit date.
type EndAffiliationRequest struct {
	EndDate string `jsonapi:"attribute" json:"end_date" binding:"required"`
}

// NormalizeRequest trims the field before validation.
func (r *EndAffiliationRequest) NormalizeRequest() {
	r.EndDate = domain.NormalizeText(r.EndDate)
}
