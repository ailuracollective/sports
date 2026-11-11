package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// ErrBuiltInRole reports a rename or delete of a seeded role.
var ErrBuiltInRole = errors.New("built-in role")

// UnknownReferencesError reports relationship ids that match no resource.
type UnknownReferencesError struct {
	Kind string
	IDs  []string
}

// Error implements the error interface.
func (e *UnknownReferencesError) Error() string {
	return fmt.Sprintf("unknown %s ids: %s", e.Kind, strings.Join(e.IDs, ", "))
}

// Roles manages roles and the permissions each role grants.
type Roles struct {
	roles       RoleRepository
	permissions PermissionRepository
	now         func() time.Time
}

// NewRoles wires the role use cases.
func NewRoles(roles RoleRepository, permissions PermissionRepository) *Roles {
	return &Roles{roles: roles, permissions: permissions, now: time.Now}
}

// List returns one page of roles in the requested order.
func (r *Roles) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Role, int, error) {
	return r.roles.List(ctx, page, sorts, filters)
}

// Get returns the role with the given id.
func (r *Roles) Get(ctx context.Context, id string) (domain.Role, error) {
	return r.roles.ByID(ctx, id)
}

// Create validates and stores a role.
func (r *Roles) Create(ctx context.Context, id, name, description string) (domain.Role, error) {
	name = domain.NormalizeRoleName(name)
	description = strings.TrimSpace(description)
	if err := domain.ValidateRole(name, description); err != nil {
		return domain.Role{}, err
	}
	if id == "" {
		id = uuid.NewString()
	}
	now := r.now().UTC()
	role := domain.Role{
		ID:          id,
		Name:        name,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := r.roles.Create(ctx, role); err != nil {
		return domain.Role{}, err
	}
	return role, nil
}

// Update changes the name and description of a role. Built-in roles keep their
// name; an empty name or description keeps the current value.
func (r *Roles) Update(ctx context.Context, id, name, description string) (domain.Role, error) {
	current, err := r.roles.ByID(ctx, id)
	if err != nil {
		return domain.Role{}, err
	}

	if name = domain.NormalizeRoleName(name); name != "" {
		if domain.IsBuiltInRole(current.Name) && name != current.Name {
			return domain.Role{}, ErrBuiltInRole
		}
		current.Name = name
	}
	if description = strings.TrimSpace(description); description != "" {
		current.Description = description
	}
	if err := domain.ValidateRole(current.Name, current.Description); err != nil {
		return domain.Role{}, err
	}

	current.UpdatedAt = r.now().UTC()
	if err := r.roles.Update(ctx, current); err != nil {
		return domain.Role{}, err
	}
	return current, nil
}

// Delete removes a role and every assignment that references it. Built-in
// roles cannot be deleted.
func (r *Roles) Delete(ctx context.Context, id string) error {
	role, err := r.roles.ByID(ctx, id)
	if err != nil {
		return err
	}
	if domain.IsBuiltInRole(role.Name) {
		return ErrBuiltInRole
	}
	return r.roles.Delete(ctx, id)
}

// Permissions returns one page of the permissions granted by a role.
func (r *Roles) Permissions(ctx context.Context, roleID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Permission, int, error) {
	if _, err := r.roles.ByID(ctx, roleID); err != nil {
		return nil, 0, err
	}
	return r.roles.Permissions(ctx, roleID, page, sorts, filters)
}

// SetPermissions replaces every permission of a role and returns the new set.
// Unknown permission ids become an UnknownReferencesError.
func (r *Roles) SetPermissions(ctx context.Context, roleID string, permissionIDs []string) ([]domain.Permission, error) {
	if _, err := r.roles.ByID(ctx, roleID); err != nil {
		return nil, err
	}
	known, _, err := r.permissions.List(ctx, query.Page{Number: 1, Size: collectionPageSize}, nil, nil)
	if err != nil {
		return nil, err
	}
	if unknown := unknownIDs(permissionIDs, known, func(permission domain.Permission) string { return permission.ID }); len(unknown) > 0 {
		return nil, &UnknownReferencesError{Kind: "permission", IDs: unknown}
	}
	if err := r.roles.SetPermissions(ctx, roleID, permissionIDs); err != nil {
		return nil, err
	}
	permissions, _, err := r.roles.Permissions(ctx, roleID, query.Page{Number: 1, Size: collectionPageSize}, nil, nil)
	if err != nil {
		return nil, err
	}
	return permissions, nil
}

// unknownIDs returns the requested ids missing from the known resources.
func unknownIDs[T any](requested []string, known []T, id func(T) string) []string {
	available := make(map[string]bool, len(known))
	for _, item := range known {
		available[id(item)] = true
	}

	var unknown []string
	seen := make(map[string]bool, len(requested))
	for _, want := range requested {
		if want == "" || available[want] || seen[want] {
			continue
		}
		seen[want] = true
		unknown = append(unknown, want)
	}
	return unknown
}
