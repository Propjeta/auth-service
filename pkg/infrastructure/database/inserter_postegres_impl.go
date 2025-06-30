package database

import (
	"auth-service/pkg/errors"
	"auth-service/pkg/helper/factory"
	"auth-service/pkg/infrastructure/log"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

// Inserter defines an abstract interface for inserting a domain model.
type Inserter[DomainModel any] interface {
	// InsertOne inserts data into the given table.
	InsertOne(ctx context.Context, data DomainModel) (string, error)
}

var _ Inserter[any] = (*InserterPostgresImpl[any, any])(nil)

// InserterPostgresImpl implements Inserter using pgx.
type InserterPostgresImpl[DatabaseModel, DomainModel any] struct {
	pool    *pgxpool.Pool
	factory factory.Factory[DomainModel, DatabaseModel]
	log     log.Logger
	table   string
}

// NewPostgresInserter creates an instance of InserterPostgresImpl.
func NewPostgresInserter[DatabaseModel, DomainModel any](
	pool *pgxpool.Pool,
	factory factory.Factory[DomainModel, DatabaseModel],
	log log.Logger,
	table string,
) *InserterPostgresImpl[DatabaseModel, DomainModel] {
	return &InserterPostgresImpl[DatabaseModel, DomainModel]{
		pool:    pool,
		factory: factory,
		log:     log,
		table:   table,
	}
}

// InsertOne builds a dynamic INSERT statement with returning "id". Note: this is a simple implementation.
func (ipi *InserterPostgresImpl[DatabaseModel, DomainModel]) InsertOne(
	ctx context.Context, data DomainModel,
) (string, error) {
	dbModel, err := ipi.factory.ToDatabase(data)
	if err != nil {
		ipi.log.Error("Failed To Map Domain Model to Database Model")
		return "", errors.NewInternalError(err)
	}
	mapData := StructToMap(dbModel)
	columns := []string{}
	placeholders := []string{}
	args := []interface{}{}
	i := 1
	for col, val := range mapData {
		columns = append(columns, col)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		args = append(args, val)
		i++
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) RETURNING id",
		ipi.table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	// Use a short timeout for the query.
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var id string
	queryErr := ipi.pool.QueryRow(ctx, query, args...).Scan(&id)
	if queryErr != nil {
		return "", queryErr
	}
	return id, nil
}
