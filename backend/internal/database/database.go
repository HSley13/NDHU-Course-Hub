// Package database manages the PostgreSQL connection pool.
// It uses pgx which is a pure-Go driver — no CGO needed.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect creates a new pgx connection pool.
// The pool manages multiple connections so handlers don't share one.
//
// Why a pool?
//   - Each HTTP request can grab its own connection from the pool
//   - No contention between concurrent requests
//   - pgx handles reconnecting on transient failures
func Connect(dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parsing database DSN: %w", err)
	}

	// Pool tuning — sensible defaults for a small campus app
	config.MaxConns = 20                      // Max simultaneous connections
	config.MinConns = 2                       // Keep at least 2 warm connections
	config.MaxConnLifetime = 30 * time.Minute // Recycle connections after 30 min
	config.MaxConnIdleTime = 5 * time.Minute  // Close idle connections after 5 min

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("creating connection pool: %w", err)
	}

	// Verify the connection actually works
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	return pool, nil
}
