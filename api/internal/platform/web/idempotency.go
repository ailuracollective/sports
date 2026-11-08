package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
)

// IdempotencyKeyHeader carries the client key that identifies one logical
// request across retries and double submissions.
const IdempotencyKeyHeader = "Idempotency-Key"

var (
	errIdempotencyKeyMissing = errors.New("web: idempotency key is missing")
	errIdempotencyKeyInvalid = errors.New("web: idempotency key is invalid")
)

// IdempotencyConfig configures the middleware of one protected endpoint.
type IdempotencyConfig struct {
	// Scope names the protected endpoint, for example "teams.create". It must
	// be a valid cache namespace and is validated once, when the middleware is
	// built, so a composition error fails at startup instead of on every
	// request.
	Scope string
	// Actor returns the authenticated principal that owns the key. A nil Actor
	// reads the subject RequireAuth stored, which is the expected wiring.
	Actor func(*gin.Context) (string, bool)
}

// Idempotent returns middleware that runs the rest of the chain at most once per
// client idempotency key and replays the stored response of a completed
// equivalent request. Mount it on a protected route, after RequireAuth:
//
//	protected.POST("/logout", web.Idempotent(service, web.IdempotencyConfig{Scope: "auth.logout"}))
//
// The middleware fails closed. A missing key answers 400, an equivalent request
// still in progress 409, a key reused for different content 422 and an
// unavailable reservation store 503; none of those answers reaches the
// handler. A route that does not mount the middleware keeps its previous
// behavior and needs no key.
func Idempotent(service *idempotency.Service, cfg IdempotencyConfig) (gin.HandlerFunc, error) {
	if service == nil {
		return nil, errors.New("web: idempotency service is required")
	}
	if err := cache.ValidateNamespace(cfg.Scope); err != nil {
		return nil, fmt.Errorf("web: idempotency scope: %w", err)
	}
	actor := cfg.Actor
	if actor == nil {
		actor = subjectActor
	}

	return func(c *gin.Context) {
		key, err := idempotencyKey(c)
		switch {
		case errors.Is(err, errIdempotencyKeyMissing):
			Error(c, http.StatusBadRequest, "The Idempotency-Key header is required.", "idempotency_key_required")
			c.Abort()
			return
		case err != nil:
			Error(c, http.StatusBadRequest, "The Idempotency-Key header is invalid.", "invalid_idempotency_key")
			c.Abort()
			return
		}

		principal, ok := actor(c)
		if !ok {
			log.Error().Str("scope", cfg.Scope).Msg("api: idempotent route without an authenticated actor")
			Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
			c.Abort()
			return
		}

		body, err := idempotentBody(c, service.MaxRequestBodyBytes())
		if err != nil {
			// Keep the shared decoder's response for an unreadable or oversized
			// document: 400 invalid_document.
			DecodeError(c, err)
			c.Abort()
			return
		}

		// The client hanging up cancels the request context. The reservation
		// must outlive it: Complete and Release run afterwards, so a retry
		// replays the stored response instead of executing the mutation again.
		result, err := service.Execute(context.WithoutCancel(c.Request.Context()), idempotency.Request{
			Scope:  cfg.Scope,
			Actor:  principal,
			Key:    key,
			Method: c.Request.Method,
			Route:  c.FullPath(),
			Body:   body,
		}, func(context.Context) (idempotency.Response, error) {
			return captureResponse(c, service.MaxResponseBodyBytes()), nil
		})
		if err != nil {
			idempotencyFailure(c, err)
			return
		}

		switch result.Decision {
		case idempotency.DecisionExecuted:
			// The handler already wrote its response through the writer.
		case idempotency.DecisionReplayed:
			replay(c, result.Response)
		case idempotency.DecisionConflict:
			Error(c, http.StatusConflict, "A request with this idempotency key is still in progress.", "idempotency_in_progress")
			c.Abort()
		case idempotency.DecisionMismatch:
			Error(c, http.StatusUnprocessableEntity, "This idempotency key was already used for a different request.", "idempotency_key_reused")
			c.Abort()
		default:
			log.Error().Str("decision", result.Decision.String()).Msg("api: unknown idempotency decision")
			Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
			c.Abort()
		}
	}, nil
}

// subjectActor reads the subject RequireAuth stored for the request.
func subjectActor(c *gin.Context) (string, bool) {
	subject, ok := SubjectFrom(c)
	if !ok || subject.ID == "" {
		return "", false
	}
	return subject.ID, true
}

// idempotencyKey parses the header. An absent or empty value is missing; a
// repeated header or a value the service cannot scope is invalid.
func idempotencyKey(c *gin.Context) (string, error) {
	values := c.Request.Header.Values(IdempotencyKeyHeader)
	switch {
	case len(values) == 0, len(values) == 1 && values[0] == "":
		return "", errIdempotencyKeyMissing
	case len(values) > 1:
		return "", errIdempotencyKeyInvalid
	}
	if err := idempotency.ValidateKey(values[0]); err != nil {
		return "", errIdempotencyKeyInvalid
	}
	return values[0], nil
}

// idempotentBody reads the body within the service's fingerprint limit and
// leaves a fresh reader for the handler, which decodes it as usual. A body
// above the limit is refused like the shared decoders refuse it.
func idempotentBody(c *gin.Context, limit int) ([]byte, error) {
	if c.Request.Body == nil {
		return nil, nil
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, int64(limit)))
	if err != nil {
		return nil, err
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}

// captureResponse runs the rest of the chain and returns the response it wrote.
// The client receives the handler's bytes unchanged: the capture writer tees
// them while keeping a bounded copy for the service. The original writer is
// restored before returning, including when the handler panics.
func captureResponse(c *gin.Context, limit int) idempotency.Response {
	original := c.Writer
	recorder := &idempotencyWriter{ResponseWriter: original, limit: limit}
	c.Writer = recorder
	defer func() { c.Writer = original }()

	c.Next()

	return idempotency.Response{
		Status:  recorder.Status(),
		Headers: responseHeaders(original.Header()),
		Body:    recorder.body.Bytes(),
	}
}

// responseHeaders copies the response headers as single values. The service
// applies its own replay allowlist, so the copy only has to be faithful.
func responseHeaders(header http.Header) map[string]string {
	if len(header) == 0 {
		return nil
	}
	headers := make(map[string]string, len(header))
	for name, values := range header {
		if len(values) == 0 {
			continue
		}
		headers[name] = strings.Join(values, ", ")
	}
	return headers
}

// idempotencyWriter captures a bounded copy of the response body while writing
// it through to the real writer.
type idempotencyWriter struct {
	gin.ResponseWriter
	body   bytes.Buffer
	limit  int
	capped bool
}

// Write captures and forwards one chunk.
func (w *idempotencyWriter) Write(p []byte) (int, error) {
	w.capture(p)
	return w.ResponseWriter.Write(p)
}

// WriteString captures and forwards one string chunk.
func (w *idempotencyWriter) WriteString(s string) (int, error) {
	w.capture([]byte(s))
	return w.ResponseWriter.WriteString(s)
}

// capture keeps up to limit bytes and one extra byte as the overflow marker.
// The marker makes the captured body larger than the retention limit, so the
// service releases it instead of storing a truncated response.
func (w *idempotencyWriter) capture(p []byte) {
	if w.capped {
		return
	}
	remaining := w.limit - w.body.Len()
	if len(p) <= remaining {
		w.body.Write(p)
		return
	}
	if remaining > 0 {
		w.body.Write(p[:remaining])
	}
	w.body.WriteByte(0)
	w.capped = true
}

// replay writes the stored response without running the handler.
func replay(c *gin.Context, response idempotency.Response) {
	for name, value := range response.Headers {
		c.Writer.Header().Set(name, value)
	}
	c.Writer.WriteHeader(response.Status)
	if len(response.Body) > 0 {
		if _, err := c.Writer.Write(response.Body); err != nil {
			log.Error().Err(err).Msg("api: idempotency replay write")
		}
	}
	c.Abort()
}

// idempotencyFailure answers a service error. Only an unavailable store is an
// outage the client may retry; everything else is a logged server failure.
func idempotencyFailure(c *gin.Context, err error) {
	if errors.Is(err, cache.ErrUnavailable) {
		log.Error().Err(err).Msg("api: idempotency store unavailable")
		Error(c, http.StatusServiceUnavailable, "Idempotency is temporarily unavailable.", "idempotency_unavailable")
		c.Abort()
		return
	}
	log.Error().Err(err).Msg("api: idempotency failure")
	Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
	c.Abort()
}
