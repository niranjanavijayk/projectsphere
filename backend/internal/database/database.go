// Package database opens the PostgreSQL connection and the Ent client.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq" // registers the "postgres" driver

	"projectsphere/ent"
	"projectsphere/migrations"
)

// Store wraps the Ent client and the raw connection pool.
type Store struct {
	Client *ent.Client
	db     *sql.DB
}

// Open connects to PostgreSQL, configures the pool and checks the connection.
func Open(ctx context.Context, url string) (*Store, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	drv := entsql.OpenDB(dialect.Postgres, db)
	return &Store{Client: ent.NewClient(ent.Driver(drv)), db: db}, nil
}

// Ping checks that the database still answers. It lets Store be used by /health.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Migrate applies the versioned SQL files that have not run on this database.
func (s *Store) Migrate(ctx context.Context) error {
	return migrations.Apply(ctx, s.db)
}

// Close releases the connection pool.
func (s *Store) Close() error {
	return s.Client.Close()
}
