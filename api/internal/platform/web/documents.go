package web

import (
	"encoding/json"
	"net/http"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"
)

// Identifier is a JSON:API resource identifier. The binding tags validate
// to-many relationship documents through Gin's JSON binder.
type Identifier struct {
	Type string `json:"type" binding:"required"`
	ID   string `json:"id" binding:"required"`
}

type relationshipDocument struct {
	Data  any               `json:"data"`
	Links *relationshipLink `json:"links,omitempty"`
}

type relationshipLink struct {
	Self    string `json:"self"`
	Related string `json:"related"`
}

type nullDocument struct {
	Data  any           `json:"data"`
	Links *resourceLink `json:"links,omitempty"`
}

type resourceLink struct {
	Self string `json:"self"`
}

// Document writes v as raw JSON with the JSON:API media type. Use it for
// documents the marshaler does not build (relationship endpoints, null data).
func Document(c *gin.Context, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
		return
	}
	c.Data(status, MediaType, body)
}

// Relationship writes a relationship document with its self and related links.
func Relationship(c *gin.Context, status int, data any, self, related string) {
	Document(c, status, relationshipDocument{
		Data:  data,
		Links: &relationshipLink{Self: self, Related: related},
	})
}

// NullDocument writes a document whose primary data is null.
func NullDocument(c *gin.Context, status int, self string) {
	Document(c, status, nullDocument{Data: nil, Links: &resourceLink{Self: self}})
}

// Error writes a single JSON:API error document.
func Error(c *gin.Context, status int, detail, code string) {
	JSONAPI(c, status, []jsonapi.Error{{
		Status: &status,
		Code:   code,
		Title:  http.StatusText(status),
		Detail: detail,
	}})
}

// ErrorWithPointer writes a JSON:API error with a source pointer.
func ErrorWithPointer(c *gin.Context, status int, pointer, detail, code string) {
	JSONAPI(c, status, []jsonapi.Error{{
		Status: &status,
		Code:   code,
		Title:  http.StatusText(status),
		Detail: detail,
		Source: &jsonapi.ErrorSource{Pointer: pointer},
	}})
}
