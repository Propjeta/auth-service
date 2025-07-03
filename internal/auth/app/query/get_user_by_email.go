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

// GetUserByEmailQuery : This is used to retrieve the user profile.
type GetUserByEmailQuery struct {
	Email string `validate:"required"`
}

// GetUserByEmailHandler is a CQRS endpoint that handles a command to retrieve a user's profile.
// The handler retrieves the user model from the database and returns it to the caller.
type GetUserByEmailHandler decorator.QueryHandler[GetUserByEmailQuery, *user.User]

type GetUserByEmailHandlerImpl struct {
	repository user.Repository
	logger     log.Logger
	validator  *validator.Validate
}

// NewGetUserByEmailHandler creates a new instance of GetUserByEmailHandler,
// applying decorators for logging and validation.
func NewGetUserByEmailHandler(
	userRepo user.Repository,
	logger log.Logger,
	validator *validator.Validate,
) GetUserByEmailHandler {
	if userRepo == nil {
		panic("nil user repository")
	}
	return decorator.ApplyQueryDecorators(
		GetUserByEmailHandlerImpl{
			repository: userRepo,
			validator:  validator,
		},
		logger,
		validator,
	)
}

// Handler method takes a context and returns an user model and an error.
func (guh GetUserByEmailHandlerImpl) Handle(c context.Context, cmd GetUserByEmailQuery,
) (*user.User, error) {
	user, err := guh.repository.GetByEmail(c, cmd.Email)
	if err != nil {
		return nil, errors.NewHandlerError(
			err,
			codes.Aborted,
		)
	}
	return user, nil
}
