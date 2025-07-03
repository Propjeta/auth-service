package query

import (
	"context"

	"auth-service/internal/auth/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
)

// GetUserQuery : This is used to retrieve the user auth.
type GetUserQuery struct {
	ID string `validate:"required"`
}

// GetUserHandler is a CQRS endpoint that handles a command to retrieve a user's profile.
// The handler retrieves the user model from the database and returns it to the caller.
type GetUserHandler decorator.QueryHandler[GetUserQuery, *user.User]

type GetUserHandlerImpl struct {
	repository user.Repository
	logger     log.Logger
	validator  *validator.Validate
}

// NewGetUserHandler creates a new instance of GetUserHandler,
// applying decorators for logging and validation.
func NewGetUserHandler(
	userRepo user.Repository,
	logger log.Logger,
	validator *validator.Validate,
) GetUserHandler {
	if userRepo == nil {
		panic("nil user repository")
	}
	return decorator.ApplyQueryDecorators(
		GetUserHandlerImpl{
			repository: userRepo,
			validator:  validator,
		},
		logger,
		validator,
	)
}

// Handler method takes a context and returns an user model and an error.
func (guh GetUserHandlerImpl) Handle(c context.Context, cmd GetUserQuery,
) (*user.User, error) {
	user, err := guh.repository.Get(c, cmd.ID)
	if err != nil {
		return nil, errors.NewHandlerError(
			err,
			codes.Aborted,
		)
	}
	return user, nil
}
