package database

import (
	"context"
	_ "embed" // the blank import enables //go:embed for a single file
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed seed.sql
var seedSQL string

// Seed loads the demo catalog. It does nothing if any product exists, so running
// it twice, or against production by mistake, cannot duplicate or wipe data.
// To start over locally, delete the database volume: docker compose down -v.
func Seed(ctx context.Context, pool *pgxpool.Pool) error {
	var seeded bool
	err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products)`).Scan(&seeded)
	if err != nil {
		return fmt.Errorf("check for existing products: %w", err)
	}
	if seeded {
		log.Print("seed: products already exist, skipping")
		return nil
	}

	// One transaction: if any statement fails, nothing from the seed remains.
	// It is also required by the temporary table, which is dropped on commit.
	return withTx(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, seedSQL)
		return err
	})
}
