package database

import (
	"auth-service/pkg/helper/factory"
	"auth-service/pkg/infrastructure/log"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

// Updater defines a minimal interface for update operations.
type Updater[DomainModel any] interface {
	// UpdateOne updates one row in the given table using filter and update data.
	UpdateOne(ctx context.Context, filter map[string]interface{}, data map[string]interface{}) error
	// UpdateOneByID updates one row given the primary key "id".
	UpdateOneByID(ctx context.Context, id interface{}, data map[string]interface{}) error
}

var _ Updater[any] = (*UpdaterPostgresImpl[any, any])(nil)

// UpdaterPostgresImpl implements the Updater interface using pgxpool.
type UpdaterPostgresImpl[DomainModel, DatabaseModel any] struct {
	pool    *pgxpool.Pool
	log     log.Logger
	factory factory.Factory[DomainModel, DatabaseModel]
	table   string
}

// NewPostgresUpdater creates a new updater instance.
func NewPostgresUpdater[DomainModel, DatabaseModel any](
	pool *pgxpool.Pool,
	log log.Logger,
	factory factory.Factory[DomainModel, DatabaseModel],
	table string,
) *UpdaterPostgresImpl[DomainModel, DatabaseModel] {
	return &UpdaterPostgresImpl[DomainModel, DatabaseModel]{
		pool:    pool,
		log:     log,
		factory: factory,
		table:   table,
	}
}

// UpdateOne builds an UPDATE query from a filter and data map.
func (up *UpdaterPostgresImpl[DomainModel, DatabaseModel]) UpdateOne(
	ctx context.Context, filter map[string]interface{}, data map[string]interface{},
) error {
	if len(data) == 0 {
		return fmt.Errorf("no data provided to update")
	}

	setParts := []string{}
	args := []interface{}{}
	i := 1

	// Build SET clause.
	for col, val := range data {
		setParts = append(setParts, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}

	whereParts := []string{}
	for col, val := range filter {
		whereParts = append(whereParts, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}

	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s",
		up.table,
		strings.Join(setParts, ", "),
		strings.Join(whereParts, " AND "),
	)

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := up.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("UpdateOne error: %w", err)
	}
	return nil
}

// UpdateOneByID is a helper that updates one row using an "id" column.
func (up *UpdaterPostgresImpl[DomainModel, DatabaseModel]) UpdateOneByID(
	ctx context.Context, id interface{}, data map[string]interface{},
) error {
	filter := map[string]interface{}{"id": id}
	return up.UpdateOne(ctx, filter, data)
}
