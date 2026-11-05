// Package auth is the authentication feature slice: accounts, credential
// checks and JWT access tokens.
package auth

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/auth/adapter"
	"github.com/ailuracollective/sports/api/internal/auth/migrations"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/authz"
	"github.com/ailuracollective/sports/api/internal/platform/config"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// tokenLeeway tolerates small clock differences between the instance that
// signs a token and the one that verifies it.
const tokenLeeway = 30 * time.Second

// Migrations returns the auth schema migrations for the composition root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}

// Register mounts the authentication routes on r.
func Register(r *gin.Engine, cfg config.Config, db *bun.DB) error {
	users := adapter.NewUserRepository(db)
	hasher := adapter.NewBcryptHasher(adapter.DefaultBcryptCost)
	revocations := adapter.NewRevocationRepository(db)
	tokens := adapter.NewTokenService(adapter.TokenConfig{
		Secret:        []byte(cfg.JWTSecret),
		Issuer:        cfg.JWTIssuer,
		TTL:           cfg.JWTTTL,
		Leeway:        tokenLeeway,
		Revocations:   revocations,
		TokenVersions: users,
	})

	enforcer, err := authz.New()
	if err != nil {
		return err
	}
	roles := adapter.NewRoleResolver(users)

	// Promote configured administrators before serving. Addresses without an
	// account are logged, not created: ADMIN_EMAILS never grants admin through
	// registration.
	missing, err := usecase.NewPromoteAdmins(users).Execute(context.Background(), cfg.AdminEmails)
	if err != nil {
		return err
	}
	for _, email := range missing {
		log.Warn().Str("email", email).Msg("api: ADMIN_EMAILS entry has no account; it was not promoted")
	}

	mailer, err := adapter.NewMailer(adapter.MailerConfig{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		From:     cfg.SMTPFrom,
		WebURL:   cfg.WebURL,
		TLS:      cfg.SMTPTLS,
	})
	if err != nil {
		return err
	}

	sessions := adapter.NewSessionRepository(db, cfg.RefreshTTL)
	resets := adapter.NewPasswordResetRepository(db)
	login, err := usecase.NewLogin(users, hasher, tokens, sessions)
	if err != nil {
		return err
	}

	limiter := web.NewLimiter(web.RateLimitConfig{
		Requests: cfg.RateLimitRequests,
		Window:   cfg.RateLimitWindow,
	})

	handler := adapter.NewHandler(adapter.Dependencies{
		Register:  usecase.NewRegister(users, hasher),
		Login:     login,
		Refresh:   usecase.NewRefresh(sessions, tokens, users),
		GetUser:   usecase.NewGetUser(users),
		Logout:    usecase.NewLogout(revocations, sessions),
		Forgot:    usecase.NewRequestPasswordReset(users, resets, mailer, cfg.PasswordResetTTL),
		Reset:     usecase.NewResetPassword(users, resets, sessions, hasher),
		Change:    usecase.NewChangePassword(users, sessions, revocations, hasher),
		ListUsers: usecase.NewListUsers(users),
		Limiter:   limiter,
	})

	// Registration, login, refresh and password recovery share a per-address
	// budget; login and recovery also have their own per-email budgets inside
	// the handler.
	authLimit := web.RateLimit(limiter, web.ClientIPKey)
	r.POST("/api/auth/register", authLimit, handler.Register)
	r.POST("/api/auth/login", authLimit, handler.Login)
	r.POST("/api/auth/refresh", authLimit, handler.Refresh)
	r.POST("/api/auth/password/forgot", authLimit, handler.ForgotPassword)
	r.POST("/api/auth/password/reset", authLimit, handler.ResetPassword)

	protected := r.Group("/api/auth", web.RequireAuth(tokens), web.Authorize(roles, enforcer))
	protected.GET("/me", handler.Me)
	protected.POST("/logout", handler.Logout)
	protected.POST("/password/change", handler.ChangePassword)

	admin := r.Group("/api/admin", web.RequireAuth(tokens), web.Authorize(roles, enforcer))
	admin.GET("/users", handler.ListUsers)
	return nil
}
