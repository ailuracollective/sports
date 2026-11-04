package adapter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

var (
	testSecret = []byte("0123456789abcdef0123456789abcdef")
	testIssuer = "sports-test"
)

type fakeRevocationChecker struct {
	revoked map[string]bool
	err     error
	checked []string
}

func (f *fakeRevocationChecker) IsRevoked(_ context.Context, tokenID string) (bool, error) {
	f.checked = append(f.checked, tokenID)
	if f.err != nil {
		return false, f.err
	}
	return f.revoked[tokenID], nil
}

func newTestTokenService(now time.Time) *TokenService {
	service := NewTokenService(TokenConfig{
		Secret: testSecret,
		Issuer: testIssuer,
		TTL:    time.Hour,
		Leeway: 30 * time.Second,
	})
	service.now = func() time.Time { return now }
	return service
}

func TestIssueAndAuthenticate(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	service := newTestTokenService(now)

	token, err := service.Issue(domain.User{ID: "user-1"}, "session-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if token.Value == "" {
		t.Fatal("Issue() returned an empty token")
	}
	if got, want := token.ExpiresIn, time.Hour; got != want {
		t.Errorf("ExpiresIn = %s, want %s", got, want)
	}
	if !token.ExpiresAt.Equal(now.Add(time.Hour)) {
		t.Errorf("ExpiresAt = %v, want %v", token.ExpiresAt, now.Add(time.Hour))
	}

	parsed, _, err := jwt.NewParser().ParseUnverified(token.Value, &accessClaims{})
	if err != nil {
		t.Fatalf("ParseUnverified() error = %v", err)
	}
	claims, ok := parsed.Claims.(*accessClaims)
	if !ok {
		t.Fatalf("claims = %T, want *accessClaims", parsed.Claims)
	}
	if claims.SessionID != "session-1" {
		t.Errorf("sid = %q, want session-1", claims.SessionID)
	}
	if claims.Issuer != testIssuer {
		t.Errorf("iss = %q, want %q", claims.Issuer, testIssuer)
	}
	if claims.Subject != "user-1" {
		t.Errorf("sub = %q, want user-1", claims.Subject)
	}
	if claims.ID != token.ID || claims.ID == "" {
		t.Errorf("jti = %q, want the token id %q", claims.ID, token.ID)
	}
	if claims.ExpiresAt == nil || !claims.ExpiresAt.Time.Equal(now.Add(time.Hour)) {
		t.Errorf("exp = %v, want %v", claims.ExpiresAt, now.Add(time.Hour))
	}
	if claims.IssuedAt == nil || !claims.IssuedAt.Time.Equal(now) {
		t.Errorf("iat = %v, want %v", claims.IssuedAt, now)
	}

	subject, err := service.Authenticate(context.Background(), token.Value)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if subject.ID != "user-1" {
		t.Errorf("subject = %+v, want user-1", subject)
	}
	if subject.TokenID != token.ID {
		t.Errorf("subject.TokenID = %q, want %q", subject.TokenID, token.ID)
	}
	if subject.SessionID != "session-1" {
		t.Errorf("subject.SessionID = %q, want session-1", subject.SessionID)
	}
	if !subject.ExpiresAt.Equal(now.Add(time.Hour)) {
		t.Errorf("subject.ExpiresAt = %v, want %v", subject.ExpiresAt, now.Add(time.Hour))
	}
}

func TestAuthenticateExpiredToken(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	service := newTestTokenService(now)
	token, err := service.Issue(domain.User{ID: "user-1"}, "session-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	// Inside the 30s leeway the token is still accepted.
	service.now = func() time.Time { return now.Add(time.Hour + 10*time.Second) }
	if _, err := service.Authenticate(context.Background(), token.Value); err != nil {
		t.Fatalf("Authenticate() inside leeway error = %v, want nil", err)
	}

	service.now = func() time.Time { return now.Add(time.Hour + time.Minute) }
	if _, err := service.Authenticate(context.Background(), token.Value); !errors.Is(err, web.ErrTokenExpired) {
		t.Fatalf("Authenticate() error = %v, want web.ErrTokenExpired", err)
	}
}

func TestAuthenticateRejectsForeignSignatureOrIssuer(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	service := newTestTokenService(now)

	tests := []struct {
		name   string
		config TokenConfig
	}{
		{
			name: "other secret",
			config: TokenConfig{
				Secret: []byte("another-secret-another-secret-32b"),
				Issuer: testIssuer,
				TTL:    time.Hour,
				Leeway: 30 * time.Second,
			},
		},
		{
			name: "other issuer",
			config: TokenConfig{
				Secret: testSecret,
				Issuer: "another-service",
				TTL:    time.Hour,
				Leeway: 30 * time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			foreign := NewTokenService(tt.config)
			foreign.now = service.now
			token, err := foreign.Issue(domain.User{ID: "user-1"}, "session-1")
			if err != nil {
				t.Fatalf("Issue() error = %v", err)
			}
			if _, err := service.Authenticate(context.Background(), token.Value); !errors.Is(err, web.ErrUnauthenticated) {
				t.Fatalf("Authenticate() error = %v, want web.ErrUnauthenticated", err)
			}
		})
	}
}

func TestAuthenticateRejectsOtherAlgorithms(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	service := newTestTokenService(now)
	claims := jwt.RegisteredClaims{
		Issuer:    testIssuer,
		Subject:   "user-1",
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		IssuedAt:  jwt.NewNumericDate(now),
	}

	hs384, err := jwt.NewWithClaims(jwt.SigningMethodHS384, claims).SignedString(testSecret)
	if err != nil {
		t.Fatalf("signing HS384 token: %v", err)
	}

	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("signing none token: %v", err)
	}

	for name, raw := range map[string]string{"HS384": hs384, "none": unsigned} {
		t.Run(name, func(t *testing.T) {
			if _, err := service.Authenticate(context.Background(), raw); !errors.Is(err, web.ErrUnauthenticated) {
				t.Fatalf("Authenticate() error = %v, want web.ErrUnauthenticated", err)
			}
		})
	}
}

func TestAuthenticateRequiresExpirationAndSubject(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	service := newTestTokenService(now)

	tests := []struct {
		name   string
		claims jwt.RegisteredClaims
	}{
		{
			name: "missing exp",
			claims: jwt.RegisteredClaims{
				Issuer:   testIssuer,
				Subject:  "user-1",
				IssuedAt: jwt.NewNumericDate(now),
			},
		},
		{
			name: "missing subject",
			claims: jwt.RegisteredClaims{
				Issuer:    testIssuer,
				ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(now),
			},
		},
		{
			name: "issued in the future",
			claims: jwt.RegisteredClaims{
				Issuer:    testIssuer,
				Subject:   "user-1",
				ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(now.Add(10 * time.Minute)),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, tt.claims).SignedString(testSecret)
			if err != nil {
				t.Fatalf("signing token: %v", err)
			}
			if _, err := service.Authenticate(context.Background(), raw); !errors.Is(err, web.ErrUnauthenticated) {
				t.Fatalf("Authenticate() error = %v, want web.ErrUnauthenticated", err)
			}
		})
	}
}

func TestAuthenticateRejectsTamperedToken(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	service := newTestTokenService(now)
	token, err := service.Issue(domain.User{ID: "user-1"}, "session-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	// Changing a base64url character in the middle of the signature changes
	// decoded bytes; the final character may only carry padding bits.
	position := len(token.Value) - 10
	replacement := byte('A')
	if token.Value[position] == 'A' {
		replacement = 'B'
	}
	tampered := token.Value[:position] + string(replacement) + token.Value[position+1:]

	if _, err := service.Authenticate(context.Background(), tampered); !errors.Is(err, web.ErrUnauthenticated) {
		t.Fatalf("Authenticate() error = %v, want web.ErrUnauthenticated", err)
	}
}

func TestAuthenticateRejectsRevokedToken(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	checker := &fakeRevocationChecker{revoked: map[string]bool{}}
	service := NewTokenService(TokenConfig{
		Secret:      testSecret,
		Issuer:      testIssuer,
		TTL:         time.Hour,
		Leeway:      30 * time.Second,
		Revocations: checker,
	})
	service.now = func() time.Time { return now }

	token, err := service.Issue(domain.User{ID: "user-1"}, "session-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	checker.revoked[token.ID] = true

	if _, err := service.Authenticate(context.Background(), token.Value); !errors.Is(err, web.ErrTokenRevoked) {
		t.Fatalf("Authenticate() error = %v, want web.ErrTokenRevoked", err)
	}
	if len(checker.checked) != 1 || checker.checked[0] != token.ID {
		t.Errorf("checked = %v, want [%s]", checker.checked, token.ID)
	}
}

func TestAuthenticateReportsRevocationStoreFailure(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	checker := &fakeRevocationChecker{err: errors.New("database down")}
	service := NewTokenService(TokenConfig{
		Secret:      testSecret,
		Issuer:      testIssuer,
		TTL:         time.Hour,
		Leeway:      30 * time.Second,
		Revocations: checker,
	})
	service.now = func() time.Time { return now }

	token, err := service.Issue(domain.User{ID: "user-1"}, "session-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := service.Authenticate(context.Background(), token.Value); !errors.Is(err, web.ErrAuthenticationUnavailable) {
		t.Fatalf("Authenticate() error = %v, want web.ErrAuthenticationUnavailable", err)
	}
}

func TestAuthenticateRequiresTokenID(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	service := newTestTokenService(now)

	claims := jwt.RegisteredClaims{
		Issuer:    testIssuer,
		Subject:   "user-1",
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(testSecret)
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}

	if _, err := service.Authenticate(context.Background(), raw); !errors.Is(err, web.ErrUnauthenticated) {
		t.Fatalf("Authenticate() error = %v, want web.ErrUnauthenticated", err)
	}
}

type fakeTokenVersionChecker struct {
	version int
	err     error
	checked []string
}

func (f *fakeTokenVersionChecker) TokenVersion(_ context.Context, userID string) (int, error) {
	f.checked = append(f.checked, userID)
	return f.version, f.err
}

func TestAuthenticateRejectsTokenWithAStaleVersion(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	checker := &fakeTokenVersionChecker{version: 1}
	service := NewTokenService(TokenConfig{
		Secret:        testSecret,
		Issuer:        testIssuer,
		TTL:           time.Hour,
		Leeway:        30 * time.Second,
		TokenVersions: checker,
	})
	service.now = func() time.Time { return now }

	token, err := service.Issue(domain.User{ID: "user-1", TokenVersion: 0}, "session-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := service.Authenticate(context.Background(), token.Value); !errors.Is(err, web.ErrTokenRevoked) {
		t.Fatalf("Authenticate() error = %v, want web.ErrTokenRevoked", err)
	}
	if len(checker.checked) != 1 || checker.checked[0] != "user-1" {
		t.Errorf("checked = %v, want [user-1]", checker.checked)
	}
}

func TestAuthenticateAcceptsTheCurrentVersion(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	checker := &fakeTokenVersionChecker{version: 2}
	service := NewTokenService(TokenConfig{
		Secret:        testSecret,
		Issuer:        testIssuer,
		TTL:           time.Hour,
		Leeway:        30 * time.Second,
		TokenVersions: checker,
	})
	service.now = func() time.Time { return now }

	token, err := service.Issue(domain.User{ID: "user-1", TokenVersion: 2}, "session-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if _, err := service.Authenticate(context.Background(), token.Value); err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
}

func TestAuthenticateReportsTokenVersionStoreFailure(t *testing.T) {
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	checker := &fakeTokenVersionChecker{err: errors.New("database down")}
	service := NewTokenService(TokenConfig{
		Secret:        testSecret,
		Issuer:        testIssuer,
		TTL:           time.Hour,
		Leeway:        30 * time.Second,
		TokenVersions: checker,
	})
	service.now = func() time.Time { return now }

	token, err := service.Issue(domain.User{ID: "user-1"}, "session-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := service.Authenticate(context.Background(), token.Value); !errors.Is(err, web.ErrAuthenticationUnavailable) {
		t.Fatalf("Authenticate() error = %v, want web.ErrAuthenticationUnavailable", err)
	}
}
