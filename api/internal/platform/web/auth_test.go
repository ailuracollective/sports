package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBearerToken(t *testing.T) {
	tests := []struct {
		header string
		token  string
		ok     bool
	}{
		{"Bearer abc", "abc", true},
		{"bearer abc", "abc", true},
		{"Bearer  abc  ", "abc", true},
		{"Bearer", "", false},
		{"Bearer ", "", false},
		{"Basic abc", "", false},
		{"abc", "", false},
		{"", "", false},
	}

	for _, tt := range tests {
		token, ok := bearerToken(tt.header)
		if token != tt.token || ok != tt.ok {
			t.Errorf("bearerToken(%q) = (%q, %v), want (%q, %v)", tt.header, token, ok, tt.token, tt.ok)
		}
	}
}

type fakeAuthenticator struct {
	subject Subject
	err     error
	got     string
}

func (f *fakeAuthenticator) Authenticate(_ context.Context, token string) (Subject, error) {
	f.got = token
	return f.subject, f.err
}

// newAuthRouter mounts a protected handler that echoes the subject id.
func newAuthRouter(authenticator Authenticator) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/private", RequireAuth(authenticator), func(c *gin.Context) {
		subject, ok := SubjectFrom(c)
		if !ok {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.String(http.StatusOK, subject.ID)
	})
	return r
}

func TestRequireAuthAllowsValidToken(t *testing.T) {
	authenticator := &fakeAuthenticator{subject: Subject{ID: "user-1"}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer good-token")

	newAuthRouter(authenticator).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != "user-1" {
		t.Fatalf("body = %q, want the subject id", got)
	}
	if authenticator.got != "good-token" {
		t.Fatalf("authenticator received %q, want the bearer token", authenticator.got)
	}
}

func TestRequireAuthRejects(t *testing.T) {
	tests := []struct {
		name   string
		header string
		err    error
		code   string
	}{
		{name: "missing header", code: "unauthorized"},
		{name: "wrong scheme", header: "Basic abc", code: "unauthorized"},
		{name: "empty credentials", header: "Bearer ", code: "unauthorized"},
		{name: "invalid token", header: "Bearer bad", err: errors.New("bad signature"), code: "unauthorized"},
		{name: "expired token", header: "Bearer old", err: ErrTokenExpired, code: "token_expired"},
		{name: "revoked token", header: "Bearer revoked", err: ErrTokenRevoked, code: "token_revoked"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/private", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			newAuthRouter(&fakeAuthenticator{err: tt.err}).ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
			}
			if got := rec.Header().Get("WWW-Authenticate"); got == "" {
				t.Error("WWW-Authenticate header is empty")
			}
			if got, want := rec.Header().Get("Content-Type"), MediaType; got != want {
				t.Errorf("Content-Type = %q, want %q", got, want)
			}

			var body struct {
				Errors []struct {
					Code string `json:"code"`
				} `json:"errors"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if len(body.Errors) != 1 || body.Errors[0].Code != tt.code {
				t.Fatalf("errors = %+v, want code %q", body.Errors, tt.code)
			}
		})
	}
}

func TestRequireAuthReturns500WhenAuthenticationIsUnavailable(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer any")

	newAuthRouter(&fakeAuthenticator{err: ErrAuthenticationUnavailable}).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	var body struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Errors) != 1 || body.Errors[0].Code != "internal_error" {
		t.Fatalf("errors = %+v, want internal_error", body.Errors)
	}
}
