# auth-service

A Go-based microservice providing authentication and authorization for applications using PostgreSQL for storage and JWT for token management.

## Features

- User registration and login
- JWT access and refresh tokens
- Password hashing with bcrypt
- Middleware for protected routes
- PostgreSQL integration using repository pattern
- Transactional composite operations

## Architecture

The service follows a layered architecture:

- API layer: HTTP handlers and routing
- Service layer: business logic
- Repository layer: database operations (Postgres)
- Infrastructure: DB connector and session management

## Getting Started

### Prerequisites

- Go 1.18+
- PostgreSQL 12+

### Installation

```bash
go get github.com/your-org/auth-service
cd $GOPATH/src/github.com/your-org/auth-service
go mod tidy
```

### Configuration

Set environment variables:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=secret
export DB_NAME=authdb
export DB_SSLMODE=disable
export JWT_SECRET=your_jwt_secret
export SERVER_PORT=8080
```

### Running the Service

```bash
go run cmd/server/main.go
```

## API Usage

### Register User

POST /signup

Request:
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response: 201 Created

### Login

POST /login

Request:
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response: 200 OK
```json
{
  "access_token": "...",
  "refresh_token": "..."
}
```

### Refresh Token

POST /refresh

Request:
```json
{
  "refresh_token": "..."
}
```

Response: 200 OK

### Protected Endpoint Example

GET /profile (requires Authorization: Bearer <access_token>)

## Project Structure

```
auth-service/
├── api
│   └── proto             # Protobuf definitions & generated code
├── cmd
│   ├── auth_server       # Authentication gRPC server entrypoint
│   └── authz_server      # Authorization gRPC server entrypoint
├── internal
│   ├── auth              # Authentication adapters, app, domain, ports
│   ├── authz             # Authorization adapters, app, domain, ports
│   └── transport         # gRPC service implementations
├── pkg
│   ├── configs           # Configuration loaders
│   ├── crypto            # Hashing and signing utilities
│   ├── decorator         # Command/query decorators and logging
│   ├── errors            # Error definitions and utilities
│   ├── helper            # Helpers (date, factory, headers)
│   ├── infrastructure    # DB connector, cache, gRPC interceptors
│   ├── log               # Logging interfaces and implementations
│   ├── jwt               # JWT token management and claims
│   └── permissions       # Permission models and scope services
└── README.md
```

## Running Tests

```bash
go test ./... -v
```

## Contributing

Contributions are welcome! Please open issues and submit pull requests.

## License

This project is licensed under the MIT License.