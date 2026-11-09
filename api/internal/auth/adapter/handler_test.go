package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"golang.org/x/crypto/bcrypt"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/auth/migrations"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

type errorDocument struct {
	Errors []struct {
		Status string `json:"status"`
		Code   string `json:"code"`
		Detail string `json:"detail"`
		Source *struct {
			Pointer string `json:"pointer"`
		} `json:"source"`
	} `json:"errors"`
}

type resourceDocument struct {
	Data struct {
		Type       string         `json:"type"`
		ID         string         `json:"id"`
		Attributes map[string]any `json:"attributes"`
	} `json:"data"`
}

// testRateLimitRequests is high enough that unrelated tests never hit the
// limiter; rate-limit tests build their own router with a low limit.
const testRateLimitRequests = 1000

// testServer is the assembled auth router plus the password reset notifier, so
// tests can read the token that would be emailed.
type testServer struct {
	*gin.Engine
	notifier *fakeNotifier
	users    *UserRepository
	access   *UserAccessRepository
	roles    *RoleRepository
}

// fakeNotifier records password reset emails instead of sending them.
type fakeNotifier struct {
	sent []sentReset
	err  error
}

type sentReset struct {
	to        string
	name      string
	token     string
	expiresAt time.Time
}

func (f *fakeNotifier) SendPasswordReset(_ context.Context, to, name, token string, expiresAt time.Time) error {
	f.sent = append(f.sent, sentReset{to: to, name: name, token: token, expiresAt: expiresAt})
	return f.err
}

// newTestRouter assembles the auth slice over an isolated in-memory database.
func newTestRouter(t *testing.T) *testServer {
	return newTestRouterWithLimit(t, testRateLimitRequests)
}

// newTestDB opens an isolated in-memory database with the auth migrations.
func newTestDB(t *testing.T) *bun.DB {
	t.Helper()

	db, err := database.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db, migrations.Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	return db
}

func newTestRouterWithLimit(t *testing.T, requests int) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db := newTestDB(t)

	users := NewUserRepository(db)
	hasher := NewBcryptHasher(bcrypt.MinCost)
	revocations := NewRevocationRepository(db)
	sessions := NewSessionRepository(db, time.Hour)
	changer := NewPasswordChangeRepository(db, users, sessions)
	resets := NewPasswordResetRepository(db)
	notifier := &fakeNotifier{}
	tokens := NewTokenService(TokenConfig{
		Secret:        testSecret,
		Issuer:        testIssuer,
		TTL:           time.Hour,
		Leeway:        time.Minute,
		Revocations:   revocations,
		TokenVersions: users,
	})
	login, err := usecase.NewLogin(users, hasher, tokens, sessions)
	if err != nil {
		t.Fatalf("NewLogin() error = %v", err)
	}
	limiter := web.NewLimiter(web.RateLimitConfig{Requests: requests, Window: time.Minute})
	getUser := usecase.NewGetUser(users)
	handler := NewHandler(Dependencies{
		Register:  usecase.NewRegister(users, hasher),
		Login:     login,
		Refresh:   usecase.NewRefresh(sessions, tokens, users),
		GetUser:   getUser,
		Logout:    usecase.NewLogout(revocations, sessions),
		Forgot:    usecase.NewRequestPasswordReset(users, resets, notifier, 30*time.Minute),
		Reset:     usecase.NewResetPassword(users, resets, sessions, hasher),
		Change:    usecase.NewChangePassword(users, changer, revocations, hasher),
		ListUsers: usecase.NewListUsers(users),
		Limiter:   limiter,
	})

	access := NewUserAccessRepository(db)
	permissionRepo := NewPermissionRepository(db)
	roleRepo := NewRoleRepository(db)
	permissions := usecase.NewPermissions(permissionRepo)
	roles := usecase.NewRoles(roleRepo, permissionRepo)
	userAccess := usecase.NewUserAccess(users, roleRepo, permissionRepo, access)
	accessHandler := NewAccessHandler(AccessDependencies{
		Permissions: permissions,
		Roles:       roles,
		UserAccess:  userAccess,
		GetUser:     getUser,
	})

	r := gin.New()
	limit := web.RateLimit(limiter, web.ClientIPKey)
	r.POST("/api/auth/register", limit, handler.Register)
	r.POST("/api/auth/login", limit, handler.Login)
	r.POST("/api/auth/refresh", limit, handler.Refresh)
	r.POST("/api/auth/password/forgot", limit, handler.ForgotPassword)
	r.POST("/api/auth/password/reset", limit, handler.ResetPassword)

	protected := r.Group("/api/auth", web.RequireAuth(tokens))
	protected.GET("/me", handler.Me)
	protected.POST("/logout", handler.Logout)
	protected.POST("/password/change", handler.ChangePassword)

	admin := r.Group("/api/admin", web.RequireAuth(tokens))
	admin.GET("/users", web.RequirePermission(access, domain.PermissionUsersList), handler.ListUsers)
	admin.GET("/users/:id", web.RequirePermission(access, domain.PermissionUsersRead), accessHandler.GetUser)
	admin.GET("/users/:id/roles", web.RequirePermission(access, domain.PermissionUsersRead), accessHandler.UserRoles)
	admin.PUT("/users/:id/roles", web.RequirePermission(access, domain.PermissionUsersRolesUpdate), accessHandler.SyncUserRoles)
	admin.GET("/users/:id/permissions", web.RequirePermission(access, domain.PermissionUsersRead), accessHandler.UserPermissions)
	admin.PUT("/users/:id/permissions", web.RequirePermission(access, domain.PermissionUsersPermissionsUpdate), accessHandler.SyncUserPermissions)

	admin.GET("/permissions", web.RequirePermission(access, domain.PermissionPermissionsList), accessHandler.ListPermissions)
	admin.GET("/permissions/:id", web.RequirePermission(access, domain.PermissionPermissionsRead), accessHandler.GetPermission)
	admin.POST("/permissions", web.RequirePermission(access, domain.PermissionPermissionsCreate), accessHandler.CreatePermission)
	admin.PATCH("/permissions/:id", web.RequirePermission(access, domain.PermissionPermissionsUpdate), accessHandler.UpdatePermission)
	admin.DELETE("/permissions/:id", web.RequirePermission(access, domain.PermissionPermissionsDelete), accessHandler.DeletePermission)

	admin.GET("/roles", web.RequirePermission(access, domain.PermissionRolesList), accessHandler.ListRoles)
	admin.GET("/roles/:id", web.RequirePermission(access, domain.PermissionRolesRead), accessHandler.GetRole)
	admin.POST("/roles", web.RequirePermission(access, domain.PermissionRolesCreate), accessHandler.CreateRole)
	admin.PATCH("/roles/:id", web.RequirePermission(access, domain.PermissionRolesUpdate), accessHandler.UpdateRole)
	admin.DELETE("/roles/:id", web.RequirePermission(access, domain.PermissionRolesDelete), accessHandler.DeleteRole)
	admin.GET("/roles/:id/permissions", web.RequirePermission(access, domain.PermissionRolesRead), accessHandler.RolePermissions)
	admin.PUT("/roles/:id/permissions", web.RequirePermission(access, domain.PermissionRolesPermissionsUpdate), accessHandler.SyncRolePermissions)

	return &testServer{Engine: r, notifier: notifier, users: users, access: access, roles: roleRepo}
}

func doRequest(t *testing.T, handler http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	return doRequestFrom(t, handler, method, path, body, token, "192.0.2.1:1234")
}

func doRequestFrom(t *testing.T, handler http.Handler, method, path, body, token, remoteAddr string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = remoteAddr
	req.Header.Set("Content-Type", web.MediaType)
	req.Header.Set("Accept", web.MediaType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func registerDocument(email, name, password string) string {
	return fmt.Sprintf(
		`{"data":{"type":"users","attributes":{"email":%q,"name":%q,"password":%q}}}`,
		email, name, password,
	)
}

func loginDocument(email, password string) string {
	return fmt.Sprintf(
		`{"data":{"type":"sessions","attributes":{"email":%q,"password":%q}}}`,
		email, password,
	)
}

func decodeResource(t *testing.T, rec *httptest.ResponseRecorder) resourceDocument {
	t.Helper()
	var document resourceDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	return document
}

func decodeErrors(t *testing.T, rec *httptest.ResponseRecorder) errorDocument {
	t.Helper()
	var document errorDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	return document
}

func TestRegisterReturnsCreatedUser(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/register",
		registerDocument(" Ada@Example.COM ", " Ada Lovelace ", "supersecret"), "")

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
	}
	if got, want := rec.Header().Get("Content-Type"), web.MediaType; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}

	document := decodeResource(t, rec)
	if got, want := document.Data.Type, "users"; got != want {
		t.Errorf("type = %q, want %q", got, want)
	}
	if _, err := uuid.Parse(document.Data.ID); err != nil {
		t.Errorf("id = %q, want a UUID", document.Data.ID)
	}
	if got, want := document.Data.Attributes["email"], "ada@example.com"; got != want {
		t.Errorf("email = %v, want %q", got, want)
	}
	if got, want := document.Data.Attributes["name"], "Ada Lovelace"; got != want {
		t.Errorf("name = %v, want %q", got, want)
	}
	if document.Data.Attributes["created_at"] == "" || document.Data.Attributes["updated_at"] == "" {
		t.Error("timestamps are missing from the resource")
	}
	for _, secret := range []string{"password", "password_hash"} {
		if _, ok := document.Data.Attributes[secret]; ok {
			t.Errorf("resource exposes %q", secret)
		}
	}
}

func TestRegisterAcceptsClientID(t *testing.T) {
	id := uuid.NewString()
	body := fmt.Sprintf(
		`{"data":{"type":"users","id":%q,"attributes":{"email":"ada@example.com","name":"Ada","password":"supersecret"}}}`,
		id,
	)

	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/register", body, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
	}
	if got := decodeResource(t, rec).Data.ID; got != id {
		t.Errorf("id = %q, want the client id %q", got, id)
	}

	rec = doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/register",
		strings.Replace(body, id, "not-a-uuid", 1), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_id" {
		t.Fatalf("errors = %+v, want invalid_id", document.Errors)
	}
	if pointer := document.Errors[0].Source; pointer == nil || pointer.Pointer != "/data/id" {
		t.Fatalf("source = %+v, want /data/id", pointer)
	}
}

func TestRegisterRejectsDuplicateEmail(t *testing.T) {
	router := newTestRouter(t)
	body := registerDocument("ada@example.com", "Ada", "supersecret")

	if rec := doRequest(t, router, http.MethodPost, "/api/auth/register", body, ""); rec.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want %d", rec.Code, http.StatusCreated)
	}

	rec := doRequest(t, router, http.MethodPost, "/api/auth/register", body, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusConflict, rec.Body)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "conflict" {
		t.Fatalf("errors = %+v, want conflict", document.Errors)
	}
}

func TestRegisterValidationErrors(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/register",
		`{"data":{"type":"users","attributes":{"email":"nope","name":"","password":"short"}}}`, "")

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusUnprocessableEntity, rec.Body)
	}

	document := decodeErrors(t, rec)
	if len(document.Errors) != 3 {
		t.Fatalf("errors = %+v, want email, name and password", document.Errors)
	}
	pointers := map[string]bool{}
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
			t.Errorf("missing error pointer %q in %+v", want, document.Errors)
		}
	}
}

func TestRegisterRejectsInvalidDocument(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodPost, "/api/auth/register", `{"data":`, "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	document := decodeErrors(t, rec)
	if len(document.Errors) != 1 || document.Errors[0].Code != "invalid_document" {
		t.Fatalf("errors = %+v, want invalid_document", document.Errors)
	}
}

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

// TestAdminUsersEnforcesRole covers the whole role flow: a fresh account is a
// regular user, the admin route denies it, a live role change applies without a
// new login, and the listing never exposes password hashes.
func TestAdminUsersEnforcesRole(t *testing.T) {
	router := newTestRouter(t)
	for _, body := range []string{
		registerDocument("ada@example.com", "Ada", "supersecret"),
		registerDocument("grace@example.com", "Grace", "supersecret"),
	} {
		if rec := doRequest(t, router, http.MethodPost, "/api/auth/register", body, ""); rec.Code != http.StatusCreated {
			t.Fatalf("register status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
		}
	}

	access := loginAccessToken(t, router, "ada@example.com", "supersecret")

	rec := doRequest(t, router, http.MethodGet, "/api/admin/users", "", access)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("user status = %d, want %d (body %s)", rec.Code, http.StatusForbidden, rec.Body)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "forbidden" {
		t.Fatalf("errors = %+v, want forbidden", document.Errors)
	}

	// Roles and permissions are read from the database on every request, so the
	// token issued before the promotion keeps working.
	admin, err := router.roles.ByName(context.Background(), domain.RoleAdminName)
	if err != nil {
		t.Fatalf("RoleByName() error = %v", err)
	}
	user, err := router.users.ByEmail(context.Background(), "ada@example.com")
	if err != nil {
		t.Fatalf("ByEmail() error = %v", err)
	}
	if err := router.access.AddRole(context.Background(), user.ID, admin.ID); err != nil {
		t.Fatalf("AddRole() error = %v", err)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/admin/users", "", access)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}

	var document struct {
		Data []struct {
			Type       string         `json:"type"`
			ID         string         `json:"id"`
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(document.Data) != 2 {
		t.Fatalf("accounts = %d, want 2", len(document.Data))
	}
	for _, account := range document.Data {
		for _, secret := range []string{"password", "password_hash"} {
			if _, ok := account.Attributes[secret]; ok {
				t.Errorf("listing exposes %q", secret)
			}
		}
	}
}

func TestAdminUsersRequiresToken(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodGet, "/api/admin/users", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
