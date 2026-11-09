package web

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/platform/config"
)

// RequestIDHeader carries the correlation ID of a request in and out of the
// API. An upstream proxy may send it; the API reuses it or generates one.
const RequestIDHeader = "X-Request-ID"

// requestIDKey is the Gin context key holding the request ID.
const requestIDKey = "web.request_id"

// maxRequestIDLength bounds an inbound ID so a client cannot grow every log
// line or the response header without limit.
const maxRequestIDLength = 64

// NewLogger builds the process logger from the environment and installs it as
// the zerolog global, so every package logs to the same destination with the
// same level. LOG_FORMAT=json (the default) is meant for log aggregators such
// as Cloud Logging; console is the human-readable, colorized output described
// in zerolog's ConsoleWriter documentation.
func NewLogger(cfg config.Config) (zerolog.Logger, error) {
	logger, err := newLogger(cfg, os.Stdout)
	if err != nil {
		return zerolog.Logger{}, err
	}
	log.Logger = logger
	return logger, nil
}

// newLogger builds the logger writing to out. NewLogger passes stdout; tests
// capture a buffer instead.
func newLogger(cfg config.Config, out io.Writer) (zerolog.Logger, error) {
	level := cfg.LogLevel
	if level == "" {
		level = "info"
	}
	parsed, err := zerolog.ParseLevel(level)
	if err != nil {
		return zerolog.Logger{}, fmt.Errorf("LOG_LEVEL %q: %w", level, err)
	}

	format := cfg.LogFormat
	if format == "" {
		format = "json"
	}
	color := cfg.LogColor
	if color == "" {
		color = "auto"
	}
	switch color {
	case "auto", "always", "never":
	default:
		return zerolog.Logger{}, fmt.Errorf("LOG_COLOR %q must be auto, always or never", color)
	}

	var writer = out
	switch format {
	case "json":
	case "console":
		if color == "always" {
			// zerolog disables colors whenever NO_COLOR is set, before NoColor
			// is consulted; an explicit LOG_COLOR=always wins over it.
			_ = os.Unsetenv("NO_COLOR")
		}
		writer = zerolog.ConsoleWriter{
			Out:        out,
			TimeFormat: time.RFC3339,
			NoColor:    color == "never",
		}
	default:
		return zerolog.Logger{}, fmt.Errorf("LOG_FORMAT %q must be json or console", format)
	}

	return zerolog.New(writer).Level(parsed).With().Timestamp().Logger(), nil
}

// RequestID assigns each request a correlation ID: it reuses a well-formed
// inbound X-Request-ID or generates a random one, stores it in the Gin context
// and echoes it back. RequestLogger writes it on every line so a request can be
// traced across services.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := requestID(c.GetHeader(RequestIDHeader))
		c.Set(requestIDKey, id)
		c.Writer.Header().Set(RequestIDHeader, id)
		c.Next()
	}
}

// RequestIDFrom returns the correlation ID that RequestID assigned.
func RequestIDFrom(c *gin.Context) string {
	value, ok := c.Get(requestIDKey)
	if !ok {
		return ""
	}
	id, _ := value.(string)
	return id
}

// RequestLogger writes one structured line per request with the fields the Gin
// documentation recommends: method, path, status, latency, client IP and body
// size, plus the correlation ID. A 5xx logs at error, a 4xx at warn and the
// rest at info. Errors attached with c.Error are logged after the request line.
//
// The query string is deliberately not logged: reset and access tokens can
// travel in it.
func RequestLogger(logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		method := c.Request.Method
		path := c.Request.URL.Path

		c.Next()

		status := c.Writer.Status()
		event := logger.Info()
		switch {
		case status >= http.StatusInternalServerError:
			event = logger.Error()
		case status >= http.StatusBadRequest:
			event = logger.Warn()
		}
		event.
			Str("request_id", RequestIDFrom(c)).
			Str("method", method).
			Str("path", path).
			Str("route", c.FullPath()).
			Int("status", status).
			Dur("latency", time.Since(start)).
			Str("client_ip", c.ClientIP()).
			Int("body_size", c.Writer.Size()).
			Msg("request")

		for _, err := range c.Errors {
			logger.Error().
				Str("request_id", RequestIDFrom(c)).
				Err(err.Err).
				Msg("request error")
		}
	}
}

// Recovery answers 500 to a panicking handler and logs the panic, its stack and
// the request ID through the structured logger. It replaces gin.Recovery, which
// writes plain text. Request headers are not logged: they may carry tokens.
func Recovery(logger zerolog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		logger.Error().
			Str("request_id", RequestIDFrom(c)).
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Str("stack", string(debug.Stack())).
			Msgf("panic recovered: %v", recovered)
		Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
		c.Abort()
	})
}

// requestID keeps an inbound ID only when it is safe to echo in a header and a
// log line, and generates one otherwise.
func requestID(inbound string) string {
	inbound = strings.TrimSpace(inbound)
	if inbound != "" && len(inbound) <= maxRequestIDLength && safeRequestID(inbound) {
		return inbound
	}

	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// crypto/rand failing means the runtime is broken; a time-based id
		// would be predictable and clash, so serve without one instead.
		return ""
	}
	return hex.EncodeToString(buf[:])
}

// safeRequestID accepts only unreserved characters, so a caller cannot forge a
// header value or inject extra log fields.
func safeRequestID(id string) bool {
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '-', r == '_', r == '.', r == ':':
		default:
			return false
		}
	}
	return true
}
