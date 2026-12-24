// Package testutil gives integration tests a fresh, private PostgreSQL schema.
package testutil // Part of the "testutil" package

// Imports
import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"testing"
	"time"

	// Imports
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	// Imports
	"projectsphere/ent"
	"projectsphere/internal/config"
)

// NewClient connects to the same PostgreSQL as development, but creates a brand-new
// schema (like a private folder of tables) for ONE test and deletes it afterwards.
// Your real data is never touched. If the database is not reachable the test is skipped.
func NewClient(t *testing.T) *ent.Client {
	t.Helper()
	// tests run inside backend/internal/<package>, so the project root is three levels up
	_ = godotenv.Load("../../../.env")

	// Call load, get cfg
	cfg, err := config.Load()

	// Stop if something failed
	if err != nil {
		t.Skipf("integration test skipped, no database config: %v", err)
	}

	// Base url comes from database url
	baseURL := cfg.DatabaseURL()

	// Call open, get admin
	admin, err := sql.Open("postgres", baseURL)

	// Stop if something failed
	if err != nil {
		t.Skipf("integration test skipped: %v", err)
	}

	// Ctx comes from background
	ctx := context.Background()

	// Run it and check for an error
	if err := admin.PingContext(ctx); err != nil {
		//   comes from close
		_ = admin.Close()
		t.Skipf("integration test skipped, database not reachable (run: docker compose up -d db): %v", err)
	}

	// Schema comes from sprintf
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())

	// Check the condition
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		//   comes from close
		_ = admin.Close()
		t.Fatalf("create schema: %v", err)
	}

	// Call parse, get u
	u, err := url.Parse(baseURL)

	// Stop if something failed
	if err != nil {
		t.Fatalf("parse database url: %v", err)
	}

	// Start a database query
	q := u.Query()
	q.Set("search_path", schema)

	// Set raw query
	u.RawQuery = q.Encode()

	// Call open, get db
	db, err := sql.Open("postgres", u.String())

	// Stop if something failed
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	// Client comes from new client
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db)))

	// Run it and check for an error
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("migrate test schema: %v", err)
	}

	t.Cleanup(func() {
		//   comes from close
		_ = client.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")

		//   comes from close
		_ = admin.Close()
	})
	return client // Return the result
}
