package adapter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/query"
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

// TestPermissionListFilters covers the case-insensitive contains filter, the
// count of every match and sorting by an expression, which bun's Order would
// quote into an invalid identifier.
func TestPermissionListFilters(t *testing.T) {
	db := newTestDB(t)
	permissions := NewPermissionRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 11, 11, 9, 0, 0, 0, time.UTC)

	for _, permission := range []domain.Permission{
		{ID: "perm-alpha", Name: "alpha.thing", Description: "Alpha", CreatedAt: now, UpdatedAt: now},
		{ID: "perm-beta", Name: "beta.thing", Description: "Beta", CreatedAt: now, UpdatedAt: now},
	} {
		if err := permissions.Create(ctx, permission); err != nil {
			t.Fatalf("Create(%s) error = %v", permission.Name, err)
		}
	}

	page, total, err := permissions.List(ctx, query.Page{Number: 1, Size: 10}, nil,
		[]query.Filter{{Field: "name", Value: "ALPHA"}})
	if err != nil {
		t.Fatalf("List(filtered) error = %v", err)
	}
	if total != 1 || len(page) != 1 || page[0].Name != "alpha.thing" {
		t.Fatalf("List(filtered) = %+v of %d, want alpha.thing only", page, total)
	}

	page, total, err = permissions.List(ctx, query.Page{Number: 1, Size: 1}, nil,
		[]query.Filter{{Field: "name", Value: "thing"}})
	if err != nil {
		t.Fatalf("List(paged filter) error = %v", err)
	}
	if total != 2 || len(page) != 1 {
		t.Fatalf("List(paged filter) = %d rows of %d, want 1 of 2", len(page), total)
	}

	page, _, err = permissions.List(ctx, query.Page{Number: 1, Size: 10},
		[]query.Sort{{Field: "name", Desc: true}},
		[]query.Filter{{Field: "name", Value: "thing"}})
	if err != nil {
		t.Fatalf("List(sort name) error = %v", err)
	}
	if len(page) != 2 || page[0].Name != "beta.thing" {
		t.Fatalf("List(sort name desc) = %+v, want beta.thing first", page)
	}
}
