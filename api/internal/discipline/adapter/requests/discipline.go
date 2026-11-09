// Package requests defines the HTTP request schemas for the discipline slice.
// Handlers bind these types; validation rules stay in their binding tags and
// the domain stays authoritative for the business rules.
package requests

import (
	"github.com/ailuracollective/sports/api/internal/discipline/domain"
)

// CreateDisciplineRequest is the JSON:API document that creates a catalog
// entry. The id is optional; when present it must be a UUID.
type CreateDisciplineRequest struct {
	ID          string `jsonapi:"primary,disciplines" json:"id" binding:"clientid"`
	Code        string `jsonapi:"attribute" json:"code" binding:"required,max=64"`
	Name        string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest trims and lowercases the fields before validation.
func (r *CreateDisciplineRequest) NormalizeRequest() {
	r.Code = domain.NormalizeCode(r.Code)
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
}

// UpdateDisciplineRequest is the JSON:API document that patches a discipline.
// Omitted attributes keep their current value, so the rules allow empty
// values; the code never changes.
type UpdateDisciplineRequest struct {
	ID          string `jsonapi:"primary,disciplines" json:"id" binding:"documentid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest trims the fields before validation.
func (r *UpdateDisciplineRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
}

// CreateModalityRequest is the JSON:API document that creates a modality
// under the discipline named by the URL.
type CreateModalityRequest struct {
	ID          string `jsonapi:"primary,modalities" json:"id" binding:"clientid"`
	Code        string `jsonapi:"attribute" json:"code" binding:"required,max=64"`
	Name        string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest trims and lowercases the fields before validation.
func (r *CreateModalityRequest) NormalizeRequest() {
	r.Code = domain.NormalizeCode(r.Code)
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
}

// UpdateModalityRequest is the JSON:API document that patches a modality.
// Omitted attributes keep their current value, so the rules allow empty
// values; the code and the parent never change.
type UpdateModalityRequest struct {
	ID          string `jsonapi:"primary,modalities" json:"id" binding:"documentid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest trims the fields before validation.
func (r *UpdateModalityRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
}
