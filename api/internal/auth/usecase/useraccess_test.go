package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

func TestSetUserRolesRejectsUnknownIDs(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1"}}
	roles := &fakeRoleRepository{roles: []domain.Role{{ID: "role-1", Name: "support"}}}
	access := &fakeUserAccessRepository{}

	_, err := NewUserAccess(users, roles, &fakePermissionRepository{}, access).
		SetRoles(context.Background(), "user-1", []string{"ghost"})
	var unknown *UnknownReferencesError
	if !errors.As(err, &unknown) {
		t.Fatalf("SetRoles() error = %v, want UnknownReferencesError", err)
	}
	if len(access.setRoleIDs) != 0 {
		t.Error("roles were written despite the unknown id")
	}
}

func TestSetUserRolesSyncs(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1"}}
	roles := &fakeRoleRepository{
		roles: []domain.Role{{ID: "role-1", Name: "support"}},
	}
	access := &fakeUserAccessRepository{roles: []domain.Role{{ID: "role-1", Name: "support"}}}

	got, err := NewUserAccess(users, roles, &fakePermissionRepository{}, access).
		SetRoles(context.Background(), "user-1", []string{"role-1"})
	if err != nil {
		t.Fatalf("SetRoles() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "role-1" {
		t.Errorf("roles = %+v, want the synced set", got)
	}
	if len(access.setRoleIDs) != 1 || access.setRoleIDs[0] != "role-1" {
		t.Errorf("written roles = %v, want [role-1]", access.setRoleIDs)
	}
}

func TestSetDirectPermissionsRejectsUnknownIDs(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1"}}
	permissions := &fakePermissionRepository{permissions: []domain.Permission{{ID: "perm-1"}}}
	access := &fakeUserAccessRepository{}

	_, err := NewUserAccess(users, &fakeRoleRepository{}, permissions, access).
		SetDirectPermissions(context.Background(), "user-1", []string{"ghost"})
	var unknown *UnknownReferencesError
	if !errors.As(err, &unknown) {
		t.Fatalf("SetDirectPermissions() error = %v, want UnknownReferencesError", err)
	}
	if len(access.setDirectIDs) != 0 {
		t.Error("permissions were written despite the unknown id")
	}
}

func TestUserPermissionsReturnsEffectiveSet(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1"}}
	access := &fakeUserAccessRepository{effective: []domain.Permission{{ID: "perm-1", Name: "users.list"}}}

	got, _, err := NewUserAccess(users, &fakeRoleRepository{}, &fakePermissionRepository{}, access).
		Permissions(context.Background(), "user-1", query.Page{Number: 1, Size: 10}, nil, nil)
	if err != nil {
		t.Fatalf("Permissions() error = %v", err)
	}
	if len(got) != 1 || got[0].Name != "users.list" {
		t.Errorf("permissions = %+v, want the effective set", got)
	}
}

func TestUserAccessUnknownAccount(t *testing.T) {
	users := &fakeUserRepository{idErr: errors.New("not found")}

	_, _, err := NewUserAccess(users, &fakeRoleRepository{}, &fakePermissionRepository{}, &fakeUserAccessRepository{}).
		Roles(context.Background(), "ghost", query.Page{Number: 1, Size: 10}, nil, nil)
	if err == nil {
		t.Fatal("Roles() error = nil, want the account lookup error")
	}
}
