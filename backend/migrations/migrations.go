// Package migrations holds the numbered SQL files that build the database,
// and applies the ones a database has not received yet.
package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
)

// files are compiled into the program, so deployment needs no extra folder.
//
//go:embed *.sql
var files embed.FS

// baseline is the migration that matches databases created before versioning.
const baseline = "0001_init.sql"

// lockKey makes a second server wait while the first one is migrating.
const lockKey = 727001

// Apply runs every pending migration in file name order, in one transaction:
// either all of them succeed or the database is left as it was.
// Never edit a file that has been released; add a new numbered file instead.
func Apply(ctx context.Context, db *sql.DB) error {
	names, err := fs.Glob(files, "*.sql") // returned in sorted order
	if err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // does nothing after Commit

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, lockKey); err != nil {
		return fmt.Errorf("lock: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version text PRIMARY KEY,
		applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	// A database with tables but no history already has the first release.
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version)
		SELECT $1::text WHERE to_regclass('users') IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM schema_migrations)`, baseline); err != nil {
		return fmt.Errorf("baseline: %w", err)
	}

	for _, name := range names {
		var done bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, name).Scan(&done); err != nil {
			return fmt.Errorf("check %s: %w", name, err)
		}
		if done {
			continue
		}
		statements, err := files.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(statements)); err != nil {
			return fmt.Errorf("apply %s: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
			return fmt.Errorf("record %s: %w", name, err)
		}
	}
	return tx.Commit()
}
