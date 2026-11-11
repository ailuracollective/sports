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

	"github.com/ailuracollective/sports/api/internal/discipline/adapter"
	"github.com/ailuracollective/sports/api/internal/discipline/migrations"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine/looplab"
	"github.com/ailuracollective/sports/api/internal/platform/web"
	rulemigrations "github.com/ailuracollective/sports/api/internal/ruleset/migrations"
	"github.com/ailuracollective/sports/api/internal/ruleset/usecase"
	"github.com/uptrace/bun/migrate"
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

type testServer struct{ *gin.Engine }

func newTestRouter(t *testing.T, allowed ...bool) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	merged := migrate.NewMigrations()
	for _, set := range []*migrate.Migrations{migrations.Migrations(), rulemigrations.Migrations()} {
		for _, m := range set.Sorted() {
			merged.Add(m)
		}
	}
	if err := sqlite.ValidateMigrations(merged); err != nil {
		t.Fatalf("validate migrations: %v", err)
	}
	if err := sqlite.Migrate(context.Background(), db, merged); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	registry := statemachine.NewRegistry()
	if err := registry.Register(adapterRulesetDefinition()); err != nil {
		t.Fatalf("register definition: %v", err)
	}
	registry.Freeze()
	machines, err := looplab.NewService(registry)
	if err != nil {
		t.Fatalf("state machines: %v", err)
	}

	// Seed one discipline, modality and ruleset through the real repositories.
	ctx := context.Background()
	disciplineRepo := adapter.NewDisciplineRepository(db)
	modalityRepo := adapter.NewModalityRepository(db)
	if err := disciplineRepo.Create(ctx, disciplineDomain()); err != nil {
		t.Fatalf("seed discipline: %v", err)
	}
	if err := modalityRepo.Create(ctx, modalityDomain()); err != nil {
		t.Fatalf("seed modality: %v", err)
	}

	catalog := newTestCatalog(t)
	rulesets := NewRulesetRepository(db)
	versions := NewVersionRepository(db)
	validate, err := usecase.NewValidateVersion(versions, catalog, machines)
	if err != nil {
		t.Fatalf("validate use case: %v", err)
	}
	publish, err := usecase.NewPublishVersion(versions, catalog, machines)
	if err != nil {
		t.Fatalf("publish use case: %v", err)
	}
	returnToDraft, err := usecase.NewReturnToDraft(versions, machines)
	if err != nil {
		t.Fatalf("return-to-draft use case: %v", err)
	}
	supersede, err := usecase.NewSupersedeVersion(versions, machines)
	if err != nil {
		t.Fatalf("supersede use case: %v", err)
	}
	handler := NewHandler(Dependencies{
		CreateRuleset: usecase.NewCreateRuleset(modalityRepo, rulesets),
		GetRuleset:    usecase.NewGetRuleset(rulesets),
		ListRulesets:  usecase.NewListRulesets(rulesets),
		CreateVersion: usecase.NewCreateDraftRevision(rulesets, versions, catalog),
		GetVersion:    usecase.NewGetVersion(versions),
		ListVersions:  usecase.NewListVersions(rulesets, versions),
		UpdateDraft:   usecase.NewUpdateDraft(versions, catalog),
		Validate:      validate,
		Publish:       publish,
		ReturnToDraft: returnToDraft,
		Supersede:     supersede,
		Transitions:   usecase.NewListTransitions(versions),
		Catalog:       catalog,
	})

	authn := fakeAuthenticator{subject: web.Subject{ID: uuid.NewString()}}
	allow := len(allowed) == 0 || allowed[0]
	checker := fakeChecker{allowed: allow}

	r := gin.New()
	admin := r.Group("/api/admin", web.RequireAuth(authn))
	admin.GET("/capabilities", web.RequirePermission(checker, "capabilities.read"), handler.ListCapabilities)
	admin.POST("/rulesets", web.RequirePermission(checker, "rulesets.create"), handler.CreateRuleset)
	admin.GET("/rulesets", web.RequirePermission(checker, "rulesets.read"), handler.ListRulesets)
	admin.GET("/rulesets/:id", web.RequirePermission(checker, "rulesets.read"), handler.GetRuleset)
	admin.GET("/rulesets/:id/versions", web.RequirePermission(checker, "rulesets.read"), handler.ListVersions)
	admin.POST("/rulesets/:id/versions", web.RequirePermission(checker, "rulesets.update"), handler.CreateVersion)
	admin.GET("/ruleset-versions/:id", web.RequirePermission(checker, "rulesets.read"), handler.GetVersion)
	admin.PATCH("/ruleset-versions/:id", web.RequirePermission(checker, "rulesets.update"), handler.UpdateVersion)
	admin.GET("/ruleset-versions/:id/transitions", web.RequirePermission(checker, "rulesets.read"), handler.ListTransitions)
	admin.POST("/ruleset-versions/:id/validate", web.RequirePermission(checker, "rulesets.publish"), handler.Validate)
	admin.POST("/ruleset-versions/:id/publish", web.RequirePermission(checker, "rulesets.publish"), handler.Publish)
	admin.POST("/ruleset-versions/:id/return-to-draft", web.RequirePermission(checker, "rulesets.update"), handler.ReturnToDraft)
	admin.POST("/ruleset-versions/:id/supersede", web.RequirePermission(checker, "rulesets.publish"), handler.Supersede)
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

type listDocument struct {
	Data []struct {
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

func seedRuleset(t *testing.T, server *testServer) string {
	t.Helper()
	modalityID := modalityDomain().ID
	body := `{"data":{"type":"rulesets","attributes":{"code":"fifa-2026","name":"FIFA 2026"},"relationships":{"modality":{"data":{"type":"modalities","id":"` + modalityID + `"}}}}}`
	rec := doRequest(t, server, http.MethodPost, "/api/admin/rulesets", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST rulesets status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	return decodeResource(t, rec).Data.ID
}

func TestListRulesets(t *testing.T) {
	server := newTestRouter(t)
	rulesetID := seedRuleset(t, server)

	rec := doRequest(t, server, http.MethodGet, "/api/admin/rulesets", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET rulesets status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var document listDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode document: %v\nbody: %s", err, rec.Body.String())
	}
	if len(document.Data) != 1 || document.Data[0].ID != rulesetID {
		t.Fatalf("listed = %+v, want the seeded ruleset", document.Data)
	}

	rec = doRequest(t, server, http.MethodGet, "/api/admin/rulesets?sort=description", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("unknown sort status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestRulesetLifecycle(t *testing.T) {
	server := newTestRouter(t)
	rulesetID := seedRuleset(t, server)

	// Duplicate code within the modality conflicts.
	modalityID := modalityDomain().ID
	body := `{"data":{"type":"rulesets","attributes":{"code":"fifa-2026","name":"Dup"},"relationships":{"modality":{"data":{"type":"modalities","id":"` + modalityID + `"}}}}}`
	rec := doRequest(t, server, http.MethodPost, "/api/admin/rulesets", body)
	if rec.Code != http.StatusConflict {
		t.Errorf("duplicate code status = %d, want %d", rec.Code, http.StatusConflict)
	}

	// Create a draft revision with an unknown capability: 422 with pointer.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/rulesets/"+rulesetID+"/versions",
		`{"data":{"type":"ruleset-versions","attributes":{"capabilities":[{"code":"no.such","version":1,"parameters":{}}]}}}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown capability status = %d, want %d: %s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "invalid_attribute") {
		t.Errorf("error body lacks invalid_attribute code: %s", rec.Body.String())
	}

	// Create a valid draft.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/rulesets/"+rulesetID+"/versions",
		`{"data":{"type":"ruleset-versions","attributes":{"capabilities":[{"code":"participants.sides","version":1,"parameters":{"per_side":11}}]}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST versions status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	version := decodeResource(t, rec)
	if version.Data.Attributes["state"] != "draft" {
		t.Errorf("state = %v, want %q", version.Data.Attributes["state"], "draft")
	}
	versionID := version.Data.ID

	// Publish directly from draft is a conflict.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/ruleset-versions/"+versionID+"/publish", "")
	if rec.Code != http.StatusConflict {
		t.Errorf("publish from draft status = %d, want %d", rec.Code, http.StatusConflict)
	}

	// Validate, publish, supersede; then the audit trail lists them.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/ruleset-versions/"+versionID+"/validate", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("validate status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	rec = doRequest(t, server, http.MethodPost, "/api/admin/ruleset-versions/"+versionID+"/publish", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("publish status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := decodeResource(t, rec).Data.Attributes["state"]; got != "published" {
		t.Errorf("state = %v, want %q", got, "published")
	}

	rec = doRequest(t, server, http.MethodGet, "/api/admin/ruleset-versions/"+versionID+"/transitions", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("transitions status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var list listDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode transitions: %v", err)
	}
	if len(list.Data) != 2 {
		t.Errorf("transitions = %d entries, want 2", len(list.Data))
	}

	// Patching a published revision is a conflict.
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/ruleset-versions/"+versionID,
		`{"data":{"type":"ruleset-versions","id":"`+versionID+`","attributes":{"version":3,"capabilities":[]}}}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("patch published status = %d, want %d", rec.Code, http.StatusConflict)
	}
}

func TestUpdateDraftOptimisticConcurrency(t *testing.T) {
	server := newTestRouter(t)
	rulesetID := seedRuleset(t, server)

	rec := doRequest(t, server, http.MethodPost, "/api/admin/rulesets/"+rulesetID+"/versions",
		`{"data":{"type":"ruleset-versions","attributes":{"capabilities":[{"code":"participants.sides","version":1,"parameters":{"per_side":7}}]}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST versions status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	version := decodeResource(t, rec)
	versionID := version.Data.ID

	// Stale expected version conflicts.
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/ruleset-versions/"+versionID,
		`{"data":{"type":"ruleset-versions","id":"`+versionID+`","attributes":{"version":99,"capabilities":[{"code":"participants.sides","version":1,"parameters":{"per_side":5}}]}}}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("stale version status = %d, want %d", rec.Code, http.StatusConflict)
	}

	// Current version updates.
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/ruleset-versions/"+versionID,
		`{"data":{"type":"ruleset-versions","id":"`+versionID+`","attributes":{"version":1,"capabilities":[{"code":"participants.sides","version":1,"parameters":{"per_side":5}}]}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch draft status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestCapabilityDiscovery(t *testing.T) {
	server := newTestRouter(t)
	rec := doRequest(t, server, http.MethodGet, "/api/admin/capabilities", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list capabilities status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var list listDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode capabilities: %v", err)
	}
	found := false
	for _, item := range list.Data {
		if item.Type == "capabilities" && item.ID == "participants.sides@v1" {
			found = true
		}
	}
	if !found {
		t.Errorf("capabilities list lacks participants.sides: %s", rec.Body.String())
	}
}

func TestRulesetRequiresPermission(t *testing.T) {
	server := newTestRouter(t, false)
	rec := doRequest(t, server, http.MethodGet, "/api/admin/capabilities", "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("list without permission status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}
