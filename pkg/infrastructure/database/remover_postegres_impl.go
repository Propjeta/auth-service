package database

import (
	"auth-service/pkg/infrastructure/log"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

// Remover defines an interface for delete operations.
type Remover interface {
	// DeleteOne deletes one row from the table matching the filter.
	DeleteOne(ctx context.Context, filter map[string]interface{}) (int64, error)
	// DeleteOneByID deletes one row by id.
	DeleteOneByID(ctx context.Context, id interface{}) (int64, error)
}

var _ Remover = (*RemoverPostgresImpl)(nil)

// RemoverPostgresImpl implements Remover.
type RemoverPostgresImpl struct {
	pool  *pgxpool.Pool
	log   log.Logger
	table string
}

// NewPostgresRemover creates a new remover.
func NewPostgresRemover(
	pool *pgxpool.Pool,
	log log.Logger,
	table string,
) *RemoverPostgresImpl {
	return &RemoverPostgresImpl{
		pool:  pool,
		log:   log,
		table: table,
	}
}

// DeleteOne builds a DELETE query.
func (rp *RemoverPostgresImpl) DeleteOne(
	ctx context.Context, filter map[string]interface{},
) (int64, error) {
	whereParts := []string{}
	args := []any{}
	i := 1
	for col, val := range filter {
		whereParts = append(whereParts, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}
	query := fmt.Sprintf("DELETE FROM %s WHERE %s", rp.table, strings.Join(whereParts, " AND "))
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	ct, err := rp.pool.Exec(ctx, query, args...)
	if err != nil {
		rp.log.Error("Error when deleting record")
		return 0, err
	}
	return ct.RowsAffected(), nil
}

// DeleteOneByID deletes by a given "id" column.
func (rp *RemoverPostgresImpl) DeleteOneByID(
	ctx context.Context, id interface{},
) (int64, error) {
	return rp.DeleteOne(ctx, map[string]interface{}{"id": id})
}
