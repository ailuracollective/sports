// Package auth is the authentication feature slice: accounts, credential
// checks and JWT access tokens.
package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/auth/adapter"
	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/auth/migrations"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/config"
	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// tokenLeeway tolerates small clock differences between the instance that
// signs a token and the one that verifies it.
const tokenLeeway = 30 * time.Second

// TokenService is the token verifier and issuer shared by the auth routes
// and by other slices that mount their own protected routes.
type TokenService interface {
	web.Authenticator
	usecase.TokenIssuer
}

// Permissions returns the permission checker shared by every admin route.
// The composition root hands it to other slices so their Register functions
// can enforce named permissions without importing the auth adapter.
func Permissions(db *bun.DB) web.PermissionChecker {
	return adapter.NewUserAccessRepository(db)
}

// Authenticator returns the token verifier and issuer shared by the auth
// routes and by other slices. The composition root builds it once and passes
// it to Auth.Register and to the slices that mount their own protected
// routes, so every route verifies tokens exactly like the auth routes do.
func Authenticator(cfg config.Config, db *bun.DB) TokenService {
	users := adapter.NewUserRepository(db)
	revocations := adapter.NewRevocationRepository(db)
	return adapter.NewTokenService(adapter.TokenConfig{
		Secret:        []byte(cfg.JWTSecret),
		Issuer:        cfg.JWTIssuer,
		TTL:           cfg.JWTTTL,
		Leeway:        tokenLeeway,
		Revocations:   revocations,
		TokenVersions: users,
	})
}

// Migrations returns the auth schema migrations for the composition root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}

// Bootstrap runs the slice's startup side effects before serving, so route
// registration stays pure. It promotes the configured administrators;
// addresses without an account are logged, not created: ADMIN_EMAILS never
// grants admin through registration.
func Bootstrap(cfg config.Config, db *bun.DB) error {
	users := adapter.NewUserRepository(db)
	roleRepo := adapter.NewRoleRepository(db)
	access := adapter.NewUserAccessRepository(db)
	missing, err := usecase.NewPromoteAdmins(users, roleRepo, access).Execute(context.Background(), cfg.AdminEmails)
	if err != nil {
		return err
	}
	for _, email := range missing {
		log.Warn().Str("email", email).Msg("api: ADMIN_EMAILS entry has no account; it was not promoted")
	}
	return nil
}

// Register mounts the authentication routes on r. store is the process-wide
// cache from the composition root; only the auth namespace is touched.
// tokens is the shared token verifier and issuer from the composition root.
// mailTransport delivers password reset emails. idempotencyService backs the
// opt-in route middleware; a nil service fails startup instead of leaving a
// protected route without its contract.
func Register(r *gin.Engine, cfg config.Config, db *bun.DB, store cache.Store, mailTransport mail.Transport, idempotencyService *idempotency.Service, tokens TokenService) error {
	users := adapter.NewUserRepository(db)
	hasher := adapter.NewBcryptHasher(adapter.DefaultBcryptCost)
	revocations := adapter.NewRevocationRepository(db)

	permissionRepo := adapter.NewPermissionRepository(db)
	roleRepo := adapter.NewRoleRepository(db)
	access := adapter.NewUserAccessRepository(db)
	permissions := usecase.NewPermissions(permissionRepo)
	roles := usecase.NewRoles(roleRepo, permissionRepo)
	userAccess := usecase.NewUserAccess(users, roleRepo, permissionRepo, access)

	notifier, err := adapter.NewPasswordResetNotifier(adapter.PasswordResetNotifierConfig{
		From:      cfg.MailFrom,
		WebURL:    cfg.WebURL,
		Transport: mailTransport,
	})
	if err != nil {
		return fmt.Errorf("build password reset notifier: %w", err)
	}

	sessions := adapter.NewSessionRepository(db, cfg.RefreshTTL)
	resets := adapter.NewPasswordResetRepository(db)
	changer := adapter.NewPasswordChangeRepository(db, users, sessions)
	login, err := usecase.NewLogin(users, hasher, tokens, sessions)
	if err != nil {
		return err
	}

	// Rate limiting is shared: the fixed windows are counters in the auth
	// cache namespace, so every instance enforces the same budget.
	scoped, err := store.WithNamespace("auth")
	if err != nil {
		return fmt.Errorf("scope rate-limit windows: %w", err)
	}
	limiter := web.NewSharedLimiter(scoped, web.RateLimitConfig{
		Requests: cfg.RateLimitRequests,
		Window:   cfg.RateLimitWindow,
	})

	getUser := usecase.NewGetUser(users)
	handler := adapter.NewHandler(adapter.Dependencies{
		Register:  usecase.NewRegister(users, hasher),
		Login:     login,
		Refresh:   usecase.NewRefresh(sessions, tokens, users),
		GetUser:   getUser,
		Logout:    usecase.NewLogout(revocations, sessions),
		Forgot:    usecase.NewRequestPasswordReset(users, resets, notifier, cfg.PasswordResetTTL),
		Reset:     usecase.NewResetPassword(users, resets, sessions, hasher),
		Change:    usecase.NewChangePassword(users, changer, revocations, hasher),
		ListUsers: usecase.NewListUsers(users),
		Limiter:   limiter,
	})

	accessHandler := adapter.NewAccessHandler(adapter.AccessDependencies{
		Permissions: permissions,
		Roles:       roles,
		UserAccess:  userAccess,
		GetUser:     getUser,
	})

	// Only the administration mutations whose retry changes the answer opt in.
	// Building the middleware validates every scope at startup.
	idem, err := newIdempotentAdminHandlers(idempotencyService)
	if err != nil {
		return err
	}

	// Registration, login, refresh and password recovery share a per-address
	// budget; login and recovery also have their own per-email budgets inside
	// the handler.
	authLimit := web.RateLimit(limiter, web.ClientIPKey)
	r.POST("/api/auth/register", authLimit, handler.Register)
	r.POST("/api/auth/login", authLimit, handler.Login)
	r.POST("/api/auth/refresh", authLimit, handler.Refresh)
	r.POST("/api/auth/password/forgot", authLimit, handler.ForgotPassword)
	r.POST("/api/auth/password/reset", authLimit, handler.ResetPassword)

	protected := r.Group("/api/auth", web.RequireAuth(tokens))
	protected.GET("/me", handler.Me)
	protected.POST("/logout", handler.Logout)
	protected.POST("/password/change", handler.ChangePassword)

	// Every admin route declares the permission it needs; /api/admin is no
	// longer a wildcard. Permissions are resolved from the database per request.
	admin := r.Group("/api/admin", web.RequireAuth(tokens))
	admin.GET("/users", web.RequirePermission(access, domain.PermissionUsersList), handler.ListUsers)
	admin.GET("/users/:id", web.RequirePermission(access, domain.PermissionUsersRead), accessHandler.GetUser)
	admin.GET("/users/:id/roles", web.RequirePermission(access, domain.PermissionUsersRead), accessHandler.UserRoles)
	admin.PUT("/users/:id/roles", web.RequirePermission(access, domain.PermissionUsersRolesUpdate), accessHandler.SyncUserRoles)
	admin.GET("/users/:id/permissions", web.RequirePermission(access, domain.PermissionUsersRead), accessHandler.UserPermissions)
	admin.PUT("/users/:id/permissions", web.RequirePermission(access, domain.PermissionUsersPermissionsUpdate), accessHandler.SyncUserPermissions)

	admin.GET("/permissions", web.RequirePermission(access, domain.PermissionPermissionsList), accessHandler.ListPermissions)
	admin.GET("/permissions/:id", web.RequirePermission(access, domain.PermissionPermissionsRead), accessHandler.GetPermission)
	admin.POST("/permissions", web.RequirePermission(access, domain.PermissionPermissionsCreate), idem.createPermission, accessHandler.CreatePermission)
	admin.PATCH("/permissions/:id", web.RequirePermission(access, domain.PermissionPermissionsUpdate), accessHandler.UpdatePermission)
	admin.DELETE("/permissions/:id", web.RequirePermission(access, domain.PermissionPermissionsDelete), idem.deletePermission, accessHandler.DeletePermission)

	admin.GET("/roles", web.RequirePermission(access, domain.PermissionRolesList), accessHandler.ListRoles)
	admin.GET("/roles/:id", web.RequirePermission(access, domain.PermissionRolesRead), accessHandler.GetRole)
	admin.POST("/roles", web.RequirePermission(access, domain.PermissionRolesCreate), idem.createRole, accessHandler.CreateRole)
	admin.PATCH("/roles/:id", web.RequirePermission(access, domain.PermissionRolesUpdate), accessHandler.UpdateRole)
	admin.DELETE("/roles/:id", web.RequirePermission(access, domain.PermissionRolesDelete), idem.deleteRole, accessHandler.DeleteRole)
	admin.GET("/roles/:id/permissions", web.RequirePermission(access, domain.PermissionRolesRead), accessHandler.RolePermissions)
	admin.PUT("/roles/:id/permissions", web.RequirePermission(access, domain.PermissionRolesPermissionsUpdate), accessHandler.SyncRolePermissions)
	return nil
}

// idempotentAdminHandlers are the opt-in middleware of the administration
// mutations. Each one sits between the permission check and the handler, so an
// unauthorised caller keeps the existing 403 and never needs a key.
type idempotentAdminHandlers struct {
	createPermission gin.HandlerFunc
	createRole       gin.HandlerFunc
	deletePermission gin.HandlerFunc
	deleteRole       gin.HandlerFunc
}

// newIdempotentAdminHandlers builds one middleware per protected operation and
// validates its scope now, so a composition mistake fails at startup.
func newIdempotentAdminHandlers(service *idempotency.Service) (idempotentAdminHandlers, error) {
	var handlers idempotentAdminHandlers
	var err error
	if handlers.createPermission, err = idempotentHandler(service, "admin.permissions.create"); err != nil {
		return idempotentAdminHandlers{}, err
	}
	if handlers.createRole, err = idempotentHandler(service, "admin.roles.create"); err != nil {
		return idempotentAdminHandlers{}, err
	}
	if handlers.deletePermission, err = idempotentHandler(service, "admin.permissions.delete"); err != nil {
		return idempotentAdminHandlers{}, err
	}
	if handlers.deleteRole, err = idempotentHandler(service, "admin.roles.delete"); err != nil {
		return idempotentAdminHandlers{}, err
	}
	return handlers, nil
}

// idempotentHandler builds and names the middleware of one protected scope.
func idempotentHandler(service *idempotency.Service, scope string) (gin.HandlerFunc, error) {
	handler, err := web.Idempotent(service, web.IdempotencyConfig{Scope: scope})
	if err != nil {
		return nil, fmt.Errorf("idempotency %s: %w", scope, err)
	}
	return handler, nil
}
