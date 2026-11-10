package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

type collectionDocument struct {
	Data []struct {
		Type       string         `json:"type"`
		ID         string         `json:"id"`
		Attributes map[string]any `json:"attributes"`
	} `json:"data"`
}

func decodeCollection(t *testing.T, rec *httptest.ResponseRecorder) collectionDocument {
	t.Helper()
	var document collectionDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	return document
}

// newAdminToken registers an account, logs it in and grants the built-in admin
// role, which carries every seeded permission.
func newAdminToken(t *testing.T, router *testServer) string {
	t.Helper()
	const email = "admin@example.com"

	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument(email, "Admin", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
	}
	token := loginAccessToken(t, router, email, "supersecret")

	admin, err := router.roles.ByName(context.Background(), domain.RoleAdminName)
	if err != nil {
		t.Fatalf("RoleByName() error = %v", err)
	}
	user, err := router.users.ByEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("ByEmail() error = %v", err)
	}
	if err := router.access.AddRole(context.Background(), user.ID, admin.ID); err != nil {
		t.Fatalf("AddRole() error = %v", err)
	}
	return token
}

// createPermission stores one permission through the admin API.
func createPermission(t *testing.T, router *testServer, token, name string) string {
	t.Helper()
	body := fmt.Sprintf(
		`{"data":{"type":"permissions","attributes":{"name":%q,"description":"test permission"}}}`, name)
	rec := doRequest(t, router, http.MethodPost, "/api/admin/permissions", body, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create permission %s status = %d, want %d (body %s)", name, rec.Code, http.StatusCreated, rec.Body)
	}
	return decodeResource(t, rec).Data.ID
}

func TestAdminPermissionsCRUD(t *testing.T) {
	router := newTestRouter(t)
	token := newAdminToken(t, router)

	rec := doRequest(t, router, http.MethodPost, "/api/admin/permissions",
		`{"data":{"type":"permissions","attributes":{"name":"reports.read","description":"Read reports"}}}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
	}
	created := decodeResource(t, rec)
	id := created.Data.ID
	if _, err := uuid.Parse(id); err != nil {
		t.Fatalf("id = %q, want a UUID", id)
	}
	if got, want := created.Data.Attributes["name"], "reports.read"; got != want {
		t.Errorf("name = %v, want %q", got, want)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/admin/permissions",
		`{"data":{"type":"permissions","attributes":{"name":"reports.read"}}}`, token)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want %d", rec.Code, http.StatusConflict)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/admin/permissions?page[size]=100", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", rec.Code, http.StatusOK)
	}
	list := decodeCollection(t, rec)
	if want := len(domain.Catalog()) + 1; len(list.Data) != want {
		t.Fatalf("permissions = %d, want %d", len(list.Data), want)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/admin/permissions/"+id, "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d", rec.Code, http.StatusOK)
	}

	patch := fmt.Sprintf(
		`{"data":{"type":"permissions","id":%q,"attributes":{"name":"reports.export","description":"Export reports"}}}`, id)
	rec = doRequest(t, router, http.MethodPatch, "/api/admin/permissions/"+id, patch, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	if got, want := decodeResource(t, rec).Data.Attributes["name"], "reports.export"; got != want {
		t.Errorf("patched name = %v, want %q", got, want)
	}

	invalid := fmt.Sprintf(`{"data":{"type":"permissions","id":%q,"attributes":{"name":"1bad"}}}`, id)
	rec = doRequest(t, router, http.MethodPatch, "/api/admin/permissions/"+id, invalid, token)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid patch status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	rec = doRequest(t, router, http.MethodDelete, "/api/admin/permissions/"+id, "", token)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	rec = doRequest(t, router, http.MethodGet, "/api/admin/permissions/"+id, "", token)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestAdminRoutesRequirePermission(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	token := loginAccessToken(t, router, "ada@example.com", "supersecret")

	for _, path := range []string{"/api/admin/users", "/api/admin/roles", "/api/admin/permissions"} {
		rec := doRequest(t, router, http.MethodGet, path, "", token)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("GET %s status = %d, want %d", path, rec.Code, http.StatusForbidden)
		}
		if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "forbidden" {
			t.Fatalf("GET %s errors = %+v, want forbidden", path, document.Errors)
		}
	}
}

func TestAdminRolesAndUserAssignments(t *testing.T) {
	router := newTestRouter(t)
	adminToken := newAdminToken(t, router)
	permissionID := createPermission(t, router, adminToken, "tickets.read")

	rec := doRequest(t, router, http.MethodPost, "/api/admin/roles",
		`{"data":{"type":"roles","attributes":{"name":"support","description":"Help desk"}}}`, adminToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create role status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
	}
	roleID := decodeResource(t, rec).Data.ID

	syncPermissions := fmt.Sprintf(`{"data":[{"type":"permissions","id":%q}]}`, permissionID)
	rec = doRequest(t, router, http.MethodPut, "/api/admin/roles/"+roleID+"/permissions", syncPermissions, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("sync role permissions status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	if permissions := decodeCollection(t, rec); len(permissions.Data) != 1 || permissions.Data[0].ID != permissionID {
		t.Fatalf("role permissions = %+v, want [%s]", permissions.Data, permissionID)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("agent@example.com", "Agent", "supersecret"), "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("register agent status = %d, want %d", rec.Code, http.StatusCreated)
	}
	agentID := decodeResource(t, rec).Data.ID

	assignRole := fmt.Sprintf(`{"data":[{"type":"roles","id":%q}]}`, roleID)
	rec = doRequest(t, router, http.MethodPut, "/api/admin/users/"+agentID+"/roles", assignRole, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("assign role status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/admin/users/"+agentID+"/permissions", "", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("effective permissions status = %d, want %d", rec.Code, http.StatusOK)
	}
	if permissions := decodeCollection(t, rec); len(permissions.Data) != 1 || permissions.Data[0].ID != permissionID {
		t.Fatalf("effective permissions = %+v, want the role permission", permissions.Data)
	}

	agentToken := loginAccessToken(t, router, "agent@example.com", "supersecret")
	rec = doRequest(t, router, http.MethodGet, "/api/admin/permissions", "", agentToken)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("agent admin status = %d, want %d", rec.Code, http.StatusForbidden)
	}

	unknownRole := fmt.Sprintf(`{"data":[{"type":"roles","id":%q}]}`, uuid.NewString())
	rec = doRequest(t, router, http.MethodPut, "/api/admin/users/"+agentID+"/roles", unknownRole, adminToken)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown role status = %d, want %d (body %s)", rec.Code, http.StatusUnprocessableEntity, rec.Body)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "invalid_relationship" {
		t.Fatalf("errors = %+v, want invalid_relationship", document.Errors)
	}

	adminRole, err := router.roles.ByName(context.Background(), domain.RoleAdminName)
	if err != nil {
		t.Fatalf("RoleByName() error = %v", err)
	}
	rec = doRequest(t, router, http.MethodDelete, "/api/admin/roles/"+adminRole.ID, "", adminToken)
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete built-in role status = %d, want %d", rec.Code, http.StatusConflict)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "built_in_role" {
		t.Fatalf("errors = %+v, want built_in_role", document.Errors)
	}

	if rec := doRequest(t, router, http.MethodDelete, "/api/admin/roles/"+roleID, "", adminToken); rec.Code != http.StatusNoContent {
		t.Fatalf("delete role status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func TestAdminUserAccessEndpoints(t *testing.T) {
	router := newTestRouter(t)
	adminToken := newAdminToken(t, router)

	rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("grace@example.com", "Grace", "supersecret"), "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	userID := decodeResource(t, rec).Data.ID

	rec = doRequest(t, router, http.MethodGet, "/api/admin/users/"+userID, "", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("get user status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := decodeResource(t, rec).Data.Attributes["email"], "grace@example.com"; got != want {
		t.Errorf("email = %v, want %q", got, want)
	}

	// Find the users.read permission id from the catalog.
	rec = doRequest(t, router, http.MethodGet, "/api/admin/permissions?page[size]=100", "", adminToken)
	var permissionID string
	for _, permission := range decodeCollection(t, rec).Data {
		if permission.Attributes["name"] == domain.PermissionUsersRead {
			permissionID = permission.ID
		}
	}
	if permissionID == "" {
		t.Fatal("users.read is missing from the catalog")
	}

	sync := fmt.Sprintf(`{"data":[{"type":"permissions","id":%q}]}`, permissionID)
	rec = doRequest(t, router, http.MethodPut, "/api/admin/users/"+userID+"/permissions", sync, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("sync user permissions status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	if permissions := decodeCollection(t, rec); len(permissions.Data) != 1 || permissions.Data[0].ID != permissionID {
		t.Fatalf("effective permissions = %+v, want the direct grant", permissions.Data)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/admin/users/"+userID+"/permissions", "", adminToken)
	if rec.Code != http.StatusOK || len(decodeCollection(t, rec).Data) != 1 {
		t.Fatalf("permissions after sync status = %d, want one permission", rec.Code)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/admin/users/"+uuid.NewString(), "", adminToken)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown user status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
