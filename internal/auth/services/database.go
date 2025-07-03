package service

import (
	"auth-service/internal/auth/domain/user"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/database"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v4/pgxpool"
)

const (
	_USER = "auth_users"
)

type User struct {
	FinderInserterUpdaterRemover database.FinderInserterUpdaterRemoverPostgresImpl[user.User]
}

func createUser(
	l log.Logger,
	factory factories,
	v *validator.Validate,
	connector *pgxpool.Pool,
	config configs.DatabaseStruct,
) User {
	userFinder := database.NewPostgresFinder(
		connector,
		factory.User,
		l,
		_USER,
	)

	userInserter := database.NewPostgresInserter(
		connector,
		factory.User,
		l,
		_USER,
	)

	userRemover := database.NewPostgresRemover(
		connector,
		l,
		_USER,
	)

	userUpdater := database.NewPostgresUpdater(
		connector,
		l,
		factory.User,
		_USER,
	)

	userFinderInserterUpdaterRemover := database.NewFinderInserterUpdaterRemover(
		userFinder,
		userInserter,
		userUpdater,
		userRemover,
	)

	return User{
		FinderInserterUpdaterRemover: userFinderInserterUpdaterRemover,
	}
}
