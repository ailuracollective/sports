package processor

import (
	"crypto/subtle"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Handler returns the protected HTTP entry point of the worker. Cloud
// Scheduler or Cloud Tasks invokes it with a POST and an
// "Authorization: Bearer <token>" header; the token is compared in constant
// time. The composition root mounts the endpoint only when the token is
// configured, so an unset secret exposes no worker at all.
func Handler(p *Processor, token string) (gin.HandlerFunc, error) {
	if p == nil {
		return nil, fmt.Errorf("mail worker: processor is required")
	}
	if len(token) < MinTokenLength {
		return nil, fmt.Errorf("mail worker: token must be at least %d bytes", MinTokenLength)
	}
	secret := []byte(token)

	return func(c *gin.Context) {
		provided, ok := web.BearerToken(c.GetHeader("Authorization"))
		if !ok || subtle.ConstantTimeCompare([]byte(provided), secret) != 1 {
			c.Header("WWW-Authenticate", `Bearer realm="sports"`)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		report, err := p.Run(c.Request.Context())
		if err != nil {
			p.logger.Error().Err(err).Msg("mail worker: run failed")
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
			return
		}
		c.JSON(http.StatusOK, report)
	}, nil
}
