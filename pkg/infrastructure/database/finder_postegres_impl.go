package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"auth-service/pkg/errors"
	"auth-service/pkg/helper/factory"
	"auth-service/pkg/infrastructure/log"

	"github.com/georgysavva/scany/pgxscan"
	"github.com/jackc/pgx/v4/pgxpool"
)

// Finder defines an abstract interface for finding a record.
type Finder[DomainModel any] interface {
	// FindOne returns a single DomainModel from the given table that matches the filter.
	FindOne(ctx context.Context, data map[string]any) (*DomainModel, error)
	FindOneByID(ctx context.Context, id string) (*DomainModel, error)
	FindMany(ctx context.Context, filter map[string]any) ([]DomainModel, error)
	FindManyPaginated(ctx context.Context, lastID string, sort, limit uint8) ([]DomainModel, error)
	FindOneWithJoin(ctx context.Context, query string, args ...any) (*DomainModel, error)
}

var _ Finder[any] = (*FinderPostgresImpl[any, any])(nil)

// FinderPostgresImpl implements Finder.
type FinderPostgresImpl[DomainModel, DatabaseModel any] struct {
	pool    *pgxpool.Pool
	factory factory.Factory[DomainModel, DatabaseModel]
	log     log.Logger
	table   string
}

// NewPostgresFinder creates a new FinderPostgresImpl.
func NewPostgresFinder[DomainModel, DatabaseModel any](
	pool *pgxpool.Pool,
	factory factory.Factory[DomainModel, DatabaseModel],
	log log.Logger,
	table string,
) *FinderPostgresImpl[DomainModel, DatabaseModel] {
	return &FinderPostgresImpl[DomainModel, DatabaseModel]{
		pool:    pool,
		factory: factory,
		log:     log,
		table:   table,
	}
}

// FindOne builds a simple SELECT query from filter keys.
func (fpi *FinderPostgresImpl[DomainModel, DatabaseModel]) FindOne(
	ctx context.Context, filter map[string]any,
) (*DomainModel, error) {
	whereParts := []string{}
	args := []any{}
	i := 1
	for col, val := range filter {
		whereParts = append(whereParts, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}
	query := fmt.Sprintf("SELECT * FROM %s WHERE %s LIMIT 1", fpi.table, strings.Join(whereParts, " AND "))
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var result DatabaseModel
	if err := pgxscan.Get(ctx, fpi.pool, &result, query, args...); err != nil {
		return nil, err
	}

	finalResult, mapErr := fpi.factory.ToDomain(result)
	if mapErr != nil {
		return nil, mapErr
	}
	return finalResult, nil
}

// FindOne builds a simple SELECT query from filter keys.
func (fpi *FinderPostgresImpl[DomainModel, DatabaseModel]) FindOneByID(
	ctx context.Context, id string,
) (*DomainModel, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE id=$1 LIMIT 1", fpi.table)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var result DatabaseModel
	if err := pgxscan.Get(ctx, fpi.pool, &result, query, id); err != nil {
		return nil, err
	}

	finalResult, mapErr := fpi.factory.ToDomain(result)
	if mapErr != nil {
		return nil, mapErr
	}
	return finalResult, nil
}

// FindMany returns a slice of DomainModel that match the given filter.
// If filter is empty, it returns all records from the table.
func (fpi *FinderPostgresImpl[DomainModel, DatabaseModel]) FindMany(
	ctx context.Context, filter map[string]any,
) ([]DomainModel, error) {
	whereParts := []string{}
	args := []any{}
	i := 1
	// Build WHERE clause dynamically if filters are provided.
	for col, val := range filter {
		whereParts = append(whereParts, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}

	var query string
	if len(whereParts) > 0 {
		query = fmt.Sprintf("SELECT * FROM %s WHERE %s", fpi.table, strings.Join(whereParts, " AND "))
	} else {
		query = fmt.Sprintf("SELECT * FROM %s", fpi.table)
	}

	// Set a context with timeout.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Query the database and scan results into a slice of DatabaseModel.
	var dbModels []DatabaseModel
	if err := pgxscan.Select(ctx, fpi.pool, &dbModels, query, args...); err != nil {
		return nil, err
	}

	// Convert each DatabaseModel to the DomainModel.
	domainModels := make([]DomainModel, 0, len(dbModels))
	for _, dbModel := range dbModels {
		domainModel, err := fpi.factory.ToDomain(dbModel)
		if err != nil {
			return nil, err
		}
		// Assuming ToDomain returns a pointer. Dereference it.
		domainModels = append(domainModels, *domainModel)
	}
	return domainModels, nil
}

// FindManyPaginated returns a slice of DomainModel using keyset pagination
// by comparing the "id" column with a provided lastID. It orders results in ASC order.
func (fpi *FinderPostgresImpl[DomainModel, DatabaseModel]) FindManyPaginated(
	ctx context.Context, lastID string, sort, limit uint8,
) ([]DomainModel, error) {
	var query string
	var args []any
	var sortString string
	switch sort {
	case 1:
		sortString = "ASC"
	case 2:
		sortString = "DESC"
	default:
		return nil, errors.NewInvalidArgumentError(errors.New("Invalid Sort value"))
	}

	if lastID != "" {
		// When lastID is provided, fetch rows with an id greater than lastID.
		query = fmt.Sprintf("SELECT * FROM %s WHERE id > $1 ORDER BY id %s LIMIT $2", fpi.table, sortString)
		args = []any{lastID, limit}
	} else {
		// When no lastID is provided, fetch the first page.
		query = fmt.Sprintf("SELECT * FROM %s ORDER BY id %s LIMIT $1", fpi.table, sortString)
		args = []any{limit}
	}

	// Set a timeout for query execution.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Query the database into a slice of DatabaseModel.
	var dbModels []DatabaseModel
	if err := pgxscan.Select(ctx, fpi.pool, &dbModels, query, args...); err != nil {
		return nil, err
	}

	// Convert each DatabaseModel to the DomainModel.
	domainModels := make([]DomainModel, 0, len(dbModels))
	for i := 0; i < len(dbModels); i++ {
		domainModel, err := fpi.factory.ToDomain(dbModels[i])
		fpi.log.DebugWithFields("FinderManyPaginated method", log.Fields{
			"dbModel":     dbModels[i],
			"domainModel": *domainModel,
		})
		if err != nil {
			return nil, err
		}
		// Assuming ToDomain returns a pointer; dereference it.
		domainModels = append(domainModels, *domainModel)
	}
	fpi.log.DebugWithFields("Final Result of FinderManyPagination", log.Fields{
		"Result": domainModels,
	})
	return domainModels, nil
}

func (fpi *FinderPostgresImpl[DomainModel, DatabaseModel]) FindOneWithJoin(
	ctx context.Context, query string, args ...any,
) (*DomainModel, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var result DatabaseModel
	if err := pgxscan.Get(ctx, fpi.pool, &result, query, args...); err != nil {
		return nil, err
	}

	finalResult, mapErr := fpi.factory.ToDomain(result)
	if mapErr != nil {
		return nil, mapErr
	}
	return finalResult, nil
}
