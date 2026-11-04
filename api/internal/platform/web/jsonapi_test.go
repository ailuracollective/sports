package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"
)

type testResource struct {
	ID    string `jsonapi:"primary,things"`
	Value string `jsonapi:"attribute" json:"value"`
}

// writeJSONAPI renders v through a test context and returns the response.
func writeJSONAPI(t *testing.T, status int, v any) *httptest.ResponseRecorder {
	t.Helper()

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	JSONAPI(c, status, v)
	return rec
}

func TestJSONAPIResource(t *testing.T) {
	rec := writeJSONAPI(t, http.StatusOK, testResource{ID: "1", Value: "v"})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Header().Get("Content-Type"), MediaType; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}

	var body struct {
		Data struct {
			Type       string            `json:"type"`
			ID         string            `json:"id"`
			Attributes map[string]string `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body.Data.Type != "things" || body.Data.ID != "1" {
		t.Fatalf("data = %+v, want type things and id 1", body.Data)
	}
	if body.Data.Attributes["value"] != "v" {
		t.Fatalf("attributes = %+v, want value v", body.Data.Attributes)
	}
}

func TestJSONAPIErrorDocument(t *testing.T) {
	rec := writeJSONAPI(t, http.StatusNotFound, &jsonapi.Error{
		Status: jsonapi.Status(http.StatusNotFound),
		Title:  "Not Found",
		Detail: "no such resource",
	})

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	var body struct {
		Errors []struct {
			Status string `json:"status"`
			Title  string `json:"title"`
			Detail string `json:"detail"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Errors) != 1 {
		t.Fatalf("errors = %d, want 1", len(body.Errors))
	}
	if body.Errors[0].Status != "404" || body.Errors[0].Title != "Not Found" {
		t.Fatalf("error = %+v, want status 404 and title Not Found", body.Errors[0])
	}
}

// TestJSONAPIMarshalFailure checks the fallback never leaks the marshal error.
func TestJSONAPIMarshalFailure(t *testing.T) {
	rec := writeJSONAPI(t, http.StatusOK, make(chan int))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got, want := rec.Header().Get("Content-Type"), MediaType; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}
	if got := rec.Body.String(); got != string(internalError) {
		t.Fatalf("body = %q, want %q", got, internalError)
	}
}
