// Package query holds the paging and sorting values shared by use cases and
// the HTTP layer.
package query

import "math"

// Page is a one-based page request.
type Page struct {
	Number int
	Size   int
}

// Offset returns the number of rows to skip for the page. It saturates instead
// of overflowing on absurd page numbers.
func (p Page) Offset() int {
	if p.Number < 1 || p.Size < 1 {
		return 0
	}
	if p.Number-1 > math.MaxInt/p.Size {
		return math.MaxInt
	}
	return (p.Number - 1) * p.Size
}

// Sort orders a collection by one attribute.
type Sort struct {
	Field string
	Desc  bool
}

// SortField implements database.Sorter.
func (s Sort) SortField() string { return s.Field }

// SortDescending implements database.Sorter.
func (s Sort) SortDescending() bool { return s.Desc }

// Filter narrows a collection by one public field. Repositories map the field
// to its SQL expression and match the value as a case-insensitive contains.
type Filter struct {
	Field string
	Value string
}
