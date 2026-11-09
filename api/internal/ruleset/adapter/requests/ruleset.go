// Package requests defines the HTTP request schemas for the ruleset slice.
// Handlers bind these types; validation rules stay in their binding tags and
// the domain stays authoritative for the business rules.
package requests

import (
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// CapabilityValue is one capability parameter snapshot in a request document.
type CapabilityValue struct {
	Code       string         `json:"code" binding:"required,max=120"`
	Version    int            `json:"version" binding:"required,min=1"`
	Parameters map[string]any `json:"parameters" binding:"omitempty"`
}

// ModalityRef is the identifier of the modality a ruleset belongs to.
type ModalityRef struct {
	ID string `jsonapi:"primary,modalities"`
}

// CreateRulesetRequest is the JSON:API document that creates a regulation
// identity under the modality named by its relationship. Codes are immutable.
type CreateRulesetRequest struct {
	ID          string       `jsonapi:"primary,rulesets" json:"id" binding:"clientid"`
	Code        string       `jsonapi:"attribute" json:"code" binding:"required,max=64"`
	Name        string       `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	Description string       `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
	Modality    *ModalityRef `jsonapi:"relationship" json:"modality"`
}

// NormalizeRequest trims and lowercases the fields before validation.
func (r *CreateRulesetRequest) NormalizeRequest() {
	r.Code = domain.NormalizeCode(r.Code)
	r.Name = domain.NormalizeText(r.Name)
	r.Description = domain.NormalizeText(r.Description)
	if r.Modality != nil {
		r.Modality.ID = domain.NormalizeText(r.Modality.ID)
	}
}

// ModalityID returns the modality the document links to, or "" when absent.
func (r *CreateRulesetRequest) ModalityID() string {
	if r.Modality == nil {
		return ""
	}
	return r.Modality.ID
}

// CreateVersionRequest is the JSON:API document that starts a new draft
// revision of a ruleset.
type CreateVersionRequest struct {
	ID           string            `jsonapi:"primary,ruleset-versions" json:"id" binding:"clientid"`
	Capabilities []CapabilityValue `jsonapi:"attribute" json:"capabilities" binding:"omitempty"`
}

// NormalizeRequest trims capability codes before validation.
func (r *CreateVersionRequest) NormalizeRequest() {
	for i := range r.Capabilities {
		r.Capabilities[i].Code = domain.NormalizeCode(r.Capabilities[i].Code)
	}
}

// UpdateVersionRequest is the JSON:API document that replaces the parameters
// of a draft revision. The version attribute is the optimistic-concurrency
// counter the caller last read.
type UpdateVersionRequest struct {
	ID           string            `jsonapi:"primary,ruleset-versions" json:"id" binding:"documentid"`
	Version      int               `jsonapi:"attribute" json:"version" binding:"required,min=1"`
	Capabilities []CapabilityValue `jsonapi:"attribute" json:"capabilities" binding:"omitempty"`
}

// NormalizeRequest trims capability codes before validation.
func (r *UpdateVersionRequest) NormalizeRequest() {
	for i := range r.Capabilities {
		r.Capabilities[i].Code = domain.NormalizeCode(r.Capabilities[i].Code)
	}
}

// ToValues converts request snapshots to domain values.
func ToValues(values []CapabilityValue) []domain.CapabilityValue {
	out := make([]domain.CapabilityValue, 0, len(values))
	for _, value := range values {
		out = append(out, domain.CapabilityValue{
			Code:       value.Code,
			Version:    value.Version,
			Parameters: value.Parameters,
		})
	}
	return out
}
