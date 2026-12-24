// TEST: checks database migrations

package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"

	"projectsphere/internal/config"
)

// emptySchema opens a Store on a new, empty schema that is dropped afterwards.
func emptySchema(t *testing.T, label string) (*Store, string) {
	t.Helper()
	_ = godotenv.Load("../../../.env")
	cfg, err := config.Load()
	if err != nil {
		t.Skipf("integration test skipped, no database config: %v", err)
	}
	admin, err := sql.Open("postgres", cfg.DatabaseURL())
	if err != nil {
		t.Skipf("integration test skipped: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	if err := admin.Ping(); err != nil {
		t.Skipf("integration test skipped, database not reachable: %v", err)
	}

	name := fmt.Sprintf("test_%s_%d", label, time.Now().UnixNano())
	if _, err := admin.Exec("CREATE SCHEMA " + name); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() { _, _ = admin.Exec("DROP SCHEMA " + name + " CASCADE") })

	u, err := url.Parse(cfg.DatabaseURL())
	if err != nil {
		t.Fatalf("parse database url: %v", err)
	}
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	store, err := Open(context.Background(), u.String())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store, name
}

// describe lists the columns, indexes and constraints of a schema as sorted lines.
func describe(t *testing.T, store *Store, schema string) []string {
	t.Helper()
	rows, err := store.db.Query(`
		SELECT concat_ws(' ', 'column', table_name, column_name, data_type, is_nullable, is_identity, column_default)
		FROM information_schema.columns WHERE table_schema = $1 AND table_name <> 'schema_migrations'
		UNION ALL
		SELECT 'index ' || indexdef FROM pg_indexes
		WHERE schemaname = $1 AND tablename <> 'schema_migrations'
		UNION ALL
		SELECT concat_ws(' ', 'constraint', c.relname, k.conname, pg_get_constraintdef(k.oid))
		FROM pg_constraint k
		JOIN pg_class c ON c.oid = k.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = $1 AND c.relname <> 'schema_migrations'`, schema)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	defer rows.Close()

	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan: %v", err)
		}
		lines = append(lines, strings.ReplaceAll(line, schema+".", ""))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	slices.Sort(lines)
	return lines
}

// If this fails, an Ent schema changed without a matching migration file.
func TestMigrations_MatchEntSchema(t *testing.T) {
	ctx := context.Background()
	migrated, migratedName := emptySchema(t, "sql")
	generated, generatedName := emptySchema(t, "ent")

	if err := migrated.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := generated.Client.Schema.Create(ctx); err != nil {
		t.Fatalf("ent create: %v", err)
	}

	got, want := describe(t, migrated, migratedName), describe(t, generated, generatedName)
	for _, line := range want {
		if !slices.Contains(got, line) {
			t.Errorf("missing from migrations: %s", line)
		}
	}
	for _, line := range got {
		if !slices.Contains(want, line) {
			t.Errorf("not in the Ent schema: %s", line)
		}
	}
}

func TestMigrate_RunsOnceAndAdoptsExistingDatabase(t *testing.T) {
	ctx := context.Background()

	fresh, _ := emptySchema(t, "twice")
	for range 2 {
		if err := fresh.Migrate(ctx); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	}

	// A database created before versioning already has its tables.
	old, _ := emptySchema(t, "old")
	if err := old.Client.Schema.Create(ctx); err != nil {
		t.Fatalf("ent create: %v", err)
	}
	if err := old.Migrate(ctx); err != nil {
		t.Fatalf("migrate existing database: %v", err)
	}
}
