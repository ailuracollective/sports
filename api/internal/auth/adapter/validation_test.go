package adapter

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestLoginKeepsCredentialFailuresUnauthorized(t *testing.T) {
	router := newTestRouter(t)

	for _, body := range []string{
		loginDocument("", ""),
		loginDocument("not-an-email", ""),
		loginDocument("not-an-email", "supersecret"),
	} {
		rec := doRequest(t, router, http.MethodPost, "/api/auth/login", body, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusUnauthorized, rec.Body)
		}
		document := decodeErrors(t, rec)
		if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_credentials" {
			t.Fatalf("errors = %+v, want invalid_credentials", document.Errors)
		}
	}
}

func TestRegisterRejectsWrongAttributeType(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/register",
		`{"data":{"type":"users","attributes":{"email":123,"name":"Ada","password":"supersecret"}}}`, "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "invalid_document" {
		t.Fatalf("errors = %+v, want invalid_document", document.Errors)
	}
}

func TestRegisterInvalidInputDoesNotCreateAccount(t *testing.T) {
	router := newTestRouter(t)

	rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("nope", "", "short"), "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusUnprocessableEntity, rec.Body)
	}

	if _, err := router.users.ByEmail(context.Background(), "nope"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("ByEmail(nope) error = %v, want ErrNotFound", err)
	}
}

func TestForgotPasswordRequiresAnEmail(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/password/forgot",
		forgotPasswordDocument(""), "")

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusUnprocessableEntity, rec.Body)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_attribute" {
		t.Fatalf("errors = %+v, want invalid_attribute", document.Errors)
	}
	if source := document.Errors[0].Source; source == nil || source.Pointer != "/data/attributes/email" {
		t.Fatalf("source = %+v, want /data/attributes/email", source)
	}
}

func TestResetPasswordKeepsMissingTokenAsInvalidToken(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/password/reset",
		resetPasswordDocument("", "brandnewsecret"), "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "invalid_reset_token" {
		t.Fatalf("errors = %+v, want invalid_reset_token", document.Errors)
	}
}

func TestAdminCreateNormalizesAndValidatesAccessNames(t *testing.T) {
	router := newTestRouter(t)
	token := newAdminToken(t, router)

	rec := doRequest(t, router, http.MethodPost, "/api/admin/permissions",
		`{"data":{"type":"permissions","attributes":{"name":"  Reports.Read  ","description":"  Read reports  "}}}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
	}
	created := decodeResource(t, rec)
	if got, want := created.Data.Attributes["name"], "reports.read"; got != want {
		t.Errorf("name = %v, want the normalized %q", got, want)
	}
	if got, want := created.Data.Attributes["description"], "Read reports"; got != want {
		t.Errorf("description = %v, want the trimmed %q", got, want)
	}

	before := len(decodeCollection(t, doRequest(t, router, http.MethodGet, "/api/admin/permissions", "", token)).Data)
	rec = doRequest(t, router, http.MethodPost, "/api/admin/permissions",
		`{"data":{"type":"permissions","attributes":{"description":"no name"}}}`, token)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing name status = %d, want %d (body %s)", rec.Code, http.StatusUnprocessableEntity, rec.Body)
	}
	if source := decodeErrors(t, rec).Errors[0].Source; source == nil || source.Pointer != "/data/attributes/name" {
		t.Fatalf("source = %+v, want /data/attributes/name", source)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/admin/permissions",
		`{"data":{"type":"permissions","attributes":{"name":"1bad"}}}`, token)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid name status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	document := decodeErrors(t, rec)
	if source := document.Errors[0].Source; source == nil || source.Pointer != "/data/attributes/name" {
		t.Fatalf("source = %+v, want /data/attributes/name", source)
	}
	if got, want := document.Errors[0].Detail, "must start with a letter and contain only lowercase letters, digits, dots, underscores or hyphens"; got != want {
		t.Errorf("detail = %q, want %q", got, want)
	}
	after := len(decodeCollection(t, doRequest(t, router, http.MethodGet, "/api/admin/permissions", "", token)).Data)
	if after != before {
		t.Errorf("permissions = %d after invalid create, want %d", after, before)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/admin/permissions",
		`{"data":{"type":"permissions","id":"not-a-uuid","attributes":{"name":"valid.name"}}}`, token)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid client id status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "invalid_id" {
		t.Fatalf("errors = %+v, want invalid_id", document.Errors)
	}
}

func TestAdminUpdateRequiresDocumentID(t *testing.T) {
	router := newTestRouter(t)
	token := newAdminToken(t, router)
	permissionID := createPermission(t, router, token, "reports.read")

	rec := doRequest(t, router, http.MethodPatch, "/api/admin/permissions/"+permissionID,
		`{"data":{"type":"permissions","attributes":{"description":"changed"}}}`, token)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing id status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "missing_id" {
		t.Fatalf("errors = %+v, want missing_id", document.Errors)
	}
	if source := document.Errors[0].Source; source == nil || source.Pointer != "/data/id" {
		t.Fatalf("source = %+v, want /data/id", source)
	}

	// A mismatched document id wins over invalid attributes, as it did before
	// validation was centralized.
	patch := `{"data":{"type":"permissions","id":"0195c0de-0000-7000-8000-000000000002","attributes":{"name":"1bad"}}}`
	rec = doRequest(t, router, http.MethodPatch, "/api/admin/permissions/"+permissionID, patch, token)
	if rec.Code != http.StatusConflict {
		t.Fatalf("mismatched id status = %d, want %d (body %s)", rec.Code, http.StatusConflict, rec.Body)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "id_mismatch" {
		t.Fatalf("errors = %+v, want id_mismatch", document.Errors)
	}

	// An empty attributes object is a valid no-op patch: omitted values keep
	// their current content.
	patch = fmt.Sprintf(`{"data":{"type":"permissions","id":%q,"attributes":{}}}`, permissionID)
	rec = doRequest(t, router, http.MethodPatch, "/api/admin/permissions/"+permissionID, patch, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("empty patch status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	if got, want := decodeResource(t, rec).Data.Attributes["name"], "reports.read"; got != want {
		t.Errorf("name after empty patch = %v, want %q", got, want)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/admin/roles",
		`{"data":{"type":"roles","attributes":{"name":"support"}}}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create role status = %d, want %d", rec.Code, http.StatusCreated)
	}
	roleID := decodeResource(t, rec).Data.ID

	rec = doRequest(t, router, http.MethodPatch, "/api/admin/roles/"+roleID,
		`{"data":{"type":"roles","attributes":{"description":"changed"}}}`, token)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("role missing id status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "missing_id" {
		t.Fatalf("role errors = %+v, want missing_id", document.Errors)
	}
}

func TestAdminPathIDInvalidIsNotFound(t *testing.T) {
	router := newTestRouter(t)
	token := newAdminToken(t, router)

	for _, path := range []string{
		"/api/admin/users/not-a-uuid",
		"/api/admin/permissions/not-a-uuid",
		"/api/admin/roles/not-a-uuid",
	} {
		rec := doRequest(t, router, http.MethodGet, path, "", token)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want %d (body %s)", path, rec.Code, http.StatusNotFound, rec.Body)
		}
		if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "not_found" {
			t.Fatalf("GET %s errors = %+v, want not_found", path, document.Errors)
		}
	}
}

func TestAdminRelationshipValidation(t *testing.T) {
	router := newTestRouter(t)
	token := newAdminToken(t, router)
	permissionID := createPermission(t, router, token, "reports.read")

	rec := doRequest(t, router, http.MethodPost, "/api/admin/roles",
		`{"data":{"type":"roles","attributes":{"name":"support"}}}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create role status = %d, want %d", rec.Code, http.StatusCreated)
	}
	roleID := decodeResource(t, rec).Data.ID

	assign := fmt.Sprintf(`{"data":[{"type":"permissions","id":%q}]}`, permissionID)
	if rec := doRequest(t, router, http.MethodPut, "/api/admin/roles/"+roleID+"/permissions", assign, token); rec.Code != http.StatusOK {
		t.Fatalf("assign status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}

	tests := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{name: "missing data", body: `{}`, status: http.StatusBadRequest, code: "invalid_document"},
		{name: "wrong type", body: fmt.Sprintf(`{"data":[{"type":"roles","id":%q}]}`, roleID), status: http.StatusConflict, code: "type_mismatch"},
		{name: "missing id", body: `{"data":[{"type":"permissions"}]}`, status: http.StatusBadRequest, code: "invalid_identifier"},
		{name: "too many ids", body: manyPermissionIDs(101), status: http.StatusBadRequest, code: "invalid_document"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, router, http.MethodPut, "/api/admin/roles/"+roleID+"/permissions", tt.body, token)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.status, rec.Body)
			}
			if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != tt.code {
				t.Fatalf("errors = %+v, want %s", document.Errors, tt.code)
			}
		})
	}

	rec = doRequest(t, router, http.MethodGet, "/api/admin/roles/"+roleID+"/permissions", "", token)
	if permissions := decodeCollection(t, rec); len(permissions.Data) != 1 || permissions.Data[0].ID != permissionID {
		t.Fatalf("permissions after invalid documents = %+v, want the original grant", permissions.Data)
	}

	rec = doRequest(t, router, http.MethodPut, "/api/admin/roles/"+roleID+"/permissions", `{"data":[]}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("clear status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	if permissions := decodeCollection(t, rec); len(permissions.Data) != 0 {
		t.Fatalf("permissions after clear = %+v, want empty", permissions.Data)
	}
}

func manyPermissionIDs(count int) string {
	items := make([]string, count)
	for i := range items {
		items[i] = `{"type":"permissions","id":"0195c0de-0000-7000-8000-000000000001"}`
	}
	return `{"data":[` + strings.Join(items, ",") + `]}`
}
