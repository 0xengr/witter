// Package postgres opens the connection pool to the database and runs the
// schema migrations.
package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/0xengr/witter/db"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect creates a pgx connection pool from the given URL and verifies that
// the database is reachable before returning it. If the ping fails, the pool
// is closed so no resources are leaked and a nil pool with the error is
// returned; this lets callers fail fast at startup instead of on first query.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	// pgxpool.New parses the URL and configures the pool, but does not open
	// connections eagerly, so a successful call alone doesn't prove the DB
	// is available.
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}

	// Fail fast: establish a connection now and close the pool if the
	// database is unreachable.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Migrate applies all pending migrations from the migrations directory that
// is embedded into the binary via db.Migrations. It is safe to call when the
// database is already up to date: the no-change signal from golang-migrate is
// treated as success.
func Migrate(url string) error {
	// Expose the embedded migration files as a golang-migrate source so the
	// binary can be deployed without shipping separate migration files.
	src, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return err
	}

	// golang-migrate's pgx/v5 driver registers itself under the "pgx5"
	// scheme, so translate the standard "postgres://" URL accordingly.
	target := strings.Replace(url, "postgres://", "pgx5://", 1)
	m, err := migrate.NewWithSourceInstance("iofs", src, target)
	if err != nil {
		return err
	}
	// Release both the source and database handles when done.
	defer m.Close()

	// Apply every migration that hasn't been run yet. ErrNoChange simply
	// means the schema is already current, so it is not a failure.
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}
