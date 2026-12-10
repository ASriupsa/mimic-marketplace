package main

import (
	"net/url"
	"slices"
	"strings"
	"testing"
)

// Each case is one query string and what parseStoreQuery should make of it.
// A table of cases keeps every rule visible in one place; adding a rule means
// adding a line.
func TestParseStoreQuery(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantErr   bool
		wantSort  string
		wantPage  int
		wantPlats []string
	}{
		{name: "defaults", query: "", wantSort: "newest", wantPage: 1},
		{name: "several platforms", query: "platform=steam&platform=gog", wantSort: "newest", wantPage: 1, wantPlats: []string{"steam", "gog"}},
		{name: "blank platform means any", query: "platform=", wantSort: "newest", wantPage: 1},
		{name: "valid sort and page", query: "sort=price_asc&page=3", wantSort: "price_asc", wantPage: 3},
		// %3B is an encoded ";": an attempt to append SQL through the sort value.
		{name: "unknown sort", query: "sort=name%3B+DROP+TABLE+keys", wantErr: true},
		{name: "page zero", query: "page=0", wantErr: true},
		{name: "page not a number", query: "page=two", wantErr: true},
		{name: "negative price", query: "min_price=-1", wantErr: true},
		{name: "price in euros with decimals", query: "max_price=19.99", wantErr: true},
		{name: "price too large", query: "max_price=99999999999", wantErr: true},
		{name: "min above max", query: "min_price=5000&max_price=1000", wantErr: true},
		{name: "search defaults to relevance", query: "q=elden", wantSort: "relevance", wantPage: 1},
		{name: "search with explicit sort", query: "q=elden&sort=price_asc", wantSort: "price_asc", wantPage: 1},
		{name: "blank search is no search", query: "q=+++", wantSort: "newest", wantPage: 1},
		{name: "relevance without a search", query: "sort=relevance", wantErr: true},
		{name: "search too long", query: "q=" + strings.Repeat("a", maxSearchLength+1), wantErr: true},
	}

	for _, tc := range tests {
		// t.Run gives each case its own name in the output, so a failure says which one.
		t.Run(tc.name, func(t *testing.T) {
			q, err := url.ParseQuery(tc.query)
			if err != nil {
				t.Fatalf("bad test query %q: %v", tc.query, err)
			}

			got, err := parseStoreQuery(q)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Sort != tc.wantSort {
				t.Errorf("sort = %q, want %q", got.Sort, tc.wantSort)
			}
			if got.Page != tc.wantPage {
				t.Errorf("page = %d, want %d", got.Page, tc.wantPage)
			}
			if !slices.Equal(got.Platforms, tc.wantPlats) {
				t.Errorf("platforms = %v, want %v", got.Platforms, tc.wantPlats)
			}
		})
	}
}

func TestParseStoreQueryPrices(t *testing.T) {
	q, _ := url.ParseQuery("min_price=0&max_price=2500")
	got, err := parseStoreQuery(q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 0 is a real limit, not "missing": that is why the field is a pointer.
	if got.MinPrice == nil || *got.MinPrice != 0 {
		t.Errorf("MinPrice = %v, want pointer to 0", got.MinPrice)
	}
	if got.MaxPrice == nil || *got.MaxPrice != 2500 {
		t.Errorf("MaxPrice = %v, want pointer to 2500", got.MaxPrice)
	}
}
