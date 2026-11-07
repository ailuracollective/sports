package requests

import (
	"strings"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

// CreatePermissionRequest is the JSON:API document that creates a permission.
type CreatePermissionRequest struct {
	ID          string `jsonapi:"primary,permissions" json:"id" binding:"clientid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"required,min=3,max=100,accessname"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest canonicalizes the access fields before validation.
func (r *CreatePermissionRequest) NormalizeRequest() {
	r.Name = domain.NormalizePermissionName(r.Name)
	r.Description = strings.TrimSpace(r.Description)
}

// UpdatePermissionRequest is the JSON:API document that patches a permission.
// Omitted attributes keep their current value, so the rules allow empty values.
type UpdatePermissionRequest struct {
	ID          string `jsonapi:"primary,permissions" json:"id" binding:"documentid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"omitempty,min=3,max=100,accessname"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest canonicalizes the access fields before validation.
func (r *UpdatePermissionRequest) NormalizeRequest() {
	r.Name = domain.NormalizePermissionName(r.Name)
	r.Description = strings.TrimSpace(r.Description)
}

// CreateRoleRequest is the JSON:API document that creates a role.
type CreateRoleRequest struct {
	ID          string `jsonapi:"primary,roles" json:"id" binding:"clientid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"required,min=3,max=100,accessname"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest canonicalizes the access fields before validation.
func (r *CreateRoleRequest) NormalizeRequest() {
	r.Name = domain.NormalizeRoleName(r.Name)
	r.Description = strings.TrimSpace(r.Description)
}

// UpdateRoleRequest is the JSON:API document that patches a role.
type UpdateRoleRequest struct {
	ID          string `jsonapi:"primary,roles" json:"id" binding:"documentid"`
	Name        string `jsonapi:"attribute" json:"name" binding:"omitempty,min=3,max=100,accessname"`
	Description string `jsonapi:"attribute" json:"description" binding:"omitempty,max=255"`
}

// NormalizeRequest canonicalizes the access fields before validation.
func (r *UpdateRoleRequest) NormalizeRequest() {
	r.Name = domain.NormalizeRoleName(r.Name)
	r.Description = strings.TrimSpace(r.Description)
}
