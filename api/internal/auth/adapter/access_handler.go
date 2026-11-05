package adapter

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// AccessHandler serves the administration endpoints for permissions, roles and
// account assignments.
type AccessHandler struct {
	permissions *usecase.Permissions
	roles       *usecase.Roles
	userAccess  *usecase.UserAccess
	getUser     *usecase.GetUser
}

// AccessDependencies are the use cases behind the administration handlers.
type AccessDependencies struct {
	Permissions *usecase.Permissions
	Roles       *usecase.Roles
	UserAccess  *usecase.UserAccess
	GetUser     *usecase.GetUser
}

// NewAccessHandler wires the administration handlers with their use cases.
func NewAccessHandler(deps AccessDependencies) *AccessHandler {
	return &AccessHandler{
		permissions: deps.Permissions,
		roles:       deps.Roles,
		userAccess:  deps.UserAccess,
		getUser:     deps.GetUser,
	}
}

// permissionRequest is the JSON:API document that creates or updates a
// permission.
type permissionRequest struct {
	ID          string `jsonapi:"primary,permissions"`
	Name        string `jsonapi:"attribute" json:"name"`
	Description string `jsonapi:"attribute" json:"description"`
}

// roleRequest is the JSON:API document that creates or updates a role.
type roleRequest struct {
	ID          string `jsonapi:"primary,roles"`
	Name        string `jsonapi:"attribute" json:"name"`
	Description string `jsonapi:"attribute" json:"description"`
}

// ListPermissions handles GET /api/admin/permissions.
func (h *AccessHandler) ListPermissions(c *gin.Context) {
	permissions, err := h.permissions.List(c.Request.Context())
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toPermissionResources(permissions))
}

// GetPermission handles GET /api/admin/permissions/:id.
func (h *AccessHandler) GetPermission(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	permission, err := h.permissions.Get(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toPermissionResource(permission))
}

// CreatePermission handles POST /api/admin/permissions.
func (h *AccessHandler) CreatePermission(c *gin.Context) {
	var document permissionRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}
	if !web.CheckClientID(c, document.ID) {
		return
	}

	permission, err := h.permissions.Create(c.Request.Context(), document.ID, document.Name, document.Description)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toPermissionResource(permission))
}

// UpdatePermission handles PATCH /api/admin/permissions/:id. Omitted or empty
// attributes keep their current value.
func (h *AccessHandler) UpdatePermission(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}

	var document permissionRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}

	permission, err := h.permissions.Update(c.Request.Context(), id, document.Name, document.Description)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusOK, toPermissionResource(permission))
}

// DeletePermission handles DELETE /api/admin/permissions/:id.
func (h *AccessHandler) DeletePermission(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	if err := h.permissions.Delete(c.Request.Context(), id); err != nil {
		accessError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ListRoles handles GET /api/admin/roles.
func (h *AccessHandler) ListRoles(c *gin.Context) {
	roles, err := h.roles.List(c.Request.Context())
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toRoleResources(roles))
}

// GetRole handles GET /api/admin/roles/:id.
func (h *AccessHandler) GetRole(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	role, err := h.roles.Get(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toRoleResource(role))
}

// CreateRole handles POST /api/admin/roles.
func (h *AccessHandler) CreateRole(c *gin.Context) {
	var document roleRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}
	if !web.CheckClientID(c, document.ID) {
		return
	}

	role, err := h.roles.Create(c.Request.Context(), document.ID, document.Name, document.Description)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toRoleResource(role))
}

// UpdateRole handles PATCH /api/admin/roles/:id. Omitted or empty attributes
// keep their current value; built-in roles cannot be renamed.
func (h *AccessHandler) UpdateRole(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}

	var document roleRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}

	role, err := h.roles.Update(c.Request.Context(), id, document.Name, document.Description)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusOK, toRoleResource(role))
}

// DeleteRole handles DELETE /api/admin/roles/:id.
func (h *AccessHandler) DeleteRole(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	if err := h.roles.Delete(c.Request.Context(), id); err != nil {
		accessError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// RolePermissions handles GET /api/admin/roles/:id/permissions.
func (h *AccessHandler) RolePermissions(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	permissions, err := h.roles.Permissions(c.Request.Context(), id)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusOK, toPermissionResources(permissions))
}

// SyncRolePermissions handles PUT /api/admin/roles/:id/permissions. The
// document lists every permission the role must grant.
func (h *AccessHandler) SyncRolePermissions(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	permissionIDs, err := web.DecodeToMany(c, "permissions")
	if err != nil {
		web.DecodeError(c, err)
		return
	}
	permissions, err := h.roles.SetPermissions(c.Request.Context(), id, permissionIDs)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusOK, toPermissionResources(permissions))
}

// GetUser handles GET /api/admin/users/:id.
func (h *AccessHandler) GetUser(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	user, err := h.getUser.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toUserResource(user))
}

// UserRoles handles GET /api/admin/users/:id/roles.
func (h *AccessHandler) UserRoles(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	roles, err := h.userAccess.Roles(c.Request.Context(), id)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusOK, toRoleResources(roles))
}

// SyncUserRoles handles PUT /api/admin/users/:id/roles. The document lists
// every role the account must keep.
func (h *AccessHandler) SyncUserRoles(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	roleIDs, err := web.DecodeToMany(c, "roles")
	if err != nil {
		web.DecodeError(c, err)
		return
	}
	roles, err := h.userAccess.SetRoles(c.Request.Context(), id, roleIDs)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusOK, toRoleResources(roles))
}

// UserPermissions handles GET /api/admin/users/:id/permissions and returns the
// effective permissions: direct grants plus every assigned role.
func (h *AccessHandler) UserPermissions(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	permissions, err := h.userAccess.Permissions(c.Request.Context(), id)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusOK, toPermissionResources(permissions))
}

// SyncUserPermissions handles PUT /api/admin/users/:id/permissions. The
// document replaces the direct grants; role-derived permissions stay.
func (h *AccessHandler) SyncUserPermissions(c *gin.Context) {
	id, ok := accessID(c)
	if !ok {
		return
	}
	permissionIDs, err := web.DecodeToMany(c, "permissions")
	if err != nil {
		web.DecodeError(c, err)
		return
	}
	permissions, err := h.userAccess.SetDirectPermissions(c.Request.Context(), id, permissionIDs)
	if err != nil {
		accessError(c, err)
		return
	}
	web.JSONAPI(c, http.StatusOK, toPermissionResources(permissions))
}

// accessID returns the UUID in the :id parameter or writes a 404.
func accessID(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		web.Error(c, http.StatusNotFound, "Resource not found.", "not_found")
		return "", false
	}
	return id, true
}

// accessError writes the JSON:API error for an administration use case.
func accessError(c *gin.Context, err error) {
	var unknown *usecase.UnknownReferencesError
	switch {
	case errors.As(err, &unknown):
		web.ErrorWithPointer(c, http.StatusUnprocessableEntity, "/data",
			"Unknown "+unknown.Kind+" ids: "+strings.Join(unknown.IDs, ", ")+".", "invalid_relationship")
	case errors.Is(err, usecase.ErrBuiltInRole):
		web.Error(c, http.StatusConflict, "Built-in roles cannot be renamed or deleted.", "built_in_role")
	default:
		web.ServiceError(c, err, nil)
	}
}
