package web

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

var (
	// ErrUnauthenticated reports a missing, malformed or invalid access token.
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrTokenExpired reports an access token that was valid but has expired.
	ErrTokenExpired = errors.New("token expired")
	// ErrTokenRevoked reports an access token that was revoked by logout.
	ErrTokenRevoked = errors.New("token revoked")
	// ErrAuthenticationUnavailable reports that the credential check could not
	// be completed, for example because the revocation store is down.
	ErrAuthenticationUnavailable = errors.New("authentication unavailable")
)

// Subject is the authenticated principal of a request.
type Subject struct {
	ID        string
	TokenID   string
	SessionID string
	ExpiresAt time.Time
}

// Authenticator verifies a bearer access token and returns its subject.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (Subject, error)
}

// subjectKey is the Gin context key holding the authenticated Subject.
const subjectKey = "web.subject"

// RequireAuth returns middleware that rejects requests without a valid Bearer
// token and stores the authenticated subject in the request context. The
// authenticator decides what a valid token is; this middleware only handles the
// Authorization header and the 401 response.
func RequireAuth(authenticator Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			unauthorized(c, "unauthorized", "A Bearer access token is required.")
			return
		}

		subject, err := authenticator.Authenticate(c.Request.Context(), raw)
		if err != nil {
			switch {
			case errors.Is(err, ErrTokenExpired):
				unauthorized(c, "token_expired", "The access token has expired.")
			case errors.Is(err, ErrTokenRevoked):
				unauthorized(c, "token_revoked", "The access token has been revoked.")
			case errors.Is(err, ErrAuthenticationUnavailable):
				log.Error().Err(err).Msg("api: authentication unavailable")
				Error(c, http.StatusInternalServerError, "Authentication is temporarily unavailable.", "internal_error")
				c.Abort()
			default:
				unauthorized(c, "unauthorized", "The access token is invalid.")
			}
			return
		}

		c.Set(subjectKey, subject)
		c.Next()
	}
}

// SubjectFrom returns the subject that RequireAuth stored for the request.
func SubjectFrom(c *gin.Context) (Subject, bool) {
	value, ok := c.Get(subjectKey)
	if !ok {
		return Subject{}, false
	}
	subject, ok := value.(Subject)
	return subject, ok
}

// bearerToken extracts the credentials of a "Bearer <token>" header. The scheme
// is case-insensitive, as RFC 7235 defines.
func bearerToken(header string) (string, bool) {
	scheme, credentials, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	credentials = strings.TrimSpace(credentials)
	if credentials == "" {
		return "", false
	}
	return credentials, true
}

// unauthorized writes a 401 JSON:API document with the challenge a client needs
// to send credentials again.
func unauthorized(c *gin.Context, code, detail string) {
	c.Header("WWW-Authenticate", `Bearer realm="sports"`)
	Error(c, http.StatusUnauthorized, detail, code)
	c.Abort()
}
