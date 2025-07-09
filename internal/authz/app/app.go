// Package app is the application layer of the property microservice.
// It encapsulates the business logic for processing property and owner commands and queries.
// The design follows Clean Architecture principles using DDD Lite and CQRS patterns.
// The Application struct aggregates the available command and query handlers.
package app

import (
	"auth-service/internal/authz/app/command"
	"auth-service/internal/authz/app/query"
)

// Application is the entry point for the auth microservice application.
// It groups the command and query handlers into separate categories.
type Application struct {
	Commands Commands
	Queries  Queries
}

// Commands holds the command handlers for processing property and owner actions.
type Commands struct {
	CreateRole   command.CreateRoleHandler
	DeleteRole   command.DeleteRoleHandler
	RegisterUser command.RegisterUserHandler
	DeleteUser   command.DeleteUserHandler
}

// Queries holds the query handlers for retrieving property and owner information.
type Queries struct {
	GetRoleByID   query.GetRoleByIDHandler
	GetUserByID   query.GetUserByIDHandler
	GetRoleByName query.GetRoleByNameHandler
	GetUserByRole query.GetUserByRoleHandler
}
