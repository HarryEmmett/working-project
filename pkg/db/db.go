package db

import "context"

// DB wraps the shared database connection pool.
// TODO: wrap a *pgxpool.Pool once implemented.
type DB struct{}

// Connect opens a connection pool to Postgres using the given DSN.
// TODO: implement.
func Connect(ctx context.Context, dsn string) (*DB, error) {
	return nil, nil
}

// Close closes the underlying connection pool.
// TODO: implement.
func (d *DB) Close() {
}
