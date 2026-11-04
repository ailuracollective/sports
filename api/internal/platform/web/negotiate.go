package web

import (
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Negotiate returns the middleware that rejects bodies which are not JSON:API
// documents and clients that cannot accept the JSON:API media type. The media
// type may only carry the profile parameter (which this server ignores);
// extensions are unsupported.
func Negotiate() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Add("Vary", "Accept")

		if hasBody(c.Request) && !isJSONContentType(c.GetHeader("Content-Type")) {
			Error(c, http.StatusUnsupportedMediaType, "Content-Type must be "+MediaType+".", "unsupported_media_type")
			c.Abort()
			return
		}
		if accept := c.GetHeader("Accept"); accept != "" && !acceptsJSONAPI(accept) {
			Error(c, http.StatusNotAcceptable, "Accept must allow "+MediaType+".", "not_acceptable")
			c.Abort()
			return
		}
		c.Next()
	}
}

func hasBody(r *http.Request) bool {
	switch r.Method {
	case http.MethodPost, http.MethodPatch, http.MethodPut:
		return true
	}
	return r.ContentLength != 0
}

// isJSONContentType reports whether value is the JSON:API media type without
// parameters, or with only the profile parameter (ignored). Any other
// parameter, extensions included, is a 415 per the specification.
func isJSONContentType(value string) bool {
	mediaType, params, err := mime.ParseMediaType(value)
	if err != nil || mediaType != MediaType {
		return false
	}
	for name := range params {
		if name != "profile" {
			return false
		}
	}
	return true
}

// acceptsJSONAPI reports whether the Accept header allows the JSON:API media
// type. Instances with unsupported media type parameters are ignored, as the
// specification requires; profile is ignored and extensions are unsupported.
func acceptsJSONAPI(header string) bool {
	for _, part := range strings.Split(header, ",") {
		mediaType, params, err := mime.ParseMediaType(part)
		if err != nil {
			continue
		}
		switch mediaType {
		case MediaType:
			if !acceptableAcceptParams(params) {
				continue
			}
			if q, ok := params["q"]; ok {
				weight, err := strconv.ParseFloat(q, 64)
				if err != nil || weight <= 0 {
					continue
				}
			}
			return true
		case "application/*", "*/*":
			return true
		}
	}
	return false
}

func acceptableAcceptParams(params map[string]string) bool {
	if _, ok := params["ext"]; ok {
		return false
	}
	for name := range params {
		if name != "q" && name != "profile" {
			return false
		}
	}
	return true
}
