// Package testutil gives integration tests a fresh, private PostgreSQL schema.
package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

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
	cfg, err := config.Load()
	if err != nil {
		t.Skipf("integration test skipped, no database config: %v", err)
	}
	baseURL := cfg.DatabaseURL()

	admin, err := sql.Open("postgres", baseURL)
	if err != nil {
		t.Skipf("integration test skipped: %v", err)
	}
	ctx := context.Background()
	if err := admin.PingContext(ctx); err != nil {
		_ = admin.Close()
		t.Skipf("integration test skipped, database not reachable (run: docker compose up -d db): %v", err)
	}

	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		_ = admin.Close()
		t.Fatalf("create schema: %v", err)
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		t.Fatalf("parse database url: %v", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()

	db, err := sql.Open("postgres", u.String())
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("migrate test schema: %v", err)
	}

	t.Cleanup(func() {
		_ = client.Close()
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close()
	})
	return client
}
