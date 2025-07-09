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

// GetUserByIDQuery : This is used to retrieve the user auth.
type GetUserByIDQuery struct {
	ID string `validate:"required"`
}

// GetUserByIDHandler is a CQRS endpoint that handles a command to retrieve a user's profile.
// The handler retrieves the user model from the database and returns it to the caller.
type GetUserByIDHandler decorator.QueryHandler[GetUserByIDQuery, *user.User]

type GetUserByIDHandlerImpl struct {
	repository user.Repository
	logger     log.Logger
	validator  *validator.Validate
}

// NewGetUserByIDHandler creates a new instance of GetUserByIDHandler,
// applying decorators for logging and validation.
func NewGetUserByIDHandler(
	userRepo user.Repository,
	validator *validator.Validate,
	logger log.Logger,
) GetUserByIDHandler {
	if userRepo == nil {
		panic("nil user repository")
	}
	return decorator.ApplyQueryDecorators(
		GetUserByIDHandlerImpl{
			repository: userRepo,
			validator:  validator,
			logger:     logger,
		},
		logger,
		validator,
	)
}

// Handler method takes a context and returns an user model and an error.
func (guh GetUserByIDHandlerImpl) Handle(c context.Context, cmd GetUserByIDQuery,
) (*user.User, error) {
	user, err := guh.repository.FindByID(c, cmd.ID)
	if err != nil {
		return nil, errors.NewHandlerError(
			err,
			codes.Aborted,
		)
	}
	return user, nil
}
