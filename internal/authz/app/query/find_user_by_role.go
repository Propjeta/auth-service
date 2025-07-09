package query

import (
	"context"

	"auth-service/internal/authz/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
)

// GetUserByRoleQuery : This is used to retrieve the user auth.
type GetUserByRoleQuery struct {
	ID string `validate:"required"`
}

// GetUserByRoleHandler is a CQRS endpoint that handles a command to retrieve a user's profile.
// The handler retrieves the user model from the database and returns it to the caller.
type GetUserByRoleHandler decorator.QueryHandler[GetUserByRoleQuery, []user.User]

type GetUserByRoleHandlerImpl struct {
	repository user.Repository
	logger     log.Logger
	validator  *validator.Validate
}

// NewGetUserByRoleHandler creates a new instance of GetUserByRoleHandler,
// applying decorators for logging and validation.
func NewGetUserByRoleHandler(
	userRepo user.Repository,
	validator *validator.Validate,
	logger log.Logger,
) GetUserByRoleHandler {
	if userRepo == nil {
		panic("nil user repository")
	}
	return decorator.ApplyQueryDecorators(
		GetUserByRoleHandlerImpl{
			repository: userRepo,
			validator:  validator,
			logger:     logger,
		},
		logger,
		validator,
	)
}

// Handler method takes a context and returns an user model and an error.
func (guh GetUserByRoleHandlerImpl) Handle(c context.Context, cmd GetUserByRoleQuery,
) ([]user.User, error) {
	user, err := guh.repository.FindByRole(c, cmd.ID)
	if err != nil {
		return nil, errors.NewHandlerError(
			err,
			codes.Aborted,
		)
	}
	return user, nil
}
