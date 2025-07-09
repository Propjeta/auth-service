package query

import (
	"context"

	"auth-service/internal/authz/domain/role"
	"auth-service/pkg/decorator"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
)

// GetRoleByNameQuery : This is used to retrieve the role authz.
type GetRoleByNameQuery struct {
	Name string `validate:"required"`
}

// GetRoleByNameHandler is a CQRS endpoint that handles a command to retrieve a role's profile.
// The handler retrieves the role model from the database and returns it to the caller.
type GetRoleByNameHandler decorator.QueryHandler[GetRoleByNameQuery, *role.Role]

type GetRoleByNameHandlerImpl struct {
	repository role.Repository
	logger     log.Logger
	validator  *validator.Validate
}

// NewGetRoleByNameHandler creates a new instance of GetRoleByNameHandler,
// applying decorators for logging and validation.
func NewGetRoleByNameHandler(
	roleRepo role.Repository,
	validator *validator.Validate,
	logger log.Logger,
) GetRoleByNameHandler {
	if roleRepo == nil {
		panic("nil role repository")
	}
	return decorator.ApplyQueryDecorators(
		GetRoleByNameHandlerImpl{
			repository: roleRepo,
			validator:  validator,
			logger:     logger,
		},
		logger,
		validator,
	)
}

// Handler method takes a context and returns an role model and an error.
func (guh GetRoleByNameHandlerImpl) Handle(c context.Context, cmd GetRoleByNameQuery,
) (*role.Role, error) {
	role, err := guh.repository.FindByName(c, cmd.Name)
	if err != nil {
		return nil, errors.NewHandlerError(
			err,
			codes.Aborted,
		)
	}
	return role, nil
}
