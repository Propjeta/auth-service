package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

// NewPostgresConnector creates a new pgxpool.Pool using the provided connection string.
func NewPostgresConnector(connString string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}
	// adjust settings as needed (e.g., MaxConns, IdleTimeout)
	config.MaxConns = 10
	config.MaxConnIdleTime = 5 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.ConnectConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	return pool, nil
}
