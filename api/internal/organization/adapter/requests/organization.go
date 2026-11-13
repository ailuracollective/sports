// Package requests defines the HTTP request schemas for the organization
// slice. Handlers bind these types; validation rules stay in their binding
// tags and the domain stays authoritative for the business rules.
package requests

import "github.com/ailuracollective/sports/api/internal/organization/domain"

// CreateNeighborhoodRequest is the JSON:API document that creates a
// neighborhood. The id is optional; when present it must be a UUID.
type CreateNeighborhoodRequest struct {
	ID          string `jsonapi:"primary,neighborhoods" json:"id" binding:"clientid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest trims the fields before validation.
func (r *CreateNeighborhoodRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
}

// UpdateNeighborhoodRequest is the JSON:API document that patches a
// neighborhood. Omitted attributes keep their current value.
type UpdateNeighborhoodRequest struct {
	ID          string `jsonapi:"primary,neighborhoods" json:"id" binding:"documentid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest trims the fields before validation.
func (r *UpdateNeighborhoodRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
}

// CreateInstitutionRequest is the JSON:API document that creates an
// institution. The id is optional; when present it must be a UUID. The
// neighborhood is required and refers to an existing neighborhood.
type CreateInstitutionRequest struct {
	ID             string `jsonapi:"primary,institutions" json:"id" binding:"clientid"`
	Name           string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	Description    string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
	NeighborhoodID string `jsonapi:"attribute" json:"neighborhood_id" binding:"required"`
}

// NormalizeRequest trims the fields before validation.
func (r *CreateInstitutionRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
	r.NeighborhoodID = domain.NormalizeText(r.NeighborhoodID)
}

// UpdateInstitutionRequest is the JSON:API document that patches an
// institution. Omitted attributes keep their current value. An omitted
// neighborhood keeps the current one; the neighborhood cannot be cleared.
type UpdateInstitutionRequest struct {
	ID             string  `jsonapi:"primary,institutions" json:"id" binding:"documentid"`
	Name           string  `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
	Description    string  `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
	NeighborhoodID *string `jsonapi:"attribute" json:"neighborhood_id" binding:"omitempty"`
}

// NormalizeRequest trims the fields before validation.
func (r *UpdateInstitutionRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
	if r.NeighborhoodID != nil {
		trimmed := domain.NormalizeText(*r.NeighborhoodID)
		r.NeighborhoodID = &trimmed
	}
}

// CreateTeamRequest is the JSON:API document that creates a team under the
// institution named by the URL.
type CreateTeamRequest struct {
	ID          string `jsonapi:"primary,teams" json:"id" binding:"clientid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest trims the fields before validation.
func (r *CreateTeamRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
}

// UpdateTeamRequest is the JSON:API document that patches a team. Omitted
// attributes keep their current value. The institution never changes.
type UpdateTeamRequest struct {
	ID          string `jsonapi:"primary,teams" json:"id" binding:"documentid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"omitempty,max=120"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest trims the fields before validation.
func (r *UpdateTeamRequest) NormalizeRequest() {
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
}

// MediaUploadRequest asks for a signed upload URL.
type MediaUploadRequest struct {
	ContentType string `jsonapi:"attribute" json:"content_type" binding:"required,max=100"`
	Size        int64  `jsonapi:"attribute" json:"size" binding:"required,gt=0"`
}

// NormalizeRequest trims the content type.
func (r *MediaUploadRequest) NormalizeRequest() {
	r.ContentType = domain.NormalizeText(r.ContentType)
}
