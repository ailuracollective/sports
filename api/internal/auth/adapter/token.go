package adapter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// TokenConfig configures the JWT access-token service.
type TokenConfig struct {
	// Secret signs and verifies HS256 tokens. It must be at least 32 bytes.
	Secret []byte
	// Issuer is written to and required from the iss claim.
	Issuer string
	// TTL is the lifetime of a new access token.
	TTL time.Duration
	// Leeway tolerates clock skew when validating exp, nbf and iat.
	Leeway time.Duration
}

// TokenService issues and verifies HS256 access tokens with golang-jwt/jwt v5.
// It implements both usecase.TokenIssuer and web.Authenticator.
type TokenService struct {
	secret []byte
	issuer string
	ttl    time.Duration
	leeway time.Duration
	now    func() time.Time
}

// NewTokenService returns the access-token service.
func NewTokenService(cfg TokenConfig) *TokenService {
	return &TokenService{
		secret: cfg.Secret,
		issuer: cfg.Issuer,
		ttl:    cfg.TTL,
		leeway: cfg.Leeway,
		now:    time.Now,
	}
}

// Issue returns a signed access token for user. The subject is the account id
// and the JWT id is a fresh UUID.
func (s *TokenService) Issue(user domain.User) (usecase.Token, error) {
	now := s.now().UTC().Truncate(time.Second)
	expiresAt := now.Add(s.ttl)
	id := uuid.NewString()

	claims := jwt.RegisteredClaims{
		Issuer:    s.issuer,
		Subject:   user.ID,
		ExpiresAt: jwt.NewNumericDate(expiresAt),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ID:        id,
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return usecase.Token{}, fmt.Errorf("sign access token: %w", err)
	}

	return usecase.Token{
		ID:        id,
		Value:     signed,
		ExpiresAt: expiresAt,
		ExpiresIn: s.ttl,
	}, nil
}

// Authenticate verifies an access token and returns its subject. The accepted
// algorithm is pinned to HS256, exp is required, and iss and iat are validated;
// this prevents algorithm-confusion and token-confusion attacks.
func (s *TokenService) Authenticate(_ context.Context, raw string) (web.Subject, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, s.keyFunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(s.leeway),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return web.Subject{}, fmt.Errorf("%w: %w", web.ErrTokenExpired, err)
		}
		return web.Subject{}, fmt.Errorf("%w: %w", web.ErrUnauthenticated, err)
	}
	if !token.Valid {
		return web.Subject{}, web.ErrUnauthenticated
	}
	if claims.Subject == "" {
		return web.Subject{}, fmt.Errorf("%w: token has no subject", web.ErrUnauthenticated)
	}

	return web.Subject{ID: claims.Subject}, nil
}

// keyFunc returns the HMAC key after re-checking the algorithm, so a token can
// never make the parser use a different key type.
func (s *TokenService) keyFunc(token *jwt.Token) (any, error) {
	if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
		return nil, fmt.Errorf("unexpected signing method %q", token.Method.Alg())
	}
	return s.secret, nil
}
