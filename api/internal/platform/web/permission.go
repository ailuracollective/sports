package web

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// PermissionChecker reports whether an account holds a named permission,
// either directly or through one of its roles.
type PermissionChecker interface {
	HasPermission(ctx context.Context, userID, permission string) (bool, error)
}

// RequirePermission returns middleware that rejects the request unless the
// authenticated account holds permission. It must run after RequireAuth.
//
// A missing permission gets a 403 JSON:API error with code "forbidden", a
// failed check is a 500 and a token whose account no longer exists is a 401.
func RequirePermission(checker PermissionChecker, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		subject, ok := SubjectFrom(c)
		if !ok {
			unauthorized(c, "unauthorized", "A Bearer access token is required.")
			return
		}

		allowed, err := checker.HasPermission(c.Request.Context(), subject.ID, permission)
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			unauthorized(c, "unauthorized", "The access token is invalid.")
			return
		case err != nil:
			log.Error().
				Err(err).
				Str("permission", permission).
				Str("user_id", subject.ID).
				Msg("api: permission check failed")
			Error(c, http.StatusInternalServerError, "Authorization is temporarily unavailable.", "internal_error")
			c.Abort()
			return
		case !allowed:
			Error(c, http.StatusForbidden, "You do not have permission to perform this action.", "forbidden")
			c.Abort()
			return
		}

		c.Next()
	}
}
