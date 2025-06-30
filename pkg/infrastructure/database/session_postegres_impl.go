package database

import (
	"context"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

// Session defines an interface for executing a function within a transaction.
type Session interface {
	Execute(ctx context.Context, call func(tx pgx.Tx) error) error
}

// SessionPostgresImpl implements Session.
type SessionPostgresImpl struct {
	pool *pgxpool.Pool
}

// NewPostgresSession creates a new SessionPostgresImpl.
func NewPostgresSession(pool *pgxpool.Pool) *SessionPostgresImpl {
	return &SessionPostgresImpl{pool: pool}
}

// Execute runs a function within a transaction.
func (sp *SessionPostgresImpl) Execute(ctx context.Context, call func(tx pgx.Tx) error) error {
	tx, err := sp.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := call(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
