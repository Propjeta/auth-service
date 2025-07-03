package query

import (
	"auth-service/internal/auth/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/infrastructure/log"
	"auth-service/pkg/jwt"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
)

// LoginCommand : This is used to login a user.
type LoginRefreshCommand struct {
	RefreshToken string `validate:"required"`
}

// LoginHandler is a CQRS endpoint that handles a command to login a user.
// The handler retrieves the user model from the database and returns it to the caller.
type LoginRefreshHandler decorator.QueryHandler[LoginRefreshCommand, *LoginRefreshResponse]

type LoginRefreshHandlerImpl struct {
	repository user.Repository
	logger     log.Logger
	validator  *validator.Validate
	jwt        jwt.Manager[jwt.AuthClaims]
}

// NewLoginHandler creates a new instance of LoginHandler,
// applying decorators for logging and validation.
func NewLoginRefreshHandler(
	userRepo user.Repository,
	logger log.Logger,
	validator *validator.Validate,
	jwt jwt.Manager[jwt.AuthClaims],
) LoginRefreshHandler {
	if userRepo == nil {
		panic("nil user repository")
	}
	return decorator.ApplyQueryDecorators(
		LoginRefreshHandlerImpl{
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
func (lh LoginRefreshHandlerImpl) Handle(c context.Context, cmd LoginRefreshCommand,
) (*LoginRefreshResponse, error) {
	refreshjwt, err := lh.jwt.Verify(cmd.RefreshToken)
	if err != nil {
		return nil, errors.NewHandlerError(
			err,
			codes.Unauthenticated,
		)
	}
	isBlackListed, checkBlackListErr := lh.jwt.CheckBlacklist(c, refreshjwt.UUID)
	if checkBlackListErr != nil {
		return nil, errors.NewHandlerError(
			checkBlackListErr,
			codes.Internal,
		)
	}
	if isBlackListed {
		return nil, errors.NewHandlerError(
			errors.ErrTokenBlacklisted,
			codes.Unauthenticated,
		)
	}
	if refreshjwt.Exp < time.Now().Unix() {
		return nil, errors.NewHandlerError(
			errors.ErrTokenExpired,
			codes.Unauthenticated,
		)
	}
	user, err := lh.repository.GetByEmail(c, refreshjwt.ID)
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
	expire := time.Until(time.Unix(refreshjwt.Exp, 0))
	blackListErr := lh.jwt.BlackList(refreshjwt.UUID, expire)
	if blackListErr != nil {
		return nil, errors.NewHandlerError(
			blackListErr,
			codes.Internal,
		)
	}

	sessionToken, refreshToken, tokenErr := user.CreateLogin(lh.jwt)
	if tokenErr != nil {
		return nil, errors.NewHandlerError(
			tokenErr,
			codes.Internal,
		)
	}
	return &LoginRefreshResponse{
		SessionToken: sessionToken,
		RefreshToken: refreshToken,
	}, nil
}

type LoginRefreshResponse struct {
	SessionToken string
	RefreshToken string
}
