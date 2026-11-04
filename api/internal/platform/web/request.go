package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	// MaxBodyBytes bounds a request document.
	MaxBodyBytes = 1 << 20
	// MaxRelationshipIDs bounds a to-many relationship document.
	MaxRelationshipIDs = 100
)

var (
	// errTypeMismatch reports a resource type that does not match the endpoint.
	errTypeMismatch = errors.New("resource type does not match the endpoint")
	// errEmptyID reports a resource identifier without an id.
	errEmptyID = errors.New("resource identifier needs an id")
)

// Decode unmarshals the request body as a JSON:API document into v.
func Decode(c *gin.Context, v any) error {
	body, err := ReadBody(c)
	if err != nil {
		return err
	}
	return jsonapi.Unmarshal(body, v)
}

// ReadBody reads the request body up to MaxBodyBytes.
func ReadBody(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, errors.New("request body is empty")
	}
	return body, nil
}

// RelationshipMember reports whether data.relationships[name] is present and,
// when it is, whether its data member is null. JSON:API requires the data
// member on relationships included in a request document.
func RelationshipMember(body []byte, name string) (present, isNull, hasData bool) {
	var doc struct {
		Data struct {
			Relationships map[string]json.RawMessage `json:"relationships"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return false, false, false
	}

	raw, ok := doc.Data.Relationships[name]
	if !ok {
		return false, false, false
	}
	var relationship struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &relationship); err != nil {
		return true, false, false
	}
	if relationship.Data == nil {
		return true, false, false
	}
	return true, string(relationship.Data) == "null", true
}

// DecodeToMany reads a to-many relationship document and returns its ids.
func DecodeToMany(c *gin.Context, wantType string) ([]string, error) {
	body, err := ReadBody(c)
	if err != nil {
		return nil, err
	}

	var doc struct {
		Data []Identifier `json:"data"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, err
	}
	if doc.Data == nil {
		return nil, errors.New(`the document needs a "data" array`)
	}
	if len(doc.Data) > MaxRelationshipIDs {
		return nil, fmt.Errorf("at most %d resource identifiers are allowed", MaxRelationshipIDs)
	}

	ids := make([]string, 0, len(doc.Data))
	for _, item := range doc.Data {
		if item.Type != wantType {
			return nil, errTypeMismatch
		}
		if item.ID == "" {
			return nil, errEmptyID
		}
		ids = append(ids, item.ID)
	}
	return ids, nil
}

// DecodeToOne reads a to-one relationship document. A null linkage returns an
// empty id.
func DecodeToOne(c *gin.Context, wantType string) (string, error) {
	body, err := ReadBody(c)
	if err != nil {
		return "", err
	}

	var doc struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return "", err
	}
	if doc.Data == nil {
		return "", errors.New(`the document needs a "data" member`)
	}
	if string(doc.Data) == "null" {
		return "", nil
	}

	var item Identifier
	if err := json.Unmarshal(doc.Data, &item); err != nil {
		return "", err
	}
	if item.Type != wantType {
		return "", errTypeMismatch
	}
	if item.ID == "" {
		return "", errEmptyID
	}
	return item.ID, nil
}

// DecodeError writes the JSON:API error for an invalid request document.
func DecodeError(c *gin.Context, err error) {
	var typeErr *jsonapi.TypeError
	switch {
	case errors.As(err, &typeErr), errors.Is(err, errTypeMismatch):
		Error(c, http.StatusConflict, "The resource type does not match the endpoint.", "type_mismatch")
	case errors.Is(err, errEmptyID):
		Error(c, http.StatusBadRequest, "Every resource identifier needs an id.", "invalid_identifier")
	default:
		Error(c, http.StatusBadRequest, "The request body is not a valid JSON:API document: "+err.Error(), "invalid_document")
	}
}

// CheckClientID enforces the specification rule that a client-generated id is
// a UUID. It writes the error and reports false when the id is invalid.
func CheckClientID(c *gin.Context, id string) bool {
	if id == "" {
		return true
	}
	if _, err := uuid.Parse(id); err != nil {
		ErrorWithPointer(c, http.StatusBadRequest, "/data/id", "A client-generated id must be a UUID.", "invalid_id")
		return false
	}
	return true
}

// CheckDocumentID enforces the PATCH document rules: the resource object must
// carry its id and it must match the URL.
func CheckDocumentID(c *gin.Context, documentID, urlID string) bool {
	if documentID == "" {
		ErrorWithPointer(c, http.StatusBadRequest, "/data/id", "The document must include the resource id.", "missing_id")
		return false
	}
	if documentID != urlID {
		Error(c, http.StatusConflict, "The resource id does not match the URL.", "id_mismatch")
		return false
	}
	return true
}

// RequestURL returns the request path with its query, so document self links
// keep the include, fields, sort and filter parameters the client sent.
func RequestURL(c *gin.Context) string {
	if c.Request.URL.RawQuery == "" {
		return c.Request.URL.Path
	}
	return c.Request.URL.Path + "?" + c.Request.URL.RawQuery
}

// FieldsetQuery returns the query with sparse fieldset values trimmed. The
// parser accepts "fields[teams]=name, city" while the marshaler splits on
// commas without trimming.
func FieldsetQuery(c *gin.Context) url.Values {
	values := c.Request.URL.Query()
	for key, raw := range values {
		if !strings.HasPrefix(key, "fields[") || len(raw) == 0 {
			continue
		}
		fields := strings.Split(raw[0], ",")
		for i, field := range fields {
			fields[i] = strings.TrimSpace(field)
		}
		values.Set(key, strings.Join(fields, ","))
	}
	return values
}
