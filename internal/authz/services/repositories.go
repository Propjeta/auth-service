package service

import (
	"auth-service/internal/authz/adapters"
	"auth-service/internal/authz/domain/role"
	"auth-service/internal/authz/domain/user"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/database"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
)

const _DatabaseName = "authentication"

type repositories struct {
	UserRepository user.Repository
	RoleRepository role.Repository
}

func createRepositories(
	l log.Logger,
	config *configs.Config,
	factory factories,
	v *validator.Validate,
) repositories {
	connector, _ := database.NewPostgresConnector(
		config.Database.URI,
	)
	users := createUser(
		l,
		factory,
		v,
		connector,
		config.Database,
	)

	roles := createRole(
		l,
		factory,
		v,
		connector,
		config.Database,
	)
	return repositories{
		UserRepository: adapters.NewPostgresUserRepository(
			l,
			users.FinderInserterUpdaterRemover,
			factory.User,
		),
		RoleRepository: adapters.NewPostgresRoleRepository(
			l,
			roles.FinderInserterUpdaterRemover,
			factory.Role,
		),
	}
}
