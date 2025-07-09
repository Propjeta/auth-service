package service

import (
	"auth-service/internal/authz/domain/role"
	"auth-service/internal/authz/domain/user"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/database"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type factories struct {
	User user.Factory[uuid.UUID]
	Role role.Factory[uuid.UUID]
}

func createFactories(
	_ log.Logger,
	v *validator.Validate,
	_ *configs.Config,
) factories {
	return factories{
		User: user.MustNewFactory(
			v,
			database.NewStringID,
			database.IDToString,
			user.MapModelToUser,
			database.StringToID,
			user.MapUserToModel,
		),
		Role: role.MustNewFactory(
			v,
			database.NewStringID,
			database.IDToString,
			role.MapModelToRole,
			database.StringToID,
			role.MapRoleToModel,
		),
	}
}
