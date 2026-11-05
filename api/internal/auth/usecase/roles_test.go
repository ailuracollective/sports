package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func TestCreateRole(t *testing.T) {
	repo := &fakeRoleRepository{}
	role, err := NewRoles(repo, &fakePermissionRepository{}).Create(context.Background(), "", " Support ", " Help desk ")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if role.Name != "support" || role.Description != "Help desk" {
		t.Errorf("role = %+v, want normalized values", role)
	}
}

func TestUpdateBuiltInRoleCannotBeRenamed(t *testing.T) {
	repo := &fakeRoleRepository{byID: domain.Role{ID: "role-admin", Name: domain.RoleAdminName}}

	_, err := NewRoles(repo, &fakePermissionRepository{}).Update(context.Background(), "role-admin", "superuser", "")
	if !errors.Is(err, ErrBuiltInRole) {
		t.Fatalf("Update() error = %v, want ErrBuiltInRole", err)
	}
	if len(repo.updated) != 0 {
		t.Errorf("updated = %d, want no write", len(repo.updated))
	}
}

func TestDeleteBuiltInRole(t *testing.T) {
	repo := &fakeRoleRepository{byID: domain.Role{ID: "role-user", Name: domain.RoleUserName}}

	if err := NewRoles(repo, &fakePermissionRepository{}).Delete(context.Background(), "role-user"); !errors.Is(err, ErrBuiltInRole) {
		t.Fatalf("Delete() error = %v, want ErrBuiltInRole", err)
	}
	if len(repo.deleted) != 0 {
		t.Errorf("deleted = %v, want no write", repo.deleted)
	}
}

func TestSetRolePermissionsRejectsUnknownIDs(t *testing.T) {
	repo := &fakeRoleRepository{byID: domain.Role{ID: "role-1", Name: "support"}}
	permissions := &fakePermissionRepository{permissions: []domain.Permission{{ID: "perm-1", Name: "users.list"}}}

	_, err := NewRoles(repo, permissions).SetPermissions(context.Background(), "role-1", []string{"perm-1", "ghost"})
	var unknown *UnknownReferencesError
	if !errors.As(err, &unknown) {
		t.Fatalf("SetPermissions() error = %v, want UnknownReferencesError", err)
	}
	if len(unknown.IDs) != 1 || unknown.IDs[0] != "ghost" {
		t.Errorf("unknown ids = %v, want [ghost]", unknown.IDs)
	}
	if len(repo.setPermissions) != 0 {
		t.Error("permissions were written despite the unknown id")
	}
}

func TestSetRolePermissionsSyncs(t *testing.T) {
	repo := &fakeRoleRepository{
		byID:            domain.Role{ID: "role-1", Name: "support"},
		rolePermissions: []domain.Permission{{ID: "perm-1", Name: "users.list"}},
	}
	permissions := &fakePermissionRepository{permissions: []domain.Permission{{ID: "perm-1", Name: "users.list"}}}

	got, err := NewRoles(repo, permissions).SetPermissions(context.Background(), "role-1", []string{"perm-1"})
	if err != nil {
		t.Fatalf("SetPermissions() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "perm-1" {
		t.Errorf("permissions = %+v, want the synced set", got)
	}
}
