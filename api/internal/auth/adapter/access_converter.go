// Package adapter implements the auth HTTP handlers and repositories.
package adapter

import (
	"github.com/ailuracollective/sports/api/internal/auth/adapter/mapping"
	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func toPermissionResource(permission domain.Permission) *permissionResource {
	return &permissionResource{
		ID:          permission.ID,
		Name:        permission.Name,
		Description: permission.Description,
		CreatedAt:   mapping.TimeRFC3339(permission.CreatedAt),
		UpdatedAt:   mapping.TimeRFC3339(permission.UpdatedAt),
	}
}

func toPermissionResources(permissions []domain.Permission) []*permissionResource {
	resources := make([]*permissionResource, 0, len(permissions))
	for _, permission := range permissions {
		resources = append(resources, toPermissionResource(permission))
	}
	return resources
}

func toRoleResource(role domain.Role) *roleResource {
	return &roleResource{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		CreatedAt:   mapping.TimeRFC3339(role.CreatedAt),
		UpdatedAt:   mapping.TimeRFC3339(role.UpdatedAt),
	}
}

func toRoleResources(roles []domain.Role) []*roleResource {
	resources := make([]*roleResource, 0, len(roles))
	for _, role := range roles {
		resources = append(resources, toRoleResource(role))
	}
	return resources
}
