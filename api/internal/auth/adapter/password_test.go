package adapter

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func forgotPasswordDocument(email string) string {
	return fmt.Sprintf(`{"data":{"type":"password-resets","attributes":{"email":%q}}}`, email)
}

func resetPasswordDocument(token, password string) string {
	return fmt.Sprintf(
		`{"data":{"type":"password-resets","attributes":{"token":%q,"password":%q}}}`,
		token, password,
	)
}

func changePasswordDocument(current, next string) string {
	return fmt.Sprintf(
		`{"data":{"type":"password-changes","attributes":{"current_password":%q,"new_password":%q}}}`,
		current, next,
	)
}

func TestForgotPasswordIsUniformForKnownAndUnknownEmails(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}

	for _, email := range []string{"ada@example.com", "nobody@example.com"} {
		rec := doRequest(t, router, http.MethodPost, "/api/auth/password/forgot", forgotPasswordDocument(email), "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("forgot(%s) status = %d, want %d (body %s)", email, rec.Code, http.StatusNoContent, rec.Body)
		}
		if rec.Body.Len() != 0 {
			t.Errorf("forgot(%s) body = %q, want empty", email, rec.Body)
		}
		if got, want := rec.Header().Get("Cache-Control"), "no-store"; got != want {
			t.Errorf("Cache-Control = %q, want %q", got, want)
		}
	}

	if len(router.notifier.sent) != 1 {
		t.Fatalf("emails sent = %d, want only the registered account", len(router.notifier.sent))
	}
	if got, want := router.notifier.sent[0].to, "ada@example.com"; got != want {
		t.Errorf("email to = %q, want %q", got, want)
	}
	if router.notifier.sent[0].token == "" {
		t.Error("the reset token is empty")
	}
}

func TestForgotPasswordHidesDeliveryFailures(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	router.notifier.err = errors.New("smtp down")

	rec := doRequest(t, router, http.MethodPost, "/api/auth/password/forgot", forgotPasswordDocument("ada@example.com"), "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d so the endpoint does not reveal accounts", rec.Code, http.StatusNoContent)
	}
}

func TestForgotPasswordRejectsInvalidEmail(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/password/forgot",
		forgotPasswordDocument("not-an-email"), "")

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusUnprocessableEntity, rec.Body)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_attribute" {
		t.Fatalf("errors = %+v, want invalid_attribute", document.Errors)
	}
	if source := document.Errors[0].Source; source == nil || source.Pointer != "/data/attributes/email" {
		t.Fatalf("source = %+v, want /data/attributes/email", document.Errors[0].Source)
	}
}

func TestForgotPasswordRateLimitsPerEmail(t *testing.T) {
	router := newTestRouterWithLimit(t, 2)

	for i := 0; i < 2; i++ {
		rec := doRequestFrom(t, router, http.MethodPost, "/api/auth/password/forgot",
			forgotPasswordDocument("target@example.com"), "", fmt.Sprintf("198.51.100.%d:1234", 20+i))
		if rec.Code != http.StatusNoContent {
			t.Fatalf("attempt %d status = %d, want %d", i+1, rec.Code, http.StatusNoContent)
		}
	}

	rec := doRequestFrom(t, router, http.MethodPost, "/api/auth/password/forgot",
		forgotPasswordDocument("target@example.com"), "", "198.51.100.22:1234")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusTooManyRequests, rec.Body)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("Retry-After header is empty")
	}
}

func TestResetPasswordCompletesTheFlow(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	session := loginTokens(t, router, "ada@example.com", "supersecret")

	if rec := doRequest(t, router, http.MethodPost, "/api/auth/password/forgot",
		forgotPasswordDocument("ada@example.com"), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("forgot status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if len(router.notifier.sent) != 1 {
		t.Fatalf("emails sent = %d, want 1", len(router.notifier.sent))
	}
	token := router.notifier.sent[0].token

	rec := doRequest(t, router, http.MethodPost, "/api/auth/password/reset",
		resetPasswordDocument(token, "brandnewsecret"), "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("reset status = %d, want %d (body %s)", rec.Code, http.StatusNoContent, rec.Body)
	}

	// The old password and every session token issued before the reset stop
	// working.
	rec = doRequest(t, router, http.MethodPost, "/api/auth/login",
		loginDocument("ada@example.com", "supersecret"), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("old password status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/auth/me", "", session.access)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("old access token status = %d, want %d (body %s)", rec.Code, http.StatusUnauthorized, rec.Body)
	}
	if code := decodeErrors(t, rec).Errors[0].Code; code != "token_revoked" {
		t.Errorf("old access code = %q, want token_revoked", code)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/auth/refresh", refreshDocument(session.refresh), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("old refresh token status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	pair := loginTokens(t, router, "ada@example.com", "brandnewsecret")
	if pair.access == "" || pair.refresh == "" {
		t.Fatal("login with the new password returned no tokens")
	}

	// The reset token is single use.
	rec = doRequest(t, router, http.MethodPost, "/api/auth/password/reset",
		resetPasswordDocument(token, "anothersecret"), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("replay status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body)
	}
	if code := decodeErrors(t, rec).Errors[0].Code; code != "invalid_reset_token" {
		t.Errorf("replay code = %q, want invalid_reset_token", code)
	}
}

func TestResetPasswordRejectsInvalidToken(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/password/reset",
		resetPasswordDocument("not-a-token", "brandnewsecret"), "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if code := decodeErrors(t, rec).Errors[0].Code; code != "invalid_reset_token" {
		t.Errorf("code = %q, want invalid_reset_token", code)
	}
}

func TestResetPasswordKeepsTheTokenAfterAWeakPassword(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/password/forgot",
		forgotPasswordDocument("ada@example.com"), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("forgot status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	token := router.notifier.sent[0].token

	rec := doRequest(t, router, http.MethodPost, "/api/auth/password/reset", resetPasswordDocument(token, "short"), "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("weak password status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if source := decodeErrors(t, rec).Errors[0].Source; source == nil || source.Pointer != "/data/attributes/password" {
		t.Errorf("source = %+v, want /data/attributes/password", source)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/auth/password/reset", resetPasswordDocument(token, "brandnewsecret"), "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("valid reset after a weak attempt status = %d, want %d (body %s)", rec.Code, http.StatusNoContent, rec.Body)
	}
}

func TestChangePasswordEndsEverySession(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	first := loginTokens(t, router, "ada@example.com", "supersecret")
	second := loginTokens(t, router, "ada@example.com", "supersecret")

	rec := doRequest(t, router, http.MethodPost, "/api/auth/password/change",
		changePasswordDocument("supersecret", "brandnewsecret"), first.access)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("change status = %d, want %d (body %s)", rec.Code, http.StatusNoContent, rec.Body)
	}

	for name, token := range map[string]string{"first": first.access, "second": second.access} {
		rec := doRequest(t, router, http.MethodGet, "/api/auth/me", "", token)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s access token status = %d, want %d (body %s)", name, rec.Code, http.StatusUnauthorized, rec.Body)
		}
	}

	rec = doRequest(t, router, http.MethodPost, "/api/auth/refresh", refreshDocument(second.refresh), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("second refresh token status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/auth/login", loginDocument("ada@example.com", "supersecret"), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("old password status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if pair := loginTokens(t, router, "ada@example.com", "brandnewsecret"); pair.access == "" {
		t.Fatal("login with the new password returned no token")
	}
}

func TestChangePasswordRejectsWrongCurrentPassword(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	session := loginTokens(t, router, "ada@example.com", "supersecret")

	rec := doRequest(t, router, http.MethodPost, "/api/auth/password/change",
		changePasswordDocument("wrong-password", "brandnewsecret"), session.access)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body)
	}
	if code := decodeErrors(t, rec).Errors[0].Code; code != "invalid_current_password" {
		t.Errorf("code = %q, want invalid_current_password", code)
	}

	// The account is untouched: the current token and password still work.
	if rec := doRequest(t, router, http.MethodGet, "/api/auth/me", "", session.access); rec.Code != http.StatusOK {
		t.Fatalf("me status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestChangePasswordValidatesAttributes(t *testing.T) {
	router := newTestRouter(t)
	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register",
		registerDocument("ada@example.com", "Ada", "supersecret"), ""); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}
	session := loginTokens(t, router, "ada@example.com", "supersecret")

	tests := []struct {
		name      string
		body      string
		wantField string
	}{
		{name: "missing current", body: changePasswordDocument("", "brandnewsecret"), wantField: "current_password"},
		{name: "short new", body: changePasswordDocument("supersecret", "short"), wantField: "new_password"},
		{name: "same password", body: changePasswordDocument("supersecret", "supersecret"), wantField: "new_password"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, router, http.MethodPost, "/api/auth/password/change", tt.body, session.access)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusUnprocessableEntity, rec.Body)
			}
			document := decodeErrors(t, rec)
			if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_attribute" {
				t.Fatalf("errors = %+v, want invalid_attribute", document.Errors)
			}
			if source := document.Errors[0].Source; source == nil || source.Pointer != "/data/attributes/"+tt.wantField {
				t.Errorf("source = %+v, want /data/attributes/%s", source, tt.wantField)
			}
		})
	}
}

func TestChangePasswordRequiresAuthentication(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/password/change",
		changePasswordDocument("supersecret", "brandnewsecret"), "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestPasswordRecoveryResponsesAreNotCacheable(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/password/reset",
		resetPasswordDocument("nope", "brandnewsecret"), "")

	if got, want := rec.Header().Get("Cache-Control"), "no-store"; got != want {
		t.Errorf("Cache-Control = %q, want %q", got, want)
	}
}
