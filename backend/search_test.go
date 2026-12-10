package main

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestSearch runs real searches through productsSQL against the seeded
// database, because search quality depends on PostgreSQL's pg_trgm scoring and
// cannot be checked without it. The expected results assume the seed data
// (backend/internal/database/seed.sql).
//
// It runs only when TEST_DATABASE_URL is set, so `go test ./...` still passes
// on a machine without a database. Locally, in PowerShell:
//
//	$env:TEST_DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"
//	go test ./...
func TestSearch(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping the database search test")
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	// t.Cleanup runs when the test (and all its t.Run cases) has finished.
	t.Cleanup(pool.Close)

	tests := []struct {
		search string
		want   []string // product slugs, in the expected order
	}{
		// Typos.
		{"eldn rign", []string{"elden-ring"}},
		{"wticher 3", []string{"the-witcher-3-wild-hunt"}},
		{"skyrm", []string{"skyrim-special-edition"}},
		{"hollow night", []string{"hollow-knight"}},
		// Partial names.
		{"zeld tears", []string{"zelda-tears-of-the-kingdom"}},
		{"mario", []string{"mario-kart-8-deluxe", "super-mario-odyssey"}},
		// "Elder Scrolls" is similar to "elden" but far below the exact match,
		// so the gap rule leaves it out.
		{"elden", []string{"elden-ring"}},
		// Equal scores: names with a word starting with "re" come first.
		{"re", []string{"red-dead-redemption-2", "resident-evil-4", "assassins-creed-valhalla", "call-of-duty-modern-warfare-iii"}},
		// % is an ordinary character, not a wildcard: nothing matches.
		{"50%", nil},
	}

	for _, tc := range tests {
		t.Run(tc.search, func(t *testing.T) {
			items, _, err := listProducts(context.Background(), pool, storeQuery{Search: tc.search, Sort: "relevance", Page: 1})
			if err != nil {
				t.Fatalf("listProducts: %v", err)
			}
			var got []string
			for _, item := range items {
				got = append(got, item.Slug)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("search %q = %v, want %v", tc.search, got, tc.want)
			}
		})
	}
}
