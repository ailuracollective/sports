package processor

import (
	"crypto/subtle"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// reportResource is the JSON:API view of one worker invocation: a singleton
// resource identified as "last-run", the same way the health resource is
// identified as "status".
type reportResource struct {
	ID        string `jsonapi:"primary,mail-worker-report"`
	Reclaimed int    `jsonapi:"attribute" json:"reclaimed"`
	Claimed   int    `jsonapi:"attribute" json:"claimed"`
	Sent      int    `jsonapi:"attribute" json:"sent"`
	Retried   int    `jsonapi:"attribute" json:"retried"`
	Failed    int    `jsonapi:"attribute" json:"failed"`
	Errored   int    `jsonapi:"attribute" json:"errored"`
}

// Handler returns the protected HTTP entry point of the worker. Cloud
// Scheduler or Cloud Tasks invokes it with a POST and an
// "Authorization: Bearer <token>" header; the token is compared in constant
// time. The composition root mounts the endpoint only when the token is
// configured, so an unset secret exposes no worker at all. It answers the
// same JSON:API documents as the public API, even though the route stays
// outside /api/ and out of the public OpenAPI contract.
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
			web.Error(c, http.StatusUnauthorized, "A valid worker token is required.", "unauthorized")
			c.Abort()
			return
		}

		report, err := p.Run(c.Request.Context())
		if err != nil {
			p.logger.Error().Err(err).Msg("mail worker: run failed")
			web.Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
			c.Abort()
			return
		}
		web.JSONAPI(c, http.StatusOK, toReportResource(report))
	}, nil
}

// toReportResource maps a run report onto its JSON:API resource.
func toReportResource(report Report) reportResource {
	return reportResource{
		ID:        "last-run",
		Reclaimed: report.Reclaimed,
		Claimed:   report.Claimed,
		Sent:      report.Sent,
		Retried:   report.Retried,
		Failed:    report.Failed,
		Errored:   report.Errored,
	}
}
