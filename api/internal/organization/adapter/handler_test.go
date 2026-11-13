package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/organization/migrations"
	"github.com/ailuracollective/sports/api/internal/organization/usecase"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	mediamigrations "github.com/ailuracollective/sports/api/internal/platform/media/migrations"
	mediasqlite "github.com/ailuracollective/sports/api/internal/platform/media/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore/memory"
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
	media *memory.Store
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
	if err := sqlite.Migrate(context.Background(), db, mediamigrations.Migrations()); err != nil {
		t.Fatalf("migrate media: %v", err)
	}

	neighborhoods := NewNeighborhoodRepository(db)
	institutions := NewInstitutionRepository(db)
	teams := NewTeamRepository(db)
	objects := memory.New("test-bucket")
	library := mediasqlite.New(db)
	handler := NewHandler(Dependencies{
		CreateNeighborhood:    usecase.NewCreateNeighborhood(neighborhoods),
		ListNeighborhoods:     usecase.NewListNeighborhoods(neighborhoods),
		GetNeighborhood:       usecase.NewGetNeighborhood(neighborhoods),
		UpdateNeighborhood:    usecase.NewUpdateNeighborhood(neighborhoods),
		CreateInstitution:     usecase.NewCreateInstitution(institutions, neighborhoods),
		ListInstitutions:      usecase.NewListInstitutions(institutions),
		GetInstitution:        usecase.NewGetInstitution(institutions),
		UpdateInstitution:     usecase.NewUpdateInstitution(institutions, neighborhoods),
		DeactivateInstitution: usecase.NewDeactivateInstitution(institutions),
		ReactivateInstitution: usecase.NewReactivateInstitution(institutions),
		CreateTeam:            usecase.NewCreateTeam(institutions, teams),
		ListTeams:             usecase.NewListTeams(teams),
		ListAllTeams:          usecase.NewListAllTeams(teams),
		GetTeam:               usecase.NewGetTeam(teams),
		UpdateTeam:            usecase.NewUpdateTeam(teams),
		DeactivateTeam:        usecase.NewDeactivateTeam(teams),
		Media:                 objects,
		Library:               library,
		MediaTTL:              15 * time.Minute,
		MediaMaxBytes:         2 * 1024 * 1024,
	})

	authn := fakeAuthenticator{subject: web.Subject{ID: uuid.NewString()}}
	checker := fakeChecker{allowed: allowed}

	r := gin.New()
	admin := r.Group("/api/admin", web.RequireAuth(authn))
	admin.GET("/neighborhoods", web.RequirePermission(checker, "neighborhoods.read"), handler.ListNeighborhoods)
	admin.POST("/neighborhoods", web.RequirePermission(checker, "neighborhoods.create"), handler.CreateNeighborhood)
	admin.GET("/neighborhoods/:id", web.RequirePermission(checker, "neighborhoods.read"), handler.GetNeighborhood)
	admin.PATCH("/neighborhoods/:id", web.RequirePermission(checker, "neighborhoods.update"), handler.UpdateNeighborhood)
	admin.GET("/institutions", web.RequirePermission(checker, "institutions.read"), handler.ListInstitutions)
	admin.POST("/institutions", web.RequirePermission(checker, "institutions.create"), handler.CreateInstitution)
	admin.GET("/institutions/:id", web.RequirePermission(checker, "institutions.read"), handler.GetInstitution)
	admin.PATCH("/institutions/:id", web.RequirePermission(checker, "institutions.update"), handler.UpdateInstitution)
	admin.POST("/institutions/:id/deactivate", web.RequirePermission(checker, "institutions.deactivate"), handler.DeactivateInstitution)
	admin.POST("/institutions/:id/reactivate", web.RequirePermission(checker, "institutions.reactivate"), handler.ReactivateInstitution)
	admin.GET("/institutions/:id/teams", web.RequirePermission(checker, "teams.read"), handler.ListTeams)
	admin.POST("/institutions/:id/teams", web.RequirePermission(checker, "teams.create"), handler.CreateTeam)
	admin.GET("/teams", web.RequirePermission(checker, "teams.read"), handler.ListAllTeams)
	admin.GET("/teams/:id", web.RequirePermission(checker, "teams.read"), handler.GetTeam)
	admin.PATCH("/teams/:id", web.RequirePermission(checker, "teams.update"), handler.UpdateTeam)
	admin.POST("/teams/:id/deactivate", web.RequirePermission(checker, "teams.deactivate"), handler.DeactivateTeam)
	admin.POST("/teams/:id/crest/upload-url", web.RequirePermission(checker, "teams.update"), handler.CreateCrestUploadURL)
	admin.POST("/teams/:id/crest/confirm", web.RequirePermission(checker, "teams.update"), handler.ConfirmCrest)
	return &testServer{Engine: r, media: objects}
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

type relationship struct {
	Data *struct {
		Type string `json:"type"`
		ID   string `json:"id"`
	} `json:"data"`
}

type resourceDocument struct {
	Data struct {
		Type          string                  `json:"type"`
		ID            string                  `json:"id"`
		Attributes    map[string]any          `json:"attributes"`
		Relationships map[string]relationship `json:"relationships"`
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

func createNeighborhood(t *testing.T, server *testServer, name string) string {
	t.Helper()
	rec := doRequest(t, server, http.MethodPost, "/api/admin/neighborhoods",
		`{"data":{"type":"neighborhoods","attributes":{"name":"`+name+`"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST neighborhoods status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	return decodeResource(t, rec).Data.ID
}

func createInstitution(t *testing.T, server *testServer, name, neighborhoodID string) string {
	t.Helper()
	rec := doRequest(t, server, http.MethodPost, "/api/admin/institutions",
		`{"data":{"type":"institutions","attributes":{"name":"`+name+`","neighborhood_id":"`+neighborhoodID+`"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST institutions status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	return decodeResource(t, rec).Data.ID
}

func TestOrganizationLifecycle(t *testing.T) {
	server := newTestRouter(t, true)
	neighborhoodID := createNeighborhood(t, server, " Centro ")
	otherNeighborhood := createNeighborhood(t, server, "Otro barrio")

	// An institution requires a neighborhood.
	rec := doRequest(t, server, http.MethodPost, "/api/admin/institutions",
		`{"data":{"type":"institutions","attributes":{"name":"Sin barrio"}}}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("institution without neighborhood status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	institutionID := createInstitution(t, server, "Club Atlético", neighborhoodID)

	rec = doRequest(t, server, http.MethodGet, "/api/admin/institutions/"+institutionID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET institution status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := decodeResource(t, rec).Data.Relationships["neighborhood"].Data; got == nil || got.ID != neighborhoodID {
		t.Errorf("institution neighborhood = %+v, want %q", got, neighborhoodID)
	}

	rec = doRequest(t, server, http.MethodPost, "/api/admin/institutions/"+institutionID+"/teams",
		`{"data":{"type":"teams","attributes":{"name":" Sub 14 "}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST teams status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	created := decodeResource(t, rec)
	if created.Data.Attributes["name"] != "Sub 14" {
		t.Errorf("name = %v, want normalized %q", created.Data.Attributes["name"], "Sub 14")
	}
	if got := created.Data.Relationships["institution"].Data; got == nil || got.ID != institutionID {
		t.Errorf("institution relationship = %+v, want %q", got, institutionID)
	}
	if _, ok := created.Data.Relationships["neighborhood"]; ok {
		t.Errorf("team has a direct neighborhood relationship, want none")
	}
	teamID := created.Data.ID

	// The same name in another case is the same team within the institution.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/institutions/"+institutionID+"/teams",
		`{"data":{"type":"teams","attributes":{"name":"sub 14"}}}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("duplicate team status = %d, want %d", rec.Code, http.StatusConflict)
	}

	// Another institution may use the same team name.
	otherInstitution := createInstitution(t, server, "Otro Club", otherNeighborhood)
	rec = doRequest(t, server, http.MethodPost, "/api/admin/institutions/"+otherInstitution+"/teams",
		`{"data":{"type":"teams","attributes":{"name":"Sub 14"}}}`)
	if rec.Code != http.StatusCreated {
		t.Errorf("same name in another institution status = %d, want %d", rec.Code, http.StatusCreated)
	}

	// An unknown institution is not found.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/institutions/"+uuid.NewString()+"/teams",
		`{"data":{"type":"teams","attributes":{"name":"Sub 16"}}}`)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown institution status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	// PATCH only changes the team metadata.
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/teams/"+teamID,
		`{"data":{"type":"teams","id":"`+teamID+`","attributes":{"description":"Juvenil"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH team status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	updated := decodeResource(t, rec)
	if updated.Data.Attributes["description"] != "Juvenil" {
		t.Errorf("description = %v, want %q", updated.Data.Attributes["description"], "Juvenil")
	}

	// The neighborhood can change, but it cannot be cleared.
	movedNeighborhood := createNeighborhood(t, server, "Sur")
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/institutions/"+institutionID,
		`{"data":{"type":"institutions","id":"`+institutionID+`","attributes":{"neighborhood_id":"`+movedNeighborhood+`"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("move neighborhood status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := decodeResource(t, rec).Data.Relationships["neighborhood"].Data; got == nil || got.ID != movedNeighborhood {
		t.Errorf("neighborhood after move = %+v, want %q", got, movedNeighborhood)
	}
	rec = doRequest(t, server, http.MethodPatch, "/api/admin/institutions/"+institutionID,
		`{"data":{"type":"institutions","id":"`+institutionID+`","attributes":{"neighborhood_id":""}}}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("clear neighborhood status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	// The institution lists only its own teams.
	rec = doRequest(t, server, http.MethodGet, "/api/admin/institutions/"+institutionID+"/teams", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET teams status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode team list: %v", err)
	}
	if len(list.Data) != 1 || list.Data[0].ID != teamID {
		t.Errorf("team list = %+v, want only %q", list.Data, teamID)
	}

	// An institution can be deactivated even while it owns active teams.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/institutions/"+institutionID+"/deactivate", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("deactivate institution with active team status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if active := decodeResource(t, rec).Data.Attributes["active"]; active != false {
		t.Errorf("institution active = %v, want false", active)
	}

	// And it can be reactivated.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/institutions/"+institutionID+"/reactivate", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("reactivate institution status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if active := decodeResource(t, rec).Data.Attributes["active"]; active != true {
		t.Errorf("institution active = %v, want true", active)
	}

	rec = doRequest(t, server, http.MethodPost, "/api/admin/teams/"+teamID+"/deactivate", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("deactivate team status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if active := decodeResource(t, rec).Data.Attributes["active"]; active != false {
		t.Errorf("team active = %v, want false", active)
	}

	rec = doRequest(t, server, http.MethodPost, "/api/admin/institutions/"+institutionID+"/deactivate", "")
	if rec.Code != http.StatusOK {
		t.Errorf("deactivate free institution status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestOrganizationRequiresPermission(t *testing.T) {
	server := newTestRouter(t, false)
	for _, path := range []string{"/api/admin/neighborhoods", "/api/admin/institutions"} {
		rec := doRequest(t, server, http.MethodGet, path, "")
		if rec.Code != http.StatusForbidden {
			t.Errorf("GET %s without permission status = %d, want %d", path, rec.Code, http.StatusForbidden)
		}
	}
}

func TestOrganizationRequiresToken(t *testing.T) {
	server := newTestRouter(t, true)
	req := httptest.NewRequest(http.MethodGet, "/api/admin/neighborhoods", nil)
	req.Header.Set("Accept", web.MediaType)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("list without token status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestTeamCrestUploadFlow(t *testing.T) {
	server := newTestRouter(t, true)
	neighborhoodID := createNeighborhood(t, server, "Centro")
	institutionID := createInstitution(t, server, "Club", neighborhoodID)
	rec := doRequest(t, server, http.MethodPost, "/api/admin/institutions/"+institutionID+"/teams",
		`{"data":{"type":"teams","attributes":{"name":"Sub 14"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create team status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	teamID := decodeResource(t, rec).Data.ID

	rec = doRequest(t, server, http.MethodPost, "/api/admin/teams/"+teamID+"/crest/upload-url",
		`{"data":{"type":"media-uploads","attributes":{"content_type":"image/png","size":100}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("crest upload URL status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	server.media.PutBytes("teams/"+teamID+"/crest", "image/png", squarePNG(t, 512))
	rec = doRequest(t, server, http.MethodPost, "/api/admin/teams/"+teamID+"/crest/confirm", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("crest confirm status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body.String())
	}
	rec = doRequest(t, server, http.MethodGet, "/api/admin/teams/"+teamID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get team status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	got := decodeResource(t, rec)
	items, ok := got.Data.Attributes["media"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("team media = %#v, want one item", got.Data.Attributes["media"])
	}
	first, ok := items[0].(map[string]any)
	if !ok || first["collection"] != "crest" || first["url"] == "" || first["updated_at"] == "" {
		t.Errorf("team media item = %#v, want a signable crest", items[0])
	}
	if _, exists := got.Data.Attributes["crest_url"]; exists {
		t.Errorf("team still exposes crest_url; media is the only shape")
	}
}

func squarePNG(t *testing.T, side int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, side, side))); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buffer.Bytes()
}
