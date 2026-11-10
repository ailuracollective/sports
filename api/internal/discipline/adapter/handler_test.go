package adapter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/discipline/migrations"
	"github.com/ailuracollective/sports/api/internal/discipline/usecase"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// fakeAuthenticator always authenticates as one fixed account.
type fakeAuthenticator struct{ subject web.Subject }

func (f fakeAuthenticator) Authenticate(_ context.Context, _ string) (web.Subject, error) {
	return f.subject, nil
}

// fakeChecker grants or denies every permission.
type fakeChecker struct{ allowed bool }

func (f fakeChecker) HasPermission(_ context.Context, _, _ string) (bool, error) {
	return f.allowed, nil
}

type testServer struct {
	*gin.Engine
}

func newTestRouter(t *testing.T, allowed bool) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := sqlite.Migrate(context.Background(), db, migrations.Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	disciplines := NewDisciplineRepository(db)
	modalities := NewModalityRepository(db)
	handler := NewHandler(Dependencies{
		Disciplines:   usecase.NewCreateDiscipline(disciplines),
		List:          usecase.NewListDisciplines(disciplines),
		Get:           usecase.NewGetDiscipline(disciplines),
		Update:        usecase.NewUpdateDiscipline(disciplines),
		Deactivate:    usecase.NewDeactivateDiscipline(disciplines),
		CreateMod:     usecase.NewCreateModality(disciplines, modalities),
		ListMod:       usecase.NewListModalities(disciplines, modalities),
		GetMod:        usecase.NewGetModality(modalities),
		UpdateMod:     usecase.NewUpdateModality(modalities),
		DeactivateMod: usecase.NewDeactivateModality(modalities),
	})

	authn := fakeAuthenticator{subject: web.Subject{ID: uuid.NewString()}}
	checker := fakeChecker{allowed: allowed}

	r := gin.New()
	admin := r.Group("/api/admin", web.RequireAuth(authn))
	admin.GET("/disciplines", web.RequirePermission(checker, "disciplines.read"), handler.ListDisciplines)
	admin.POST("/disciplines", web.RequirePermission(checker, "disciplines.create"), handler.CreateDiscipline)
	admin.GET("/disciplines/:id", web.RequirePermission(checker, "disciplines.read"), handler.GetDiscipline)
	admin.PATCH("/disciplines/:id", web.RequirePermission(checker, "disciplines.update"), handler.UpdateDiscipline)
	admin.POST("/disciplines/:id/deactivate", web.RequirePermission(checker, "disciplines.deactivate"), handler.DeactivateDiscipline)
	admin.GET("/disciplines/:id/modalities", web.RequirePermission(checker, "modalities.read"), handler.ListModalities)
	admin.POST("/disciplines/:id/modalities", web.RequirePermission(checker, "modalities.create"), handler.CreateModality)
	admin.GET("/modalities/:id", web.RequirePermission(checker, "modalities.read"), handler.GetModality)
	admin.PATCH("/modalities/:id", web.RequirePermission(checker, "modalities.update"), handler.UpdateModality)
	admin.POST("/modalities/:id/deactivate", web.RequirePermission(checker, "modalities.deactivate"), handler.DeactivateModality)
	return &testServer{Engine: r}
}

func doRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader interface{ Read([]byte) (int, error) }
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", web.MediaType)
	req.Header.Set("Accept", web.MediaType)
	req.Header.Set("Authorization", "Bearer test-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

type resourceDocument struct {
	Data struct {
		Type       string         `json:"type"`
		ID         string         `json:"id"`
		Attributes map[string]any `json:"attributes"`
	} `json:"data"`
}

func decodeResource(t *testing.T, rec *httptest.ResponseRecorder) resourceDocument {
	t.Helper()
	var document resourceDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode document: %v\nbody: %s", err, rec.Body.String())
	}
	return document
}

func TestDisciplineLifecycle(t *testing.T) {
	server := newTestRouter(t, true)

	rec := doRequest(t, server, http.MethodPost, "/api/admin/disciplines",
		`{"data":{"type":"disciplines","attributes":{"code":"football","name":" Football ","description":" Association football "}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST disciplines status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	created := decodeResource(t, rec)
	if created.Data.Type != "disciplines" {
		t.Errorf("type = %q, want %q", created.Data.Type, "disciplines")
	}
	if created.Data.Attributes["name"] != "Football" {
		t.Errorf("name = %v, want normalized %q", created.Data.Attributes["name"], "Football")
	}
	id := created.Data.ID
	if id == "" {
		t.Fatal("created id is empty")
	}

	// Duplicate code conflicts.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/disciplines",
		`{"data":{"type":"disciplines","attributes":{"code":"football","name":"Football"}}}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("duplicate code status = %d, want %d", rec.Code, http.StatusConflict)
	}

	// Unknown id is not found.
	rec = doRequest(t, server, http.MethodGet, "/api/admin/disciplines/"+uuid.NewString(), "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown id status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	// Invalid code is a 422 with an attribute pointer.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/disciplines",
		`{"data":{"type":"disciplines","attributes":{"code":"F","name":"Football"}}}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid code status = %d, want %d: %s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "/data/attributes/code") {
		t.Errorf("error body lacks code pointer: %s", body)
	}
	if !strings.Contains(body, "invalid_attribute") {
		t.Errorf("error body lacks invalid_attribute code: %s", body)
	}
}

func TestDisciplineRequiresPermission(t *testing.T) {
	server := newTestRouter(t, false)
	rec := doRequest(t, server, http.MethodGet, "/api/admin/disciplines", "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("list without permission status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestDisciplineRequiresToken(t *testing.T) {
	server := newTestRouter(t, true)
	req := httptest.NewRequest(http.MethodGet, "/api/admin/disciplines", nil)
	req.Header.Set("Accept", web.MediaType)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("list without token status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestModalityLifecycle(t *testing.T) {
	server := newTestRouter(t, true)

	rec := doRequest(t, server, http.MethodPost, "/api/admin/disciplines",
		`{"data":{"type":"disciplines","attributes":{"code":"football","name":"Football"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST disciplines status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	disciplineID := decodeResource(t, rec).Data.ID

	rec = doRequest(t, server, http.MethodPost, "/api/admin/disciplines/"+disciplineID+"/modalities",
		`{"data":{"type":"modalities","attributes":{"code":"football-11","name":"11-a-side"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST modalities status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	modality := decodeResource(t, rec)
	if modality.Data.Attributes["code"] != "football-11" {
		t.Errorf("code = %v, want %q", modality.Data.Attributes["code"], "football-11")
	}
	modalityID := modality.Data.ID

	// PATCH updates the display name.
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/modalities/"+modalityID,
		`{"data":{"type":"modalities","id":"`+modalityID+`","attributes":{"name":"11v11"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH modality status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := decodeResource(t, rec).Data.Attributes["name"]; got != "11v11" {
		t.Errorf("name = %v, want %q", got, "11v11")
	}

	// PATCH with only the description keeps the name.
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/modalities/"+modalityID,
		`{"data":{"type":"modalities","id":"`+modalityID+`","attributes":{"description":"Outdoor"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH description status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	updated := decodeResource(t, rec)
	if got := updated.Data.Attributes["name"]; got != "11v11" {
		t.Errorf("name = %v, want kept %q", got, "11v11")
	}
	if got := updated.Data.Attributes["description"]; got != "Outdoor" {
		t.Errorf("description = %v, want %q", got, "Outdoor")
	}

	// PATCH with a mismatched document id is a conflict.
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/modalities/"+modalityID,
		`{"data":{"type":"modalities","id":"`+uuid.NewString()+`","attributes":{"name":"nope"}}}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("id mismatch status = %d, want %d", rec.Code, http.StatusConflict)
	}

	// POST under an unknown discipline is not found.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/disciplines/"+uuid.NewString()+"/modalities",
		`{"data":{"type":"modalities","attributes":{"code":"x-1","name":"X"}}}`)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown parent status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
