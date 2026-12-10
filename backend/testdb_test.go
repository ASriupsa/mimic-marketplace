package main

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// testPool connects to the database named by TEST_DATABASE_URL, or skips the
// calling test when it is not set, so `go test ./...` still passes on a machine
// without a database. The tests that use it expect the seed data
// (backend/internal/database/seed.sql). Locally, in PowerShell:
//
//	$env:TEST_DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"
//	go test ./...
//
// (Files ending in _test.go are compiled only by `go test`, never into the server.)
func testPool(t *testing.T) *pgxpool.Pool {
	// Helper marks this as a helper, so a failure is reported at the caller's line.
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping database test")
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	// t.Cleanup runs when the test (and all its t.Run cases) has finished.
	t.Cleanup(pool.Close)
	return pool
}
