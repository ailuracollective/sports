package query

import (
	"math"
	"testing"
)

func TestPageOffset(t *testing.T) {
	cases := []struct {
		page Page
		want int
	}{
		{Page{Number: 1, Size: 10}, 0},
		{Page{Number: 3, Size: 10}, 20},
		{Page{Number: 0, Size: 10}, 0},
		{Page{Number: 1, Size: 0}, 0},
		{Page{Number: math.MaxInt, Size: 10}, math.MaxInt},
	}
	for _, c := range cases {
		if got := c.page.Offset(); got != c.want {
			t.Errorf("%+v.Offset() = %d, want %d", c.page, got, c.want)
		}
	}
}

func TestSort(t *testing.T) {
	sort := Sort{Field: "name", Desc: true}
	if got := sort.SortField(); got != "name" {
		t.Fatalf("SortField() = %q", got)
	}
	if !sort.SortDescending() {
		t.Fatal("SortDescending() = false")
	}
}
