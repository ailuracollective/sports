package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

var testListConfig = ListConfig{
	Params: []string{
		"page[number]", "page[size]", "sort", "include",
		"fields[teams]",
	},
	Sort:     map[string]bool{"name": true, "createdAt": true},
	Filters:  map[string]bool{"name": true, "email": true},
	Includes: []string{"players"},
	Fields: map[string]map[string]bool{
		"teams": {"name": true, "players": true},
	},
}

func TestParseListDefaults(t *testing.T) {
	list, err := ParseList(url.Values{}, testListConfig)
	if err != nil {
		t.Fatal(err)
	}
	if list.Page != (query.Page{Number: 1, Size: 10}) {
		t.Fatalf("page = %+v", list.Page)
	}
	if len(list.Sort) != 0 || len(list.Include) != 0 || len(list.Filters) != 0 {
		t.Fatalf("sort = %+v, include = %v, filters = %+v", list.Sort, list.Include, list.Filters)
	}
}

func TestParseList(t *testing.T) {
	values := url.Values{
		"page[number]":  {"2"},
		"page[size]":    {"25"},
		"sort":          {"-name,createdAt"},
		"include":       {"players"},
		"fields[teams]": {"name, players"},
		"filter[name]":  {"x"},
	}
	list, err := ParseList(values, testListConfig)
	if err != nil {
		t.Fatal(err)
	}
	if list.Page != (query.Page{Number: 2, Size: 25}) {
		t.Fatalf("page = %+v", list.Page)
	}
	if len(list.Sort) != 2 || list.Sort[0] != (query.Sort{Field: "name", Desc: true}) || list.Sort[1].Field != "createdAt" {
		t.Fatalf("sort = %+v", list.Sort)
	}
	if len(list.Filters) != 1 || list.Filters[0] != (query.Filter{Field: "name", Value: "x"}) {
		t.Fatalf("filters = %+v", list.Filters)
	}
	if !list.Includes("players") {
		t.Fatal("include players = false")
	}
}

func TestParseListFilters(t *testing.T) {
	list, err := ParseList(url.Values{
		"filter[name]":  {"  Ada  "},
		"filter[email]": {"example"},
	}, testListConfig)
	if err != nil {
		t.Fatal(err)
	}
	want := []query.Filter{{Field: "email", Value: "example"}, {Field: "name", Value: "Ada"}}
	if len(list.Filters) != len(want) || list.Filters[0] != want[0] || list.Filters[1] != want[1] {
		t.Fatalf("filters = %+v, want %+v", list.Filters, want)
	}

	// An empty filter is the same as no filter.
	list, err = ParseList(url.Values{"filter[name]": {"   "}}, testListConfig)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Filters) != 0 {
		t.Fatalf("filters = %+v, want none", list.Filters)
	}

	// Fields are validated, not silently ignored.
	if _, err := ParseList(url.Values{"filter[unknown]": {"x"}}, testListConfig); err == nil {
		t.Fatal("unknown filter field was accepted")
	} else if queryErr, ok := err.(*QueryError); !ok || queryErr.Parameter != "filter[unknown]" {
		t.Fatalf("err = %v, want filter[unknown]", err)
	}

	// The value is bounded so a client cannot send an unbounded pattern.
	long := strings.Repeat("a", maxFilterValueLength+1)
	if _, err := ParseList(url.Values{"filter[name]": {long}}, testListConfig); err == nil {
		t.Fatal("oversized filter was accepted")
	}
}

func TestParseListPageSizes(t *testing.T) {
	for _, size := range []int{10, 25, 50, 100} {
		list, err := ParseList(url.Values{"page[size]": {strconv.Itoa(size)}}, testListConfig)
		if err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if list.Page.Size != size {
			t.Fatalf("size = %d, want %d", list.Page.Size, size)
		}
	}
	for _, size := range []int{1, 5, 20, 75, 101} {
		if _, err := ParseList(url.Values{"page[size]": {strconv.Itoa(size)}}, testListConfig); err == nil {
			t.Errorf("size %d was accepted", size)
		}
	}
}

func TestParseListRejects(t *testing.T) {
	for _, values := range []url.Values{
		{"page[number]": {"0"}},
		{"page[size]": {"20"}},
		{"page[size]": {"101"}},
		{"sort": {"nope"}},
		{"include": {"nope"}},
		{"fields[teams]": {"nope"}},
		{"filter[nope]": {"x"}},
	} {
		if _, err := ParseList(values, testListConfig); err == nil {
			t.Errorf("ParseList(%v) = nil error", values)
		}
	}
}

func TestParseShow(t *testing.T) {
	if _, err := ParseShow(url.Values{"include": {"players"}}, []string{"players"}, map[string]map[string]bool{"teams": {"name": true}}); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseShow(url.Values{"sort": {"name"}}, nil, nil); err == nil {
		t.Fatal("ParseShow accepted sort on a single resource")
	}
}

func TestPageLinks(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/api/teams?filter[city]=Quito&page[number]=2&page[size]=25", nil)

	link := PageLinks(c, 60, query.Page{Number: 2, Size: 25})
	self, _ := link.Self.(string)
	if self == "" || link.Last == "" || link.Next == "" || link.Prev == "" {
		t.Fatalf("links = %+v", link)
	}
	if !strings.Contains(self, "filter%5Bcity%5D=Quito") || !strings.Contains(self, "page%5Bnumber%5D=2") {
		t.Fatalf("self link lost the query: %s", self)
	}
	if !strings.Contains(link.Last, "page%5Bnumber%5D=3") {
		t.Fatalf("last link = %s", link.Last)
	}
}

func TestValidationErrorPointers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	ValidationError(c, &apperr.ValidationError{Fields: []apperr.FieldError{
		{Field: "name", Detail: "blank"},
		{Field: "team", Detail: "missing"},
		{Field: "id", Detail: "invalid"},
	}}, map[string]bool{"team": true})

	var doc struct {
		Errors []struct {
			Source struct {
				Pointer string `json:"pointer"`
			} `json:"source"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	want := []string{"/data/attributes/name", "/data/relationships/team", "/data/id"}
	if len(doc.Errors) != len(want) {
		t.Fatalf("errors = %d, want %d", len(doc.Errors), len(want))
	}
	for i, pointer := range want {
		if doc.Errors[i].Source.Pointer != pointer {
			t.Errorf("pointer %d = %q, want %q", i, doc.Errors[i].Source.Pointer, pointer)
		}
	}
}
