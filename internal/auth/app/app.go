// Package app is the application layer of the authentication microservice.
// It encapsulates the business logic for processing authentication commands and queries.
// The design follows Clean Architecture principles using DDD Lite and CQRS patterns.
// The Application struct aggregates the available command and query handlers.
package app

// Application is the entry point for the auth microservice application.
// It groups the command and query handlers into separate categories.
type Application struct {
	Commands Commands
	Queries  Queries
}

// Commands holds the command handlers for processing property and owner actions.
type Commands struct {
}

// Queries holds the query handlers for retrieving property and owner information.
type Queries struct {
}
