package web

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// RoleResolver returns the current role of an account. Resolving on every
// request means a role change applies without a new login.
type RoleResolver interface {
	Role(ctx context.Context, userID string) (string, error)
}

// Authorizer decides whether a role may perform an action on an object.
type Authorizer interface {
	Authorize(role, object, action string) (bool, error)
}

// roleKey is the Gin context key holding the role resolved by Authorize.
const roleKey = "web.role"

// Authorize returns middleware that resolves the authenticated account's role
// and asks the authorizer whether the request path and HTTP method are allowed.
// It must run after RequireAuth.
//
// A denied request gets a 403 JSON:API error with code "forbidden". A token
// whose account no longer exists is a 401, while a role lookup or authorization
// failure is a 500, so an unavailable store never turns into a silent allow or
// deny.
func Authorize(roles RoleResolver, authorizer Authorizer) gin.HandlerFunc {
	return func(c *gin.Context) {
		subject, ok := SubjectFrom(c)
		if !ok {
			unauthorized(c, "unauthorized", "A Bearer access token is required.")
			return
		}

		role, err := roles.Role(c.Request.Context(), subject.ID)
		if errors.Is(err, apperr.ErrNotFound) {
			// The account behind the token no longer exists: the credential is
			// stale, not the server broken.
			unauthorized(c, "unauthorized", "The access token is invalid.")
			return
		}
		if err != nil {
			log.Printf("api: resolve role for %s: %v", subject.ID, err)
			Error(c, http.StatusInternalServerError, "Authorization is temporarily unavailable.", "internal_error")
			c.Abort()
			return
		}

		allowed, err := authorizer.Authorize(role, c.Request.URL.Path, c.Request.Method)
		if err != nil {
			log.Printf("api: authorize %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
			Error(c, http.StatusInternalServerError, "Authorization is temporarily unavailable.", "internal_error")
			c.Abort()
			return
		}
		if !allowed {
			Error(c, http.StatusForbidden, "You do not have permission to perform this action.", "forbidden")
			c.Abort()
			return
		}

		c.Set(roleKey, role)
		c.Next()
	}
}

// RoleFrom returns the role that Authorize resolved for the request.
func RoleFrom(c *gin.Context) (string, bool) {
	value, ok := c.Get(roleKey)
	if !ok {
		return "", false
	}
	role, ok := value.(string)
	return role, ok
}
