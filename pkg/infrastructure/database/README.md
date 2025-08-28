# Database Infrastructure Package

This package provides Postgres implementations for database operations in the auth-service application. It offers connectors, session management, CRUD implementations, type conversion helpers, and composite operations for complex workflows.

## Package Structure

- connector_postgres_impl.go: establishes and manages the database connection.
- composite_postgres_impl.go: combines multiple operations into transactional workflows.
- finder_postgres_impl.go: implements data retrieval (SELECT) operations.
- inserter_postgres_impl.go: implements data insertion (INSERT) operations.
- updater_postgres_impl.go: implements data update (UPDATE) operations.
- remover_postgres_impl.go: implements data deletion (DELETE) operations.
- session_postgres_impl.go: manages DB sessions and transactions.
- mapper_helper.go: maps database rows to domain models.
- type_conversion.go: handles conversion between Go types and Postgres types.
- README.md: this documentation file.

## Getting Started

### Installation

Ensure you have Go installed and a Postgres database running. Import the package in your Go module:

```go
import "github.com/your-org/auth-service/pkg/infrastructure/database"
```

### Configuration

Configure the database connection using environment variables:

- `DB_HOST`
- `DB_PORT`
- `DB_USER`
- `DB_PASSWORD`
- `DB_NAME`
- `DB_SSLMODE`

Example:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=secret
export DB_NAME=authdb
export DB_SSLMODE=disable
```

### Usage

```go
conn, err := database.NewPostgresConnector()
if err != nil {
    log.Fatal(err)
}
session := database.NewSession(conn)
defer session.Close()

inserter := database.NewInserter(session)
userID, err := inserter.InsertUser(ctx, user)
```

## Composite Operations

The composite implementation provides higher-level workflows:

```go
composite := database.NewComposite(session)
if err := composite.CreateUserWithProfile(ctx, user, profile); err != nil {
    // handle error
}
```

## Contributing

Contributions are welcome. Please open issues or submit pull requests.

## License

Licensed under the MIT License.
