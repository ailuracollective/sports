package function

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/auth"
	"github.com/ailuracollective/sports/api/internal/auth/adapter"
	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/cache/valkey"
	"github.com/ailuracollective/sports/api/internal/platform/config"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// integrationPassword satisfies the account password rules and keeps the
// production hasher's work factor. Nothing here is a real credential.
const integrationPassword = "supersecret"

// idempotencyApp is the production route graph assembled over an isolated
// database and a real Valkey. The process-wide singletons stay untouched.
type idempotencyApp struct {
	router       *gin.Engine
	db           *bun.DB
	store        *valkey.Store
	reservations cache.IdempotencyStore
	service      *idempotency.Service
}

// TestIntegrationAdminIdempotency covers the four protected mutations end to
// end: the real router, the real auth and permission middleware, and a real
// Valkey reservation store.
func TestIntegrationAdminIdempotency(t *testing.T) {
	app := newIdempotencyApp(t)
	token := app.adminToken(t)

	t.Run("every protected mutation requires a key", func(t *testing.T) {
		requests := []struct {
			name string
			path string
			body string
		}{
			{name: "create permission", path: "/api/admin/permissions", body: permissionDocument("idempotency.missing")},
			{name: "create role", path: "/api/admin/roles", body: roleDocument("idempotency-missing")},
			{name: "delete permission", path: "/api/admin/permissions/" + uuid.NewString()},
			{name: "delete role", path: "/api/admin/roles/" + uuid.NewString()},
		}
		for _, tt := range requests {
			t.Run(tt.name, func(t *testing.T) {
				method := http.MethodPost
				if strings.HasPrefix(tt.path, "/api/admin/permissions/") || strings.HasPrefix(tt.path, "/api/admin/roles/") {
					method = http.MethodDelete
				}
				rec := app.do(t, method, tt.path, tt.body, token, "")
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body)
				}
				if got := errorCode(t, rec); got != "idempotency_key_required" {
					t.Errorf("error code = %q, want idempotency_key_required", got)
				}
			})
		}
	})

	// A create is the clearest replay case: the stored 201 is returned without
	// running the handler again, so the catalog keeps one entry.
	var permissionID string
	t.Run("create replays and rejects key reuse", func(t *testing.T) {
		body := permissionDocument("idempotency.replay")
		first := app.do(t, http.MethodPost, "/api/admin/permissions", body, token, "create-replay")
		if first.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d (body %s)", first.Code, http.StatusCreated, first.Body)
		}
		permissionID = resourceID(t, first)

		replay := app.do(t, http.MethodPost, "/api/admin/permissions", body, token, "create-replay")
		if replay.Code != http.StatusCreated {
			t.Fatalf("replay status = %d, want %d (body %s)", replay.Code, http.StatusCreated, replay.Body)
		}
		if got, want := replay.Body.String(), first.Body.String(); got != want {
			t.Errorf("replay body = %s, want the stored body %s", got, want)
		}
		permissions, err := adapter.NewPermissionRepository(app.db).List(context.Background())
		if err != nil {
			t.Fatalf("list permissions: %v", err)
		}
		var found int
		for _, permission := range permissions {
			if permission.Name == "idempotency.replay" {
				found++
			}
		}
		if found != 1 {
			t.Errorf("permissions named idempotency.replay = %d, want 1: the handler ran again", found)
		}

		mismatch := app.do(t, http.MethodPost, "/api/admin/permissions", permissionDocument("idempotency.mismatch"), token, "create-replay")
		if mismatch.Code != http.StatusUnprocessableEntity {
			t.Fatalf("mismatch status = %d, want %d (body %s)", mismatch.Code, http.StatusUnprocessableEntity, mismatch.Body)
		}
		if got := errorCode(t, mismatch); got != "idempotency_key_reused" {
			t.Errorf("mismatch code = %q, want idempotency_key_reused", got)
		}
	})

	t.Run("delete replays instead of reporting not found", func(t *testing.T) {
		created := app.do(t, http.MethodPost, "/api/admin/roles", roleDocument("idempotency-delete"), token, "create-delete")
		if created.Code != http.StatusCreated {
			t.Fatalf("create status = %d, want %d (body %s)", created.Code, http.StatusCreated, created.Body)
		}
		roleID := resourceID(t, created)

		path := "/api/admin/roles/" + roleID
		first := app.do(t, http.MethodDelete, path, "", token, "delete-replay")
		if first.Code != http.StatusNoContent {
			t.Fatalf("delete status = %d, want %d (body %s)", first.Code, http.StatusNoContent, first.Body)
		}
		replay := app.do(t, http.MethodDelete, path, "", token, "delete-replay")
		if replay.Code != http.StatusNoContent {
			t.Fatalf("delete replay status = %d, want %d (body %s)", replay.Code, http.StatusNoContent, replay.Body)
		}
	})

	// A mutation outside the opt-in set keeps its previous contract: no key is
	// required and the handler runs normally.
	t.Run("unrelated mutation keeps working without a key", func(t *testing.T) {
		body := fmt.Sprintf(`{"data":{"type":"permissions","id":%q,"attributes":{"description":"patched"}}}`, permissionID)
		rec := app.do(t, http.MethodPatch, "/api/admin/permissions/"+permissionID, body, token, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
		}
	})
}

// TestIntegrationIdempotentConcurrentConflict proves a second identical
// request is rejected while the first one still runs, and that the completed
// response replays afterwards.
func TestIntegrationIdempotentConcurrentConflict(t *testing.T) {
	store := newIntegrationValkey(t, integrationNamespace())
	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}
	service, err := newIdempotencyService(config.Config{}, reservations)
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}

	var calls atomic.Int32
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	router := idempotentTestRouter(t, service, "test.concurrent", func(c *gin.Context) {
		calls.Add(1)
		started <- struct{}{}
		<-release
		c.JSON(http.StatusOK, gin.H{"data": "done"})
	})

	first := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		router.ServeHTTP(first, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "concurrent-key"))
		close(done)
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the first request never reached the handler")
	}

	second := httptest.NewRecorder()
	router.ServeHTTP(second, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "concurrent-key"))
	if second.Code != http.StatusConflict {
		t.Fatalf("concurrent status = %d, want %d (body %s)", second.Code, http.StatusConflict, second.Body)
	}
	if got := errorCode(t, second); got != "idempotency_in_progress" {
		t.Errorf("concurrent code = %q, want idempotency_in_progress", got)
	}

	close(release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the first request did not finish")
	}
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d (body %s)", first.Code, http.StatusOK, first.Body)
	}

	replay := httptest.NewRecorder()
	router.ServeHTTP(replay, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "concurrent-key"))
	if replay.Code != http.StatusOK {
		t.Fatalf("replay status = %d, want %d (body %s)", replay.Code, http.StatusOK, replay.Body)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("handler calls = %d, want 1", got)
	}
}

// TestIntegrationIdempotentRetainsAfterClientDisconnect proves a client that
// hangs up mid-handler still gets replay: the reservation outlives the canceled
// request context, so the retry does not execute the handler again.
func TestIntegrationIdempotentRetainsAfterClientDisconnect(t *testing.T) {
	store := newIntegrationValkey(t, integrationNamespace())
	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}
	service, err := newIdempotencyService(config.Config{}, reservations)
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}

	var calls atomic.Int32
	cancel := context.CancelFunc(func() {})
	router := idempotentTestRouter(t, service, "test.disconnect", func(c *gin.Context) {
		calls.Add(1)
		// The client hangs up mid-request: the context dies after the
		// handler ran, before the store retains the response.
		cancel()
		c.JSON(http.StatusOK, gin.H{"data": "done"})
	})

	req := idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "disconnect-key")
	reqCtx, stop := context.WithCancel(req.Context())
	cancel = stop
	defer stop()

	first := httptest.NewRecorder()
	router.ServeHTTP(first, req.WithContext(reqCtx))
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d (body %s)", first.Code, http.StatusOK, first.Body)
	}

	replay := httptest.NewRecorder()
	router.ServeHTTP(replay, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "disconnect-key"))
	if replay.Code != http.StatusOK {
		t.Fatalf("replay status = %d, want %d (body %s)", replay.Code, http.StatusOK, replay.Body)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("handler calls = %d, want 1: the reservation did not survive the canceled context", got)
	}
}

// TestIntegrationIdempotentExpiry proves a completed response stops replaying
// once its retention TTL elapses.
func TestIntegrationIdempotentExpiry(t *testing.T) {
	store := newIntegrationValkey(t, integrationNamespace())
	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}
	service, err := newIdempotencyService(config.Config{IdempotencyRetentionTTL: 50 * time.Millisecond}, reservations)
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}

	var calls atomic.Int32
	router := idempotentTestRouter(t, service, "test.expiry", func(c *gin.Context) {
		calls.Add(1)
		c.JSON(http.StatusOK, gin.H{"call": calls.Load()})
	})

	if rec := httptest.NewRecorder(); true {
		router.ServeHTTP(rec, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "expiry-key"))
		if rec.Code != http.StatusOK {
			t.Fatalf("first status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
		}
	}
	router.ServeHTTP(httptest.NewRecorder(), idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "expiry-key"))
	if got := calls.Load(); got != 1 {
		t.Fatalf("handler calls before expiry = %d, want 1", got)
	}

	time.Sleep(200 * time.Millisecond)

	after := httptest.NewRecorder()
	router.ServeHTTP(after, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "expiry-key"))
	if after.Code != http.StatusOK {
		t.Fatalf("post-expiry status = %d, want %d (body %s)", after.Code, http.StatusOK, after.Body)
	}
	if got := calls.Load(); got != 2 {
		t.Errorf("handler calls after expiry = %d, want 2", got)
	}
}

// TestIntegrationIdempotentOutage proves an unreachable reservation store
// fails closed with 503 instead of running the protected operation.
func TestIntegrationIdempotentOutage(t *testing.T) {
	store, err := valkey.Open(valkey.Options{
		Host:        "127.0.0.1",
		Port:        closedPort(t),
		Namespace:   integrationNamespace(),
		DefaultTTL:  time.Minute,
		Timeout:     200 * time.Millisecond,
		DialTimeout: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}
	service, err := newIdempotencyService(config.Config{}, reservations)
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}

	var ran atomic.Bool
	router := idempotentTestRouter(t, service, "test.outage", func(c *gin.Context) {
		ran.Store(true)
		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "outage-key"))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusServiceUnavailable, rec.Body)
	}
	if got := errorCode(t, rec); got != "idempotency_unavailable" {
		t.Errorf("error code = %q, want idempotency_unavailable", got)
	}
	if ran.Load() {
		t.Error("the protected handler ran during an outage")
	}
}

// newIdempotencyApp assembles the production graph over an isolated SQLite
// database and a real Valkey store. It skips unless CACHE_TEST_ADDR is set.
func newIdempotencyApp(t *testing.T) *idempotencyApp {
	t.Helper()

	db, err := database.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db, auth.Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	store := newIntegrationValkey(t, integrationNamespace())
	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}

	cfg := config.Config{
		JWTSecret:         strings.Repeat("s", config.MinJWTSecretLength),
		JWTIssuer:         "sports-integration",
		JWTTTL:            time.Hour,
		RefreshTTL:        time.Hour,
		RateLimitRequests: 1000,
		RateLimitWindow:   time.Minute,
		PasswordResetTTL:  30 * time.Minute,
		WebURL:            "http://localhost:3000",
		MailFrom:          "no-reply@sports.local",
		MailAdapter:       "logger",
		AllowedOrigins:    []string{"*"},
		AllowedMethods:    []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:    []string{"Content-Type", "Authorization", "Idempotency-Key"},
	}
	service, err := newIdempotencyService(cfg, reservations)
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}
	router, err := buildRouter(cfg, zerolog.Nop(), db, store, service)
	if err != nil {
		t.Fatalf("buildRouter() error = %v", err)
	}
	return &idempotencyApp{router: router, db: db, store: store, reservations: reservations, service: service}
}

// newIntegrationValkey opens the real store used by the integration tests and
// skips when no Valkey address is configured.
func newIntegrationValkey(t *testing.T, namespace string) *valkey.Store {
	t.Helper()

	address := os.Getenv("CACHE_TEST_ADDR")
	if address == "" {
		t.Skip("CACHE_TEST_ADDR is not set; start Valkey with `docker compose up -d valkey`")
	}
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("CACHE_TEST_ADDR %q is not host:port: %v", address, err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("CACHE_TEST_ADDR %q has an invalid port: %v", address, err)
	}
	db := 0
	if raw := os.Getenv("CACHE_TEST_DB"); raw != "" {
		db, err = strconv.Atoi(raw)
		if err != nil {
			t.Fatalf("CACHE_TEST_DB %q is not an integer: %v", raw, err)
		}
	}

	store, err := valkey.Open(valkey.Options{
		Host:        host,
		Port:        port,
		Password:    os.Getenv("CACHE_TEST_PASSWORD"),
		DB:          db,
		Namespace:   namespace,
		DefaultTTL:  time.Minute,
		Timeout:     2 * time.Second,
		DialTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := store.Clear(ctx); err != nil {
			t.Logf("cleanup Clear() error = %v", err)
		}
		if err := store.Close(); err != nil {
			t.Logf("cleanup Close() error = %v", err)
		}
	})
	return store
}

// adminToken registers an account, grants it the built-in admin role and logs
// in, so the requests exercise the real authentication and permission wiring.
func (a *idempotencyApp) adminToken(t *testing.T) string {
	t.Helper()

	email := "admin-" + uuid.NewString() + "@example.com"
	register := fmt.Sprintf(
		`{"data":{"type":"users","attributes":{"email":%q,"name":"Integration Admin","password":%q}}}`,
		email, integrationPassword,
	)
	created := a.do(t, http.MethodPost, "/api/auth/register", register, "", "")
	if created.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d (body %s)", created.Code, http.StatusCreated, created.Body)
	}
	userID := resourceID(t, created)

	role, err := adapter.NewRoleRepository(a.db).ByName(context.Background(), "admin")
	if err != nil {
		t.Fatalf("admin role: %v", err)
	}
	if err := adapter.NewUserAccessRepository(a.db).AddRole(context.Background(), userID, role.ID); err != nil {
		t.Fatalf("grant admin role: %v", err)
	}

	login := fmt.Sprintf(
		`{"data":{"type":"sessions","attributes":{"email":%q,"password":%q}}}`,
		email, integrationPassword,
	)
	session := a.do(t, http.MethodPost, "/api/auth/login", login, "", "")
	if session.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d (body %s)", session.Code, http.StatusOK, session.Body)
	}
	var document struct {
		Data struct {
			Attributes struct {
				AccessToken string `json:"access_token"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(session.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if document.Data.Attributes.AccessToken == "" {
		t.Fatal("access_token is empty")
	}
	return document.Data.Attributes.AccessToken
}

// do sends one JSON:API request through the assembled router.
func (a *idempotencyApp) do(t *testing.T, method, path, body, token, key string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", web.MediaType)
	req.Header.Set("Accept", web.MediaType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set(web.IdempotencyKeyHeader, key)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

// idempotentTestRouter mounts the real middleware on one route with a stable
// actor, so concurrency, expiry and outage need no authentication stack.
func idempotentTestRouter(t *testing.T, service *idempotency.Service, scope string, handler gin.HandlerFunc) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	middleware, err := web.Idempotent(service, web.IdempotencyConfig{
		Scope: scope,
		Actor: func(*gin.Context) (string, bool) { return "integration-actor", true },
	})
	if err != nil {
		t.Fatalf("Idempotent() error = %v", err)
	}
	router := gin.New()
	router.POST("/protected", middleware, handler)
	return router
}

func idempotentRequest(method, path, body, key string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(web.IdempotencyKeyHeader, key)
	return req
}

// integrationNamespace returns a fresh lowercase namespace so parallel runs
// never share reservation keys.
func integrationNamespace() string {
	return "sports-it-" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
}

// closedPort returns a port nothing listens on, so the store classifies its
// connection failure as an outage.
func closedPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}
	return port
}

func permissionDocument(name string) string {
	return fmt.Sprintf(`{"data":{"type":"permissions","attributes":{"name":%q,"description":"integration test"}}}`, name)
}

func roleDocument(name string) string {
	return fmt.Sprintf(`{"data":{"type":"roles","attributes":{"name":%q,"description":"integration test"}}}`, name)
}

func resourceID(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var document struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode resource: %v", err)
	}
	if document.Data.ID == "" {
		t.Fatalf("resource id is empty (body %s)", rec.Body)
	}
	return document.Data.ID
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var document struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode error document: %v", err)
	}
	if len(document.Errors) == 0 {
		return ""
	}
	return document.Errors[0].Code
}
