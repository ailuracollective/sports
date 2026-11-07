package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const validTestID = "0195c0de-0000-7000-8000-000000000001"

func TestDecodeToMany(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		body       string
		wantType   string
		wantIDs    []string
		wantStatus int
		wantCode   string
	}{
		{
			name:     "valid",
			body:     `{"data":[{"type":"roles","id":"` + validTestID + `"}]}`,
			wantType: "roles",
			wantIDs:  []string{validTestID},
		},
		{
			name:     "empty array clears the relationship",
			body:     `{"data":[]}`,
			wantType: "roles",
			wantIDs:  []string{},
		},
		{
			name:       "missing data",
			body:       `{}`,
			wantType:   "roles",
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_document",
		},
		{
			name:       "null data",
			body:       `{"data":null}`,
			wantType:   "roles",
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_document",
		},
		{
			name:       "wrong type",
			body:       `{"data":[{"type":"permissions","id":"` + validTestID + `"}]}`,
			wantType:   "roles",
			wantStatus: http.StatusConflict,
			wantCode:   "type_mismatch",
		},
		{
			name:       "missing type",
			body:       `{"data":[{"id":"` + validTestID + `"}]}`,
			wantType:   "roles",
			wantStatus: http.StatusConflict,
			wantCode:   "type_mismatch",
		},
		{
			name:       "missing id",
			body:       `{"data":[{"type":"roles"}]}`,
			wantType:   "roles",
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_identifier",
		},
		{
			name:       "type wins over missing id",
			body:       `{"data":[{"type":"permissions"}]}`,
			wantType:   "roles",
			wantStatus: http.StatusConflict,
			wantCode:   "type_mismatch",
		},
		{
			name:       "data is not an array",
			body:       `{"data":{"type":"roles","id":"` + validTestID + `"}}`,
			wantType:   "roles",
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_document",
		},
		{
			name:       "malformed JSON",
			body:       `{"data":`,
			wantType:   "roles",
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_document",
		},
		{
			name:       "too many identifiers",
			body:       manyRelationshipIDs(101, "roles"),
			wantType:   "roles",
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_document",
		},
		{
			name:       "size wins over type",
			body:       manyRelationshipIDs(101, "permissions"),
			wantType:   "roles",
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_document",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))

			ids, err := DecodeToMany(c, tt.wantType)
			if tt.wantStatus == 0 {
				if err != nil {
					t.Fatalf("DecodeToMany() error = %v", err)
				}
				if len(ids) != len(tt.wantIDs) {
					t.Fatalf("ids = %v, want %v", ids, tt.wantIDs)
				}
				for i := range ids {
					if ids[i] != tt.wantIDs[i] {
						t.Errorf("ids[%d] = %q, want %q", i, ids[i], tt.wantIDs[i])
					}
				}
				return
			}

			if err == nil {
				t.Fatalf("DecodeToMany() error = nil, want %d", tt.wantStatus)
			}
			DecodeError(c, err)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body)
			}
			var document validationDocument
			if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if len(document.Errors) != 1 || document.Errors[0].Code != tt.wantCode {
				t.Fatalf("errors = %+v, want code %q", document.Errors, tt.wantCode)
			}
		})
	}
}

func TestCheckDocumentID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	if !CheckDocumentID(c, validTestID, validTestID) {
		t.Fatal("CheckDocumentID(match) = false, want true")
	}

	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	if CheckDocumentID(c, validTestID, "0195c0de-0000-7000-8000-000000000002") {
		t.Fatal("CheckDocumentID(mismatch) = true, want false")
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
	}
	var document validationDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(document.Errors) != 1 || document.Errors[0].Code != "id_mismatch" {
		t.Fatalf("errors = %+v, want id_mismatch", document.Errors)
	}
}

func manyRelationshipIDs(count int, typ string) string {
	items := make([]string, count)
	for i := range items {
		items[i] = fmt.Sprintf(`{"type":%q,"id":%q}`, typ, validTestID)
	}
	return `{"data":[` + strings.Join(items, ",") + `]}`
}
