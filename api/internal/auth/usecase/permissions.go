package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// Permissions manages the permission catalog.
type Permissions struct {
	permissions PermissionRepository
	now         func() time.Time
}

// NewPermissions wires the permission use cases.
func NewPermissions(permissions PermissionRepository) *Permissions {
	return &Permissions{permissions: permissions, now: time.Now}
}

// List returns one page of permissions in the requested order.
func (p *Permissions) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Permission, int, error) {
	return p.permissions.List(ctx, page, sorts, filters)
}

// Get returns the permission with the given id.
func (p *Permissions) Get(ctx context.Context, id string) (domain.Permission, error) {
	return p.permissions.ByID(ctx, id)
}

// Create validates and stores a permission. An empty id generates a UUID; a
// duplicate name becomes apperr.ErrConflict.
func (p *Permissions) Create(ctx context.Context, id, name, description string) (domain.Permission, error) {
	name = domain.NormalizePermissionName(name)
	description = strings.TrimSpace(description)
	if err := domain.ValidatePermission(name, description); err != nil {
		return domain.Permission{}, err
	}
	if id == "" {
		id = uuid.NewString()
	}
	now := p.now().UTC()
	permission := domain.Permission{
		ID:          id,
		Name:        name,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := p.permissions.Create(ctx, permission); err != nil {
		return domain.Permission{}, err
	}
	return permission, nil
}

// Update changes the name and description of a permission. An empty name or
// description keeps the current value, which makes the HTTP PATCH forgiving of
// omitted attributes.
func (p *Permissions) Update(ctx context.Context, id, name, description string) (domain.Permission, error) {
	current, err := p.permissions.ByID(ctx, id)
	if err != nil {
		return domain.Permission{}, err
	}

	if name = domain.NormalizePermissionName(name); name != "" {
		current.Name = name
	}
	if description = strings.TrimSpace(description); description != "" {
		current.Description = description
	}
	if err := domain.ValidatePermission(current.Name, current.Description); err != nil {
		return domain.Permission{}, err
	}

	current.UpdatedAt = p.now().UTC()
	if err := p.permissions.Update(ctx, current); err != nil {
		return domain.Permission{}, err
	}
	return current, nil
}

// Delete removes the permission and every grant that references it.
func (p *Permissions) Delete(ctx context.Context, id string) error {
	return p.permissions.Delete(ctx, id)
}
