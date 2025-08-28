# Query Layer

This package contains the query handlers for the Auth bounded context. It provides read-only operations to fetch data.

## Handlers

- **get_user_by_email.go**: Retrieves a single user by Email.
- **get_user.go**: Retrieves a single user by ID.
- **login.go**: Logs a user in and generates and retrieves a refresh and session token.
- **login_refresh.go**: Generates a session token by providing the refresh token.

## Test Suites

Each handler has a corresponding test file to ensure correct behavior:

- `get_user_test.go`
- `get_user_by_email_test.go`
- `login_test.go`
- `login_refresh_test.go`
- `x_query_test.go`: Initializes and runs all query tests.

## Usage

To run the query tests:

```bash
cd internal/auth/app/query
go test -v
```

## Adding a New Query Handler

1. Create a new `<your_query>.go` that implements the appropriate `Query` interface.
2. Write a corresponding test `<your_query>_test.go` in this directory.
3. Add the handler into the application wiring in `internal/properties/service/application.go` if needed.
4. Run `go test -tags=cse -v` to verify.