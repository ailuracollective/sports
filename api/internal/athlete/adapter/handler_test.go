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
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/athlete/usecase"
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
	db    *bun.DB
	media *memory.Store
}

func newTestServer(t *testing.T, allowed bool) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := newTestDB(t)
	seedInstitutions(t, db)

	athletes := NewAthleteRepository(db)
	institutions := NewInstitutionCatalog(db)
	teams := NewTeamCatalog(db)
	affiliations := NewAffiliationRepository(db)
	roster := NewTeamRosterRepository(db)
	objects := memory.New("test-bucket")
	library := mediasqlite.New(db)
	createAthlete := usecase.NewCreateAthlete(athletes)
	assignAffiliation := usecase.NewAssignAffiliation(athletes, institutions, affiliations)
	handler := NewHandler(Dependencies{
		CreateAthlete:     createAthlete,
		ListAthletes:      usecase.NewListAthletes(athletes),
		GetAthlete:        usecase.NewGetAthlete(athletes),
		UpdateAthlete:     usecase.NewUpdateAthlete(athletes),
		BulkAthletes:      usecase.NewBulkCreateAthletes(athletes, createAthlete, assignAffiliation, teams, roster),
		AssignAffiliation: assignAffiliation,
		ListAffiliations:  usecase.NewListAffiliations(athletes, affiliations),
		EndAffiliation:    usecase.NewEndAffiliation(affiliations),
		ListTeamAthletes:  usecase.NewListTeamAthletes(roster),
		Media:             objects,
		Library:           library,
		MediaTTL:          15 * time.Minute,
		MediaMaxBytes:     2 * 1024 * 1024,
	})

	authn := fakeAuthenticator{subject: web.Subject{ID: uuid.NewString()}}
	checker := fakeChecker{allowed: allowed}

	r := gin.New()
	admin := r.Group("/api/admin", web.RequireAuth(authn))
	admin.GET("/athletes", web.RequirePermission(checker, "athletes.read"), handler.ListAthletes)
	admin.POST("/athletes", web.RequirePermission(checker, "athletes.create"), handler.CreateAthlete)
	admin.POST("/athletes/batch", web.RequirePermission(checker, "athletes.create"), handler.BatchCreateAthletes)
	admin.GET("/athletes/:id", web.RequirePermission(checker, "athletes.read"), handler.GetAthlete)
	admin.PATCH("/athletes/:id", web.RequirePermission(checker, "athletes.update"), handler.UpdateAthlete)
	admin.POST("/athletes/:id/photo/upload-url", web.RequirePermission(checker, "athletes.update"), handler.CreatePhotoUploadURL)
	admin.POST("/athletes/:id/photo/confirm", web.RequirePermission(checker, "athletes.update"), handler.ConfirmPhoto)
	admin.GET("/athletes/:id/affiliations", web.RequirePermission(checker, "athletes.read"), handler.ListAffiliations)
	admin.POST("/athletes/:id/affiliations", web.RequirePermission(checker, "athletes.affiliations.manage"), handler.AssignAffiliation)
	admin.POST("/athletes/:id/affiliations/:affiliationId/end", web.RequirePermission(checker, "athletes.affiliations.manage"), handler.EndAffiliation)
	admin.GET("/teams/:id/athletes", web.RequirePermission(checker, "teams.read"), handler.ListTeamAthletes)
	return &testServer{Engine: r, db: db, media: objects}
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

func TestAthleteAffiliationLifecycle(t *testing.T) {
	server := newTestServer(t, true)

	rec := doRequest(t, server, http.MethodPost, "/api/admin/athletes",
		`{"data":{"type":"athletes","attributes":{"first_name":" Ada ","last_name":"Lovelace","document_number":"0102030405","birth_date":"2010-08-15"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST athletes status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	created := decodeResource(t, rec)
	if created.Data.Attributes["name"] != "Ada Lovelace" {
		t.Errorf("name = %v, want normalized %q", created.Data.Attributes["name"], "Ada Lovelace")
	}
	if created.Data.Attributes["document_number"] != "0102030405" {
		t.Errorf("document_number = %v, want %q", created.Data.Attributes["document_number"], "0102030405")
	}
	if created.Data.Attributes["foreigner"] != false {
		t.Errorf("foreigner = %v, want false", created.Data.Attributes["foreigner"])
	}
	if created.Data.Attributes["birth_date"] != "2010-08-15" {
		t.Errorf("birth_date = %v, want %q", created.Data.Attributes["birth_date"], "2010-08-15")
	}
	athleteID := created.Data.ID

	// An invalid calendar date is a validation error, not a server error.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes",
		`{"data":{"type":"athletes","attributes":{"first_name":"Grace","last_name":"Hopper","document_number":"0102030406","birth_date":"15/08/2010"}}}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("invalid birth date status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes/"+athleteID+"/affiliations",
		`{"data":{"type":"affiliations","attributes":{"institution_id":"institution-1","start_date":"2026-01-01"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST affiliations status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	affiliation := decodeResource(t, rec)
	if affiliation.Data.Attributes["end_date"] != nil {
		t.Errorf("end_date = %v, want an open period", affiliation.Data.Attributes["end_date"])
	}
	if got := affiliation.Data.Relationships["institution"].Data; got == nil || got.ID != "institution-1" {
		t.Errorf("institution relationship = %+v, want institution-1", got)
	}

	// A retired institution cannot receive an athlete.
	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes/"+athleteID+"/affiliations",
		`{"data":{"type":"affiliations","attributes":{"institution_id":"institution-2","start_date":"2026-06-01"}}}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("retired institution status = %d, want %d", rec.Code, http.StatusConflict)
	}

	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes/"+athleteID+"/affiliations",
		`{"data":{"type":"affiliations","attributes":{"institution_id":"institution-1","start_date":"2026-06-01"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("second affiliation status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	currentID := decodeResource(t, rec).Data.ID

	rec = doRequest(t, server, http.MethodGet, "/api/admin/athletes/"+athleteID+"/affiliations", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET affiliations status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var history struct {
		Data []struct {
			ID         string         `json:"id"`
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &history); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if len(history.Data) != 2 {
		t.Fatalf("history length = %d, want 2", len(history.Data))
	}
	if history.Data[0].Attributes["end_date"] != "2026-05-31" {
		t.Errorf("previous end_date = %v, want 2026-05-31", history.Data[0].Attributes["end_date"])
	}

	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes/"+athleteID+"/affiliations/"+currentID+"/end",
		`{"data":{"type":"affiliations","attributes":{"end_date":"2026-12-31"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST end status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := decodeResource(t, rec).Data.Attributes["end_date"]; got != "2026-12-31" {
		t.Errorf("end_date = %v, want 2026-12-31", got)
	}
}

func TestAthleteBatchRegistersAndAffiliates(t *testing.T) {
	server := newTestServer(t, true)

	rec := doRequest(t, server, http.MethodPost, "/api/admin/athletes/batch",
		`{"data":{"type":"athlete-batches","attributes":{"team_id":"team-1","start_date":"2026-01-01","athletes":[`+
			`{"first_name":"Ada","last_name":"Lovelace","document_number":"0102030405","birth_date":"2010-08-15"},`+
			`{"first_name":"Grace","last_name":"Hopper","document_number":"P123456","foreigner":true,"birth_date":"2011-02-02"}]}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST athletes/batch status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var document struct {
		Data []struct {
			ID         string         `json:"id"`
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode batch: %v", err)
	}
	if len(document.Data) != 2 {
		t.Fatalf("batch length = %d, want 2", len(document.Data))
	}
	if document.Data[1].Attributes["foreigner"] != true {
		t.Errorf("foreigner = %v, want true", document.Data[1].Attributes["foreigner"])
	}
	for _, athlete := range document.Data {
		rec = doRequest(t, server, http.MethodGet, "/api/admin/athletes/"+athlete.ID+"/affiliations", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET affiliations status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		var history struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &history); err != nil {
			t.Fatalf("decode history: %v", err)
		}
		if len(history.Data) != 1 {
			t.Errorf("athlete %s affiliations = %d, want 1", athlete.ID, len(history.Data))
		}
	}

	rec = doRequest(t, server, http.MethodGet, "/api/admin/teams/team-1/athletes", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET team roster status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var roster struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &roster); err != nil {
		t.Fatalf("decode roster: %v", err)
	}
	if len(roster.Data) != 2 {
		t.Errorf("team roster length = %d, want 2", len(roster.Data))
	}

	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes/batch",
		`{"data":{"type":"athlete-batches","attributes":{"team_id":"team-1","start_date":"2026-01-01","athletes":[`+
			`{"first_name":"Ada","last_name":"Lovelace","document_number":"0102030405","birth_date":"2010-08-15"},`+
			`{"first_name":"Ada","last_name":"Again","document_number":"0102030405","birth_date":"2010-08-15"}]}}}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("duplicate batch status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
}

func TestAthleteRoutesRequirePermission(t *testing.T) {
	server := newTestServer(t, false)
	rec := doRequest(t, server, http.MethodGet, "/api/admin/athletes", "")
	if rec.Code != http.StatusForbidden {
		t.Errorf("GET athletes without permission = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestAthletePhotoUploadFlow(t *testing.T) {
	server := newTestServer(t, true)
	rec := doRequest(t, server, http.MethodPost, "/api/admin/athletes",
		`{"data":{"type":"athletes","attributes":{"first_name":"Ada","last_name":"Lovelace","document_number":"0102030405","birth_date":"2010-08-15"}}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create athlete status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	athlete := decodeResource(t, rec)

	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes/"+athlete.Data.ID+"/photo/upload-url",
		`{"data":{"type":"media-uploads","attributes":{"content_type":"image/gif","size":100}}}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("gif upload status = %d, want %d: %s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}

	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes/"+athlete.Data.ID+"/photo/upload-url",
		`{"data":{"type":"media-uploads","attributes":{"content_type":"image/png","size":100}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("photo upload URL status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	upload := decodeResource(t, rec)
	if upload.Data.Attributes["url"] == "" || upload.Data.Attributes["method"] != "PUT" || upload.Data.Attributes["headers"] == nil {
		t.Errorf("upload document = %+v, want a signed PUT URL and headers", upload.Data.Attributes)
	}

	server.media.PutBytes("athletes/"+athlete.Data.ID+"/photo", "image/png", portraitPNG(t, 384, 512))
	rec = doRequest(t, server, http.MethodPost, "/api/admin/athletes/"+athlete.Data.ID+"/photo/confirm", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("photo confirm status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body.String())
	}

	rec = doRequest(t, server, http.MethodGet, "/api/admin/athletes/"+athlete.Data.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get athlete status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	got := decodeResource(t, rec)
	items, ok := got.Data.Attributes["media"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("athlete media = %#v, want one item", got.Data.Attributes["media"])
	}
	first, ok := items[0].(map[string]any)
	if !ok || first["collection"] != "photo" || first["url"] == "" || first["updated_at"] == "" {
		t.Errorf("athlete media item = %#v, want a signable photo", items[0])
	}
	if _, exists := got.Data.Attributes["photo_url"]; exists {
		t.Errorf("athlete still exposes photo_url; media is the only shape")
	}
}

func portraitPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buffer.Bytes()
}
