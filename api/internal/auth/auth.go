// Package auth is the authentication feature slice: accounts, credential
// checks and JWT access tokens.
package auth

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/auth/adapter"
	"github.com/ailuracollective/sports/api/internal/auth/migrations"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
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
func Register(r *gin.Engine, cfg config.Config, db *bun.DB) {
	users := adapter.NewUserRepository(db)
	hasher := adapter.NewBcryptHasher(adapter.DefaultBcryptCost)
	tokens := adapter.NewTokenService(adapter.TokenConfig{
		Secret: []byte(cfg.JWTSecret),
		Issuer: cfg.JWTIssuer,
		TTL:    cfg.JWTTTL,
		Leeway: tokenLeeway,
	})

	handler := adapter.NewHandler(
		usecase.NewRegister(users, hasher),
		usecase.NewLogin(users, hasher, tokens),
		usecase.NewGetUser(users),
	)

	r.POST("/api/auth/register", handler.Register)
	r.POST("/api/auth/login", handler.Login)

	protected := r.Group("/api/auth", web.RequireAuth(tokens))
	protected.GET("/me", handler.Me)
}
