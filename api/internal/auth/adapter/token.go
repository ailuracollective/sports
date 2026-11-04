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
	// Revocations checks whether a token was revoked. Nil disables the check;
	// production always wires it.
	Revocations RevocationChecker
}

// RevocationChecker reports whether an access token id has been revoked.
type RevocationChecker interface {
	IsRevoked(ctx context.Context, tokenID string) (bool, error)
}

// accessClaims adds the login session id to the registered JWT claims.
type accessClaims struct {
	SessionID string `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

// TokenService issues and verifies HS256 access tokens with golang-jwt/jwt v5.
// It implements both usecase.TokenIssuer and web.Authenticator.
type TokenService struct {
	secret      []byte
	issuer      string
	ttl         time.Duration
	leeway      time.Duration
	revocations RevocationChecker
	now         func() time.Time
}

// NewTokenService returns the access-token service.
func NewTokenService(cfg TokenConfig) *TokenService {
	return &TokenService{
		secret:      cfg.Secret,
		issuer:      cfg.Issuer,
		ttl:         cfg.TTL,
		leeway:      cfg.Leeway,
		revocations: cfg.Revocations,
		now:         time.Now,
	}
}

// Issue returns a signed access token for user and its login session. The
// subject is the account id, the session id is the sid claim and the JWT id is
// a fresh UUID.
func (s *TokenService) Issue(user domain.User, sessionID string) (usecase.Token, error) {
	now := s.now().UTC().Truncate(time.Second)
	expiresAt := now.Add(s.ttl)
	id := uuid.NewString()

	claims := accessClaims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   user.ID,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        id,
		},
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
// algorithm is pinned to HS256, exp is required, iss and iat are validated, and
// revoked token ids are rejected; this prevents algorithm-confusion,
// token-confusion and replay after logout.
func (s *TokenService) Authenticate(ctx context.Context, raw string) (web.Subject, error) {
	claims := &accessClaims{}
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
	if claims.ID == "" {
		return web.Subject{}, fmt.Errorf("%w: token has no id", web.ErrUnauthenticated)
	}

	if s.revocations != nil {
		revoked, err := s.revocations.IsRevoked(ctx, claims.ID)
		if err != nil {
			return web.Subject{}, fmt.Errorf("%w: %w", web.ErrAuthenticationUnavailable, err)
		}
		if revoked {
			return web.Subject{}, web.ErrTokenRevoked
		}
	}

	var expiresAt time.Time
	if claims.ExpiresAt != nil {
		expiresAt = claims.ExpiresAt.Time
	}
	return web.Subject{
		ID:        claims.Subject,
		TokenID:   claims.ID,
		SessionID: claims.SessionID,
		ExpiresAt: expiresAt,
	}, nil
}

// keyFunc returns the HMAC key after re-checking the algorithm, so a token can
// never make the parser use a different key type.
func (s *TokenService) keyFunc(token *jwt.Token) (any, error) {
	if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
		return nil, fmt.Errorf("unexpected signing method %q", token.Method.Alg())
	}
	return s.secret, nil
}
