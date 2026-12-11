// Package database owns the schema: migrations, demo data and transaction helpers.
package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The SQL files are compiled into the binary, so the deployed server needs no
// files next to it and can never run against a different set of migrations.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrate applies every file in migrations/ that this database has not run yet,
// in file-name order. Each file runs in its own transaction: it is applied
// completely or not at all, and is recorded as applied in that same transaction.
//
// It assumes only one server instance migrates at a time. That holds on Render's
// free tier, which runs a single instance.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    text PRIMARY KEY,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	// ReadDir returns files sorted by name. That is why migration files start
	// with a zero-padded number: 0002 must sort after 0001 (and 0010 after 0009).
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}

	for _, entry := range entries {
		version := entry.Name()

		var applied bool
		err := pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, version,
		).Scan(&applied)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", version, err)
		}
		if applied {
			continue
		}

		sql, err := migrationFiles.ReadFile("migrations/" + version)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", version, err)
		}

		err = WithTx(ctx, pool, func(tx pgx.Tx) error {
			// Exec without arguments sends the text as-is, which lets one call
			// run a whole file of statements.
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version)
			return err
		})
		if err != nil {
			return fmt.Errorf("apply migration %s: %w", version, err)
		}
		log.Printf("applied migration %s", version)
	}
	return nil
}

// WithTx runs fn inside a transaction: committed if fn returns nil, rolled back
// if it returns an error. Exported (capital W) because checkout uses it too.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	// Rollback after a successful Commit does nothing, so deferring it undoes
	// the transaction on every error path without repeating the call on each one.
	defer tx.Rollback(ctx)

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
