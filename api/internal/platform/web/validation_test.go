package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type emailRequest struct {
	Email string `json:"email" binding:"required,max=254,email"`
}

type passwordRequest struct {
	Password string `json:"password" binding:"required,minbytes=8,maxbytes=72"`
}

type nameRequest struct {
	Name string `json:"name" binding:"required,max=120"`
}

type clientIDRequest struct {
	ID string `json:"id" binding:"clientid"`
}

type documentIDRequest struct {
	ID string `json:"id" binding:"documentid"`
}

type registerShape struct {
	Email    string `json:"email" binding:"required,max=254,email"`
	Name     string `json:"name" binding:"required,max=120"`
	Password string `json:"password" binding:"required,minbytes=8,maxbytes=72"`
}

type normalizedRequest struct {
	ID    string `jsonapi:"primary,things" json:"id"`
	Email string `jsonapi:"attribute" json:"email" binding:"required,email"`
}

func (r *normalizedRequest) NormalizeRequest() {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

type nestedItem struct {
	Name string `json:"name" binding:"required,min=2"`
}

type nestedRequest struct {
	Items  []nestedItem      `json:"items" binding:"required,dive"`
	Labels map[string]string `json:"labels" binding:"omitempty,dive,keys,required,endkeys,required"`
}

func TestRuleRegistry(t *testing.T) {
	registry := &ruleRegistry{rules: make(map[string]Rule)}
	rule := Rule{
		Tag:      "testrule",
		Validate: func(validator.FieldLevel) bool { return true },
		Message:  func(validator.FieldError) string { return "is a test" },
	}

	if err := registry.register(rule); err != nil {
		t.Fatalf("register() error = %v", err)
	}
	if _, ok := registry.rule("testrule"); !ok {
		t.Fatal("registered rule is missing")
	}
	if err := registry.register(rule); err == nil {
		t.Fatal("duplicate register() error = nil, want an error")
	}

	for _, invalid := range []Rule{
		{},
		{Tag: "validatorless", Message: rule.Message},
		{Tag: "messageless", Validate: rule.Validate},
	} {
		if err := (&ruleRegistry{rules: make(map[string]Rule)}).register(invalid); err == nil {
			t.Fatalf("register(%+v) error = nil, want an error", invalid)
		}
	}
}

func TestValidateStructUsesJSONFieldNames(t *testing.T) {
	err := ValidateStruct(emailRequest{})
	if err == nil {
		t.Fatal("ValidateStruct() error = nil, want a validation error")
	}
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		t.Fatalf("ValidateStruct() error = %T, want validator.ValidationErrors", err)
	}
	if got, want := invalid[0].Field(), "email"; got != want {
		t.Errorf("Field() = %q, want the JSON name %q", got, want)
	}
}

func TestRequestValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name    string
		value   any
		status  string
		code    string
		pointer string
		detail  string
	}{
		{
			name:    "required",
			value:   emailRequest{},
			status:  "422",
			code:    "invalid_attribute",
			pointer: "/data/attributes/email",
			detail:  "is required",
		},
		{
			name:    "email format",
			value:   emailRequest{Email: "nope"},
			status:  "422",
			code:    "invalid_attribute",
			pointer: "/data/attributes/email",
			detail:  "must be a valid email address",
		},
		{
			name:    "email max before format",
			value:   emailRequest{Email: strings.Repeat("a", 250) + "@example.com"},
			status:  "422",
			code:    "invalid_attribute",
			pointer: "/data/attributes/email",
			detail:  "must be at most 254 characters",
		},
		{
			name:    "password minimum",
			value:   passwordRequest{Password: "short"},
			status:  "422",
			code:    "invalid_attribute",
			pointer: "/data/attributes/password",
			detail:  "must be at least 8 characters",
		},
		{
			name:    "password byte maximum",
			value:   passwordRequest{Password: strings.Repeat("ñ", 37)},
			status:  "422",
			code:    "invalid_attribute",
			pointer: "/data/attributes/password",
			detail:  "must be at most 72 bytes",
		},
		{
			name:    "name rune maximum",
			value:   nameRequest{Name: strings.Repeat("ñ", 121)},
			status:  "422",
			code:    "invalid_attribute",
			pointer: "/data/attributes/name",
			detail:  "must be at most 120 characters",
		},
		{
			name:    "client id",
			value:   clientIDRequest{ID: "not-a-uuid"},
			status:  "400",
			code:    "invalid_id",
			pointer: "/data/id",
			detail:  "A client-generated id must be a UUID.",
		},
		{
			name:    "missing document id",
			value:   documentIDRequest{},
			status:  "400",
			code:    "missing_id",
			pointer: "/data/id",
			detail:  "The document must include the resource id.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStruct(tt.value)
			if err == nil {
				t.Fatal("ValidateStruct() error = nil, want a validation error")
			}

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			RequestValidationError(c, err, nil)

			document := decodeValidationDocument(t, rec)
			if len(document.Errors) != 1 {
				t.Fatalf("errors = %+v, want one", document.Errors)
			}
			item := document.Errors[0]
			if got := item.Status; got != tt.status {
				t.Errorf("status = %q, want %q", got, tt.status)
			}
			if got := item.Code; got != tt.code {
				t.Errorf("code = %q, want %q", got, tt.code)
			}
			if item.Source == nil || item.Source.Pointer != tt.pointer {
				t.Errorf("source = %+v, want pointer %q", item.Source, tt.pointer)
			}
			if got := item.Detail; got != tt.detail {
				t.Errorf("detail = %q, want %q", got, tt.detail)
			}
		})
	}
}

func TestRequestValidationErrorReportsEveryField(t *testing.T) {
	gin.SetMode(gin.TestMode)

	err := ValidateStruct(registerShape{Email: "nope", Name: "", Password: "short"})
	if err == nil {
		t.Fatal("ValidateStruct() error = nil, want validation errors")
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	RequestValidationError(c, err, nil)

	document := decodeValidationDocument(t, rec)
	if len(document.Errors) != 3 {
		t.Fatalf("errors = %+v, want three", document.Errors)
	}
	pointers := make(map[string]bool, len(document.Errors))
	for _, item := range document.Errors {
		if item.Code != "invalid_attribute" {
			t.Errorf("code = %q, want invalid_attribute", item.Code)
		}
		if item.Source != nil {
			pointers[item.Source.Pointer] = true
		}
	}
	for _, want := range []string{"/data/attributes/email", "/data/attributes/name", "/data/attributes/password"} {
		if !pointers[want] {
			t.Errorf("missing pointer %q in %+v", want, document.Errors)
		}
	}
}

func TestBindJSONAPINormalizesBeforeValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(
		`{"data":{"type":"things","attributes":{"email":"  ADA@Example.COM "}}}`,
	))

	var request normalizedRequest
	if !BindJSONAPI(c, &request) {
		t.Fatalf("BindJSONAPI() = false, body %s", rec.Body)
	}
	if got, want := request.Email, "ada@example.com"; got != want {
		t.Errorf("Email = %q, want the normalized %q", got, want)
	}
}

func TestBindJSONAPIWritesValidationErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(
		`{"data":{"type":"things","attributes":{"email":"nope"}}}`,
	))

	var request normalizedRequest
	if BindJSONAPI(c, &request) {
		t.Fatal("BindJSONAPI() = true, want false")
	}
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	document := decodeValidationDocument(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Source == nil ||
		document.Errors[0].Source.Pointer != "/data/attributes/email" {
		t.Fatalf("errors = %+v, want an email pointer", document.Errors)
	}
}

func TestNestedAndCollectionValidation(t *testing.T) {
	tests := []struct {
		name    string
		request nestedRequest
		wantErr bool
	}{
		{
			name: "valid",
			request: nestedRequest{
				Items:  []nestedItem{{Name: "ok"}},
				Labels: map[string]string{"env": "prod"},
			},
		},
		{
			name:    "missing items",
			request: nestedRequest{Labels: map[string]string{"env": "prod"}},
			wantErr: true,
		},
		{
			name: "invalid nested item",
			request: nestedRequest{
				Items: []nestedItem{{Name: ""}},
			},
			wantErr: true,
		},
		{
			name: "invalid map key",
			request: nestedRequest{
				Items:  []nestedItem{{Name: "ok"}},
				Labels: map[string]string{"": "prod"},
			},
			wantErr: true,
		},
		{
			name: "invalid map value",
			request: nestedRequest{
				Items:  []nestedItem{{Name: "ok"}},
				Labels: map[string]string{"env": ""},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStruct(tt.request)
			if tt.wantErr {
				if err == nil {
					t.Fatal("ValidateStruct() error = nil, want an error")
				}
				var invalid validator.ValidationErrors
				if !errors.As(err, &invalid) {
					t.Fatalf("error = %T, want validator.ValidationErrors", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateStruct() error = %v", err)
			}
		})
	}
}

func TestPathID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Params = gin.Params{{Key: "id", Value: "0195c0de-0000-7000-8000-000000000001"}}
	id, err := PathID(c)
	if err != nil {
		t.Fatalf("PathID() error = %v", err)
	}
	if id != "0195c0de-0000-7000-8000-000000000001" {
		t.Errorf("PathID() = %q, want the path value", id)
	}

	c.Params = gin.Params{{Key: "id", Value: "modality-basketball-3x3"}}
	if id, err := PathID(c); err != nil || id != "modality-basketball-3x3" {
		t.Errorf("PathID() = %q, %v; want the seeded readable id accepted", id, err)
	}

	c.Params = gin.Params{{Key: "id", Value: ""}}
	if _, err := PathID(c); err == nil {
		t.Error("PathID() error = nil, want an error for an empty id")
	}
}

type validationDocument struct {
	Errors []struct {
		Status string `json:"status"`
		Code   string `json:"code"`
		Detail string `json:"detail"`
		Source *struct {
			Pointer string `json:"pointer"`
		} `json:"source"`
	} `json:"errors"`
}

func decodeValidationDocument(t *testing.T, rec *httptest.ResponseRecorder) validationDocument {
	t.Helper()
	var document validationDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("invalid JSON: %v (body %s)", err, rec.Body)
	}
	return document
}
