package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// getProductJSON sends a GET through a mux with the product route, the same
// pattern main.go registers, so {slug} is filled in exactly as in the real
// server. It decodes the body into `into` and returns the status code.
func getProductJSON(t *testing.T, path string, into any) int {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/products/{slug}", productHandler(testPool(t)))

	rec := httptest.NewRecorder() // records the status and body the handler writes
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

	if err := json.NewDecoder(rec.Body).Decode(into); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return rec.Code
}

func TestProductDetail(t *testing.T) {
	var got productDetail
	status := getProductJSON(t, "/api/products/hades", &got)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if got.Name != "Hades" || got.ReleaseDate != "2020-09-17" {
		t.Errorf("got %q released %q, want Hades released 2020-09-17", got.Name, got.ReleaseDate)
	}
	if len(got.Offers) < 2 {
		t.Fatalf("got %d offers; the page is for comparing several", len(got.Offers))
	}
	for i, o := range got.Offers {
		if o.Stock < 1 {
			t.Errorf("offer %d has stock %d; sold-out offers must not be listed", o.ID, o.Stock)
		}
		if i > 0 && o.PriceCents < got.Offers[i-1].PriceCents {
			t.Errorf("offers not cheapest first: %d after %d", o.PriceCents, got.Offers[i-1].PriceCents)
		}
	}
}

func TestProductNotFound(t *testing.T) {
	var got errorResponse
	status := getProductJSON(t, "/api/products/no-such-game", &got)

	if status != http.StatusNotFound {
		t.Errorf("status = %d, want 404", status)
	}
	if got.Error == "" {
		t.Error("want an error message in the body")
	}
}
