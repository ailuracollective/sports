package adapter

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

type tokenPair struct {
	access  string
	refresh string
}

func loginTokens(t *testing.T, router http.Handler, email, password string) tokenPair {
	t.Helper()

	rec := doRequest(t, router, http.MethodPost, "/api/auth/login", loginDocument(email, password), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	attributes := decodeResource(t, rec).Data.Attributes
	access, _ := attributes["access_token"].(string)
	refresh, _ := attributes["refresh_token"].(string)
	if access == "" || refresh == "" {
		t.Fatalf("login response is missing tokens: %v", attributes)
	}
	return tokenPair{access: access, refresh: refresh}
}

func loginAccessToken(t *testing.T, router http.Handler, email, password string) string {
	t.Helper()
	return loginTokens(t, router, email, password).access
}

func refreshDocument(refreshToken string) string {
	return fmt.Sprintf(
		`{"data":{"type":"sessions","attributes":{"refresh_token":%q}}}`,
		refreshToken,
	)
}

func TestLoginReturnsRefreshToken(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}

	rec := doRequest(t, router, http.MethodPost, "/api/auth/login",
		loginDocument("ada@example.com", "supersecret"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d", rec.Code, http.StatusOK)
	}

	attributes := decodeResource(t, rec).Data.Attributes
	if got, want := attributes["refresh_expires_in"], float64(3600); got != want {
		t.Errorf("refresh_expires_in = %v, want %v", got, want)
	}
	expiresAt, _ := attributes["refresh_expires_at"].(string)
	if _, err := time.Parse(time.RFC3339, expiresAt); err != nil {
		t.Errorf("refresh_expires_at = %q, want RFC3339: %v", expiresAt, err)
	}
}

func TestRefreshRotatesTheTokens(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	first := loginTokens(t, router, "ada@example.com", "supersecret")

	rec := doRequest(t, router, http.MethodPost, "/api/auth/refresh", refreshDocument(first.refresh), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}
	if got, want := rec.Header().Get("Cache-Control"), "no-store"; got != want {
		t.Errorf("Cache-Control = %q, want %q", got, want)
	}

	attributes := decodeResource(t, rec).Data.Attributes
	secondAccess, _ := attributes["access_token"].(string)
	secondRefresh, _ := attributes["refresh_token"].(string)
	if secondAccess == "" || secondRefresh == "" || secondRefresh == first.refresh {
		t.Fatalf("rotated tokens = access %q refresh %q, want a new pair", secondAccess, secondRefresh)
	}

	if rec := doRequest(t, router, http.MethodGet, "/api/auth/me", "", secondAccess); rec.Code != http.StatusOK {
		t.Fatalf("me with refreshed access status = %d, want %d", rec.Code, http.StatusOK)
	}

	// Replaying the consumed token revokes the session.
	rec = doRequest(t, router, http.MethodPost, "/api/auth/refresh", refreshDocument(first.refresh), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("replayed refresh status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_refresh_token" {
		t.Fatalf("errors = %+v, want invalid_refresh_token", document.Errors)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/auth/refresh", refreshDocument(secondRefresh), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after replay status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestRefreshRejectsInvalidTokens(t *testing.T) {
	router := newTestRouter(t)

	rec := doRequest(t, router, http.MethodPost, "/api/auth/refresh", "", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty document status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/auth/refresh", refreshDocument(""), "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty token status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Source == nil ||
		document.Errors[0].Source.Pointer != "/data/attributes/refresh_token" {
		t.Fatalf("errors = %+v, want a refresh_token pointer", document.Errors)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/auth/refresh", refreshDocument("not-a-token"), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown token status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	document = decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_refresh_token" {
		t.Fatalf("errors = %+v, want invalid_refresh_token", document.Errors)
	}
}

func TestLogoutRevokesTheRefreshToken(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	pair := loginTokens(t, router, "ada@example.com", "supersecret")

	if rec := doRequest(t, router, http.MethodPost, "/api/auth/logout", "", pair.access); rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	rec := doRequest(t, router, http.MethodPost, "/api/auth/refresh", refreshDocument(pair.refresh), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logout status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_refresh_token" {
		t.Fatalf("errors = %+v, want invalid_refresh_token", document.Errors)
	}
}

func TestLogoutRevokesTheAccessToken(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}

	access := loginAccessToken(t, router, "ada@example.com", "supersecret")
	if rec := doRequest(t, router, http.MethodGet, "/api/auth/me", "", access); rec.Code != http.StatusOK {
		t.Fatalf("me status = %d, want %d", rec.Code, http.StatusOK)
	}

	rec := doRequest(t, router, http.MethodPost, "/api/auth/logout", "", access)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d (body %s)", rec.Code, http.StatusNoContent, rec.Body)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/auth/me", "", access)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "token_revoked" {
		t.Fatalf("errors = %+v, want token_revoked", document.Errors)
	}

	// A new login is a new session and is not affected by the revocation.
	access = loginAccessToken(t, router, "ada@example.com", "supersecret")
	if rec := doRequest(t, router, http.MethodGet, "/api/auth/me", "", access); rec.Code != http.StatusOK {
		t.Fatalf("new session me status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestLogoutRequiresToken(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/logout", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "unauthorized" {
		t.Fatalf("errors = %+v, want unauthorized", document.Errors)
	}
}
