package adapter

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func TestLoginReturnsTokenAndMeReturnsUser(t *testing.T) {
	router := newTestRouter(t)
	registered := decodeResource(t, doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""))

	rec := doRequest(t, router, http.MethodPost, "/api/auth/login",
		loginDocument("  ADA@example.com ", "supersecret"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}

	token := decodeResource(t, rec)
	if got, want := token.Data.Type, "tokens"; got != want {
		t.Errorf("type = %q, want %q", got, want)
	}
	accessToken, _ := token.Data.Attributes["access_token"].(string)
	if accessToken == "" {
		t.Fatal("access_token is empty")
	}
	if got, want := token.Data.Attributes["token_type"], "Bearer"; got != want {
		t.Errorf("token_type = %v, want %q", got, want)
	}
	if got, want := token.Data.Attributes["expires_in"], float64(3600); got != want {
		t.Errorf("expires_in = %v, want %v", got, want)
	}
	expiresAt, _ := token.Data.Attributes["expires_at"].(string)
	if _, err := time.Parse(time.RFC3339, expiresAt); err != nil {
		t.Errorf("expires_at = %q, want RFC3339: %v", expiresAt, err)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/auth/me", "", accessToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("me status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	me := decodeResource(t, rec)
	if me.Data.Type != "users" || me.Data.ID != registered.Data.ID {
		t.Errorf("me = %+v, want the registered user %q", me.Data, registered.Data.ID)
	}
	if got, want := me.Data.Attributes["email"], "ada@example.com"; got != want {
		t.Errorf("email = %v, want %q", got, want)
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}

	tests := []struct {
		name  string
		email string
		pass  string
	}{
		{name: "unknown email", email: "nobody@example.com", pass: "supersecret"},
		{name: "wrong password", email: "ada@example.com", pass: "wrong-password"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, router, http.MethodPost, "/api/auth/login", loginDocument(tt.email, tt.pass), "")
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusUnauthorized, rec.Body)
			}
			document := decodeErrors(t, rec)
			if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_credentials" {
				t.Fatalf("errors = %+v, want invalid_credentials", document.Errors)
			}
		})
	}
}

func TestLoginRejectsInvalidDocument(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/login", "", "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_document" {
		t.Fatalf("errors = %+v, want invalid_document", document.Errors)
	}
}

func TestMeRejectsMissingInvalidAndExpiredTokens(t *testing.T) {
	router := newTestRouter(t)

	expiredTokens := NewTokenService(TokenConfig{
		Secret: testSecret,
		Issuer: testIssuer,
		TTL:    time.Hour,
	})
	expiredTokens.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expired, err := expiredTokens.Issue(domain.User{ID: "user-1"}, "")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	tests := []struct {
		name  string
		token string
		code  string
	}{
		{name: "missing token", code: "unauthorized"},
		{name: "malformed token", token: "not-a-jwt", code: "unauthorized"},
		{name: "expired token", token: expired.Value, code: "token_expired"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, router, http.MethodGet, "/api/auth/me", "", tt.token)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
			}
			if rec.Header().Get("WWW-Authenticate") == "" {
				t.Error("WWW-Authenticate header is empty")
			}
			document := decodeErrors(t, rec)
			if len(document.Errors) != 1 || document.Errors[0].Code != tt.code {
				t.Fatalf("errors = %+v, want %q", document.Errors, tt.code)
			}
		})
	}
}

func TestLoginResponsesAreNotCacheable(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}

	tests := []struct {
		name     string
		password string
		status   int
	}{
		{name: "success", password: "supersecret", status: http.StatusOK},
		{name: "invalid credentials", password: "wrong", status: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, router, http.MethodPost, "/api/auth/login",
				loginDocument("ada@example.com", tt.password), "")
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if got, want := rec.Header().Get("Cache-Control"), "no-store"; got != want {
				t.Errorf("Cache-Control = %q, want %q", got, want)
			}
		})
	}
}

func TestLoginRateLimitsPerEmail(t *testing.T) {
	router := newTestRouterWithLimit(t, 2)

	for i := 0; i < 2; i++ {
		rec := doRequestFrom(t, router, http.MethodPost, "/api/auth/login",
			loginDocument("target@example.com", "wrong"), "", fmt.Sprintf("198.51.100.%d:1234", 10+i))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d status = %d, want %d", i+1, rec.Code, http.StatusUnauthorized)
		}
	}

	rec := doRequestFrom(t, router, http.MethodPost, "/api/auth/login",
		loginDocument("target@example.com", "wrong"), "", "198.51.100.12:1234")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusTooManyRequests, rec.Body)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("Retry-After header is empty")
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "rate_limited" {
		t.Fatalf("errors = %+v, want rate_limited", document.Errors)
	}

	// A different account has its own budget.
	rec = doRequestFrom(t, router, http.MethodPost, "/api/auth/login",
		loginDocument("other@example.com", "wrong"), "", "198.51.100.13:1234")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("other email status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestLoginRateLimitsPerIP(t *testing.T) {
	router := newTestRouterWithLimit(t, 2)

	for i, email := range []string{"first@example.com", "second@example.com"} {
		rec := doRequestFrom(t, router, http.MethodPost, "/api/auth/login",
			loginDocument(email, "wrong"), "", "203.0.113.5:1234")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("request %d status = %d, want %d", i+1, rec.Code, http.StatusUnauthorized)
		}
	}

	rec := doRequestFrom(t, router, http.MethodPost, "/api/auth/login",
		loginDocument("third@example.com", "wrong"), "", "203.0.113.5:1234")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusTooManyRequests, rec.Body)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("Retry-After header is empty")
	}
}
