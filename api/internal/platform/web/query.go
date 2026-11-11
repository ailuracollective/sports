package web

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/query"
)

const defaultPageSize = 10

// maxFilterValueLength bounds one filter value, so a client cannot turn the
// contains match into an expensive pattern.
const maxFilterValueLength = 200

// allowedPageSizes are the page sizes clients may request. A fixed set keeps
// cache keys, links and payload sizes predictable.
var allowedPageSizes = map[int]bool{10: true, 25: true, 50: true, 100: true}

// QueryError reports an invalid query parameter.
type QueryError struct {
	Parameter string
	Detail    string
}

// Error implements the error interface.
func (e *QueryError) Error() string {
	return e.Parameter + ": " + e.Detail
}

// ListConfig describes the query parameters a collection endpoint accepts.
type ListConfig struct {
	Params   []string
	Sort     map[string]bool
	Filters  map[string]bool
	Includes []string
	Fields   map[string]map[string]bool
}

// List is the pagination, sorting, filtering and inclusion parsed from a
// request.
type List struct {
	Page    query.Page
	Sort    []query.Sort
	Filters []query.Filter
	Include map[string]bool
}

// Includes reports whether the client requested a relationship.
func (l List) Includes(name string) bool {
	return l.Include[name]
}

// ParseList validates and parses the query parameters of a collection.
func ParseList(values url.Values, cfg ListConfig) (List, error) {
	list := List{
		Page:    query.Page{Number: 1, Size: defaultPageSize},
		Include: map[string]bool{},
	}

	if err := checkParams(values, append(slices.Clone(cfg.Params), filterParams(cfg.Filters)...)); err != nil {
		return list, err
	}

	if raw := values.Get("page[number]"); raw != "" {
		number, err := strconv.Atoi(raw)
		if err != nil || number < 1 {
			return list, &QueryError{Parameter: "page[number]", Detail: "must be a positive integer"}
		}
		list.Page.Number = number
	}
	if raw := values.Get("page[size]"); raw != "" {
		size, err := strconv.Atoi(raw)
		if err != nil || !allowedPageSizes[size] {
			return list, &QueryError{
				Parameter: "page[size]",
				Detail:    "must be one of 10, 25, 50 or 100",
			}
		}
		list.Page.Size = size
	}

	if raw := values.Get("sort"); raw != "" {
		sorts, err := parseSort(raw, cfg.Sort)
		if err != nil {
			return list, err
		}
		list.Sort = sorts
	}

	if len(cfg.Filters) > 0 {
		fields := make([]string, 0, len(cfg.Filters))
		for field := range cfg.Filters {
			fields = append(fields, field)
		}
		slices.Sort(fields)
		for _, field := range fields {
			param := "filter[" + field + "]"
			value := strings.TrimSpace(values.Get(param))
			if value == "" {
				continue
			}
			if utf8.RuneCountInString(value) > maxFilterValueLength {
				return list, &QueryError{
					Parameter: param,
					Detail:    fmt.Sprintf("must be at most %d characters", maxFilterValueLength),
				}
			}
			list.Filters = append(list.Filters, query.Filter{Field: field, Value: value})
		}
	}

	if raw := values.Get("include"); raw != "" {
		known := make(map[string]bool, len(cfg.Includes))
		for _, name := range cfg.Includes {
			known[name] = true
		}
		for _, name := range strings.Split(raw, ",") {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if !known[name] {
				return list, &QueryError{Parameter: "include", Detail: fmt.Sprintf("unknown relationship %q", name)}
			}
			list.Include[name] = true
		}
	}

	for resource, allowed := range cfg.Fields {
		key := "fields[" + resource + "]"
		if !values.Has(key) {
			continue
		}
		for _, field := range strings.Split(values.Get(key), ",") {
			field = strings.TrimSpace(field)
			if field == "" {
				continue
			}
			if !allowed[field] {
				return list, &QueryError{
					Parameter: "fields[" + resource + "]",
					Detail:    fmt.Sprintf("unknown field %q", field),
				}
			}
		}
	}

	return list, nil
}

// ParseShow validates and parses the query parameters of a single-resource
// endpoint: only include and sparse fieldsets apply.
func ParseShow(values url.Values, includes []string, fields map[string]map[string]bool) (List, error) {
	params := make([]string, 0, len(fields)+1)
	if len(includes) > 0 {
		params = append(params, "include")
	}
	for resource := range fields {
		params = append(params, "fields["+resource+"]")
	}
	return ParseList(values, ListConfig{Params: params, Includes: includes, Fields: fields})
}

func checkParams(values url.Values, params []string) error {
	known := make(map[string]bool, len(params))
	for _, name := range params {
		known[name] = true
	}
	for name := range values {
		if !known[name] {
			return &QueryError{Parameter: name, Detail: "unknown query parameter"}
		}
	}
	return nil
}

// filterParams returns the query parameter names of the configured filters.
func filterParams(filters map[string]bool) []string {
	params := make([]string, 0, len(filters))
	for field := range filters {
		params = append(params, "filter["+field+"]")
	}
	return params
}

func parseSort(raw string, fields map[string]bool) ([]query.Sort, error) {
	var sorts []query.Sort
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		sort := query.Sort{Field: part}
		if strings.HasPrefix(part, "-") {
			sort.Field = strings.TrimPrefix(part, "-")
			sort.Desc = true
		}
		if !fields[sort.Field] {
			return nil, &QueryError{Parameter: "sort", Detail: fmt.Sprintf("unknown sort field %q", sort.Field)}
		}
		sorts = append(sorts, sort)
	}
	return sorts, nil
}

// WriteQueryError writes err as a JSON:API 400; an unknown error falls back to
// a generic invalid-query message.
func WriteQueryError(c *gin.Context, err error) {
	var queryErr *QueryError
	if errors.As(err, &queryErr) {
		status := http.StatusBadRequest
		JSONAPI(c, status, []jsonapi.Error{{
			Status: &status,
			Code:   "invalid_query",
			Title:  http.StatusText(status),
			Detail: queryErr.Detail,
			Source: &jsonapi.ErrorSource{Parameter: queryErr.Parameter},
		}})
		return
	}
	Error(c, http.StatusBadRequest, "Invalid query.", "invalid_query")
}

// PageMeta returns the collection meta: the exact row count before paging, so a
// client can show "x of y" without walking every page.
func PageMeta(total int) map[string]any {
	return map[string]any{"total": total}
}

// PageLinks builds the pagination links of a collection page, preserving the
// sorting, filters, includes and fieldsets of the request.
func PageLinks(c *gin.Context, total int, page query.Page) *jsonapi.Link {
	last := 1
	if total > 0 {
		last = (total + page.Size - 1) / page.Size
	}

	urlFor := func(number int) string {
		values := c.Request.URL.Query()
		values.Set("page[number]", strconv.Itoa(number))
		values.Set("page[size]", strconv.Itoa(page.Size))
		return c.Request.URL.Path + "?" + values.Encode()
	}

	link := &jsonapi.Link{Self: urlFor(page.Number), First: urlFor(1), Last: urlFor(last)}
	if page.Number < last {
		link.Next = urlFor(page.Number + 1)
	}
	if page.Number > 1 {
		link.Prev = urlFor(page.Number - 1)
	}
	return link
}
