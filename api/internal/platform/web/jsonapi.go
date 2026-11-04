package web

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"
)

// MediaType is the JSON:API media type used by every document response.
const MediaType = "application/vnd.api+json"

// internalError is a pre-encoded JSON:API error document, written when a
// resource cannot be serialized. It never embeds the marshal error so no
// internal detail leaks to the client.
var internalError = []byte(`{"errors":[{"status":"500","title":"Internal Server Error"}]}`)

// JSONAPI writes v as a JSON:API document with the given status code.
//
// v is a resource, a slice of resources, or a jsonapi.Error / []jsonapi.Error.
// Resources are tagged structs: `jsonapi:"primary,<type>"` on the identifier,
// `jsonapi:"attribute"` on each attribute, and `jsonapi:"relationship"` or
// `jsonapi:"meta"` when the document needs them. Options tune the document
// (jsonapi.MarshalLinks, MarshalMeta, MarshalInclude, MarshalFields).
func JSONAPI(c *gin.Context, status int, v any, opts ...jsonapi.MarshalOption) {
	body, err := jsonapi.Marshal(v, opts...)
	if err != nil {
		c.Data(http.StatusInternalServerError, MediaType, internalError)
		return
	}

	c.Data(status, MediaType, body)
}

// JSONAPIWithIncluded writes v with the given included resources. When include
// is true the document always has an "included" member, even when it is empty,
// as the JSON:API specification requires for the include parameter.
func JSONAPIWithIncluded(c *gin.Context, status int, v any, include bool, included []any, opts ...jsonapi.MarshalOption) {
	if len(included) > 0 {
		opts = append(opts, jsonapi.MarshalInclude(included...))
	}

	body, err := jsonapi.Marshal(v, opts...)
	if err != nil {
		c.Data(http.StatusInternalServerError, MediaType, internalError)
		return
	}

	if include && len(included) == 0 {
		body = withEmptyIncluded(body)
	}
	c.Data(status, MediaType, body)
}

// withEmptyIncluded adds an empty included member to a compound document whose
// only top-level members are the ones the marshaler wrote.
func withEmptyIncluded(body []byte) []byte {
	body = bytes.TrimSpace(body)
	if len(body) == 0 || body[len(body)-1] != '}' {
		return body
	}

	var probe struct {
		Included json.RawMessage `json:"included"`
	}
	if err := json.Unmarshal(body, &probe); err != nil || probe.Included != nil {
		return body
	}

	out := make([]byte, 0, len(body)+13)
	out = append(out, body[:len(body)-1]...)
	out = append(out, `,"included":[]}`...)
	return out
}
