package adapter

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// TestHasPermissionCoversExistenceAndGrant covers the single-query contract:
// an unknown account is ErrNotFound, a known account without the grant is
// false, and a direct or role grant is true.
func TestHasPermissionCoversExistenceAndGrant(t *testing.T) {
	db := newTestDB(t)
	users := NewUserRepository(db)
	access := NewUserAccessRepository(db)
	permissions := NewPermissionRepository(db)
	roles := NewRoleRepository(db)
	ctx := context.Background()

	user := domain.User{ID: "user-1", Email: "ada@example.com", Name: "Ada", PasswordHash: "hash"}
	if err := users.Create(ctx, user); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if allowed, err := access.HasPermission(ctx, "user-1", domain.PermissionUsersList); err != nil || allowed {
		t.Fatalf("HasPermission(no grant) = %v, %v; want false, nil", allowed, err)
	}
	if _, err := access.HasPermission(ctx, "missing", domain.PermissionUsersList); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("HasPermission(missing) err = %v, want apperr.ErrNotFound", err)
	}

	direct, err := permissions.ByName(ctx, domain.PermissionUsersList)
	if err != nil {
		t.Fatalf("permission lookup: %v", err)
	}
	if err := access.SetDirectPermissions(ctx, user.ID, []string{direct.ID}); err != nil {
		t.Fatalf("SetDirectPermissions() error = %v", err)
	}
	if allowed, err := access.HasPermission(ctx, user.ID, domain.PermissionUsersList); err != nil || !allowed {
		t.Fatalf("HasPermission(direct grant) = %v, %v; want true, nil", allowed, err)
	}

	role, err := roles.ByName(ctx, domain.RoleAdminName)
	if err != nil {
		t.Fatalf("role lookup: %v", err)
	}
	if err := access.SetDirectPermissions(ctx, user.ID, []string{direct.ID}); err != nil {
		t.Fatalf("SetDirectPermissions() error = %v", err)
	}
	second := domain.User{ID: "user-2", Email: "grace@example.com", Name: "Grace", PasswordHash: "hash"}
	if err := users.Create(ctx, second); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := access.AddRole(ctx, second.ID, role.ID); err != nil {
		t.Fatalf("AddRole() error = %v", err)
	}
	if allowed, err := access.HasPermission(ctx, second.ID, domain.PermissionUsersList); err != nil || !allowed {
		t.Fatalf("HasPermission(role grant) = %v, %v; want true, nil", allowed, err)
	}

}
