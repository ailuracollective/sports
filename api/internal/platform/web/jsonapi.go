package web

import (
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
