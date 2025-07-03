package query

import (
	"auth-service/internal/auth/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/infrastructure/log"
	"auth-service/pkg/jwt"
	"context"

	"github.com/go-playground/validator/v10"
)

// LoginCommand : This is used to login a user.
type LoginCommand struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required"`
}

// LoginHandler is a CQRS endpoint that handles a command to login a user.
// The handler retrieves the user model from the database and returns it to the caller.
type LoginHandler decorator.QueryHandler[LoginCommand, *LoginResponse]

type LoginHandlerImpl struct {
	repository user.Repository
	logger     log.Logger
	validator  *validator.Validate
	jwt        jwt.Manager[jwt.AuthClaims]
}

// NewLoginHandler creates a new instance of LoginHandler,
// applying decorators for logging and validation.
func NewLoginHandler(
	userRepo user.Repository,
	logger log.Logger,
	validator *validator.Validate,
	jwt jwt.Manager[jwt.AuthClaims],
) LoginHandler {
	if userRepo == nil {
		panic("nil user repository")
	}
	return decorator.ApplyQueryDecorators(
		LoginHandlerImpl{
			repository: userRepo,
			logger:     logger,
			validator:  validator,
			jwt:        jwt,
		},
		logger,
		validator,
	)
}

// Handle method takes a context and returns an user model and an error.
func (lh LoginHandlerImpl) Handle(c context.Context, cmd LoginCommand,
) (*LoginResponse, error) {
	user, err := lh.repository.GetByEmail(c, cmd.Email)
	if err != nil {
		return nil, errors.NewHandlerError(
			err,
			codes.NotFound,
		)
	}
	if !user.CanLogin() {
		return nil, errors.NewHandlerError(
			errors.ErrUserCannotLogin,
			codes.PermissionDenied,
		)
	}
	isCorrect, passErr := user.IsPasswordCorrect(cmd.Password)
	if passErr != nil {
		return nil, errors.NewHandlerError(
			passErr,
			codes.Internal,
		)
	}
	if !isCorrect {
		return nil, errors.NewHandlerError(
			errors.ErrIncorrectPassword,
			codes.Unauthenticated,
		)
	}
	sessionToken, refreshToken, tokenErr := user.CreateLogin(lh.jwt)
	if tokenErr != nil {
		return nil, errors.NewHandlerError(
			tokenErr,
			codes.Internal,
		)
	}
	return &LoginResponse{
		SessionToken: sessionToken,
		RefreshToken: refreshToken,
	}, nil
}

type LoginResponse struct {
	SessionToken string
	RefreshToken string
}
