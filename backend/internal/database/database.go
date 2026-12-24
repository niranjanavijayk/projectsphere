// Package database opens the PostgreSQL connection and the Ent client.
package database // Part of the "database" package

// Imports
import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// Imports
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq" // registers the "postgres" driver

	// Imports
	"projectsphere/ent"
	"projectsphere/migrations"
)

// Store wraps the Ent client and the raw connection pool.
type Store struct {
	Client *ent.Client // Field: client
	db     *sql.DB
}

// Open connects to PostgreSQL, configures the pool and checks the connection.
func Open(ctx context.Context, url string) (*Store, error) {
	// Call open, get db
	db, err := sql.Open("postgres", url)

	// Stop if something failed
	if err != nil {
		// Return the result
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	// Runs when this function ends
	defer cancel()

	// Run it and check for an error
	if err := db.PingContext(pingCtx); err != nil {
		//   comes from close
		_ = db.Close()

		// Return the result
		return nil, fmt.Errorf("ping database: %w", err)
	}

	// Drv comes from open db
	drv := entsql.OpenDB(dialect.Postgres, db)

	// Return the result
	return &Store{Client: ent.NewClient(ent.Driver(drv)), db: db}, nil
}

// Ping checks that the database still answers. It lets Store be used by /health.
func (s *Store) Ping(ctx context.Context) error {
	// Return the result
	return s.db.PingContext(ctx)
}

// Migrate applies the versioned SQL files that have not run on this database.
func (s *Store) Migrate(ctx context.Context) error {
	// Return the result
	return migrations.Apply(ctx, s.db)
}

// Close releases the connection pool.
func (s *Store) Close() error {
	// Return the result
	return s.Client.Close()
}
