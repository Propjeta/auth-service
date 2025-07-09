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

// GetRoleByIDQuery : This is used to retrieve the role authz.
type GetRoleByIDQuery struct {
	ID string `validate:"required"`
}

// GetRoleByIDHandler is a CQRS endpoint that handles a command to retrieve a role's profile.
// The handler retrieves the role model from the database and returns it to the caller.
type GetRoleByIDHandler decorator.QueryHandler[GetRoleByIDQuery, *role.Role]

type GetRoleByIDHandlerImpl struct {
	repository role.Repository
	logger     log.Logger
	validator  *validator.Validate
}

// NewGetRoleByIDHandler creates a new instance of GetRoleByIDHandler,
// applying decorators for logging and validation.
func NewGetRoleByIDHandler(
	roleRepo role.Repository,
	validator *validator.Validate,
	logger log.Logger,
) GetRoleByIDHandler {
	if roleRepo == nil {
		panic("nil role repository")
	}
	return decorator.ApplyQueryDecorators(
		GetRoleByIDHandlerImpl{
			repository: roleRepo,
			validator:  validator,
			logger:     logger,
		},
		logger,
		validator,
	)
}

// Handler method takes a context and returns an role model and an error.
func (guh GetRoleByIDHandlerImpl) Handle(c context.Context, cmd GetRoleByIDQuery,
) (*role.Role, error) {
	role, err := guh.repository.FindByID(c, cmd.ID)
	if err != nil {
		return nil, errors.NewHandlerError(
			err,
			codes.Aborted,
		)
	}
	return role, nil
}
