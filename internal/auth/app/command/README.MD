# Command Layer

This package contains the command handlers for the Auth bounded context. It provides write operations to create, update, and delete domain entities (User).

## Handlers

- **register_user.go**: Handles creation of a new user.
- **delete_user.go**: Handles deletion of an existing user.
- **delete_user_with_password.go**: Handles deletion of an existing user with password verification.
- **reset_password.go**: Handles password update of an existing user.
- **verify_user.go**: Handles the verification of a user.
- **logout.go**: Handles logging a user out and blacklisting their refresh token.

## Test Suites

Each handler has a corresponding test file to ensure correct behavior:

- `register_user_test.go`
- `delete_user_test.go`
- `update_owner_test.go`
- `update_property_test.go`
- `delete_owner_test.go`
- `delete_property_test.go`
- `x_command_test.go`: Initializes and runs all command tests.

## Usage

To run the command tests:

```bash
cd internal/auth/app/command
go test -v
```

## Adding a New Command Handler

1. Create a new `<your_command>.go` that implements the appropriate `Command` interface.
2. Write a corresponding test `<your_command>_test.go` in this directory.
3. Register the new command in the application wiring in `internal/auth/service/application.go` if appropriate.
4. Run `go test -v` to verify.
