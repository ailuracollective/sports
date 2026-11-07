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
	"github.com/go-playground/validator/v10"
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

// DecodeToMany reads a to-many relationship document with Gin's JSON binding
// and validates its identifiers with the shared validator. It keeps the
// existing JSON:API errors: a missing or oversized data array is a 400
// invalid_document, a mismatched type is a 409 type_mismatch and an identifier
// without an id is a 400 invalid_identifier.
func DecodeToMany(c *gin.Context, wantType string) ([]string, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes)

	var doc struct {
		// The 100 is MaxRelationshipIDs; keep the tag literal and the constant
		// in sync.
		Data *[]Identifier `json:"data" binding:"required,max=100,dive"`
	}
	if err := c.ShouldBindJSON(&doc); err != nil {
		// Preserve the original precedence: size, then type, then id.
		if doc.Data != nil && len(*doc.Data) > MaxRelationshipIDs {
			return nil, fmt.Errorf("at most %d resource identifiers are allowed", MaxRelationshipIDs)
		}
		if doc.Data != nil {
			for _, item := range *doc.Data {
				if item.Type != wantType {
					return nil, errTypeMismatch
				}
			}
		}
		return nil, relationshipDecodeError(err)
	}
	if doc.Data == nil {
		return nil, errors.New(`the document needs a "data" array`)
	}

	ids := make([]string, 0, len(*doc.Data))
	for _, item := range *doc.Data {
		if item.Type != wantType {
			return nil, errTypeMismatch
		}
		ids = append(ids, item.ID)
	}
	return ids, nil
}

// relationshipDecodeError maps validator failures on a relationship document to
// the error vocabulary DecodeError already knows.
func relationshipDecodeError(err error) error {
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		return err
	}
	for _, fieldErr := range invalid {
		switch strings.ToLower(fieldErr.Field()) {
		case "data":
			if fieldErr.Tag() == "max" {
				return fmt.Errorf("at most %d resource identifiers are allowed", MaxRelationshipIDs)
			}
			return errors.New(`the document needs a "data" array`)
		case "type":
			return errTypeMismatch
		case "id":
			return errEmptyID
		}
	}
	return err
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

// CheckDocumentID enforces the PATCH document rules: the resource object must
// carry its id and it must match the URL. It runs after decoding and before
// attribute validation so these protocol errors keep their original precedence.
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
