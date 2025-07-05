package command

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

type LogoutCommand struct {
	UserID       string `json:"user_id" validate:"required,uuid"`
	SessionToken string `json:"session_token" validate:"required"`
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LogoutHandler decorator.CommandHandler[LogoutCommand]

type LogoutHandlerImpl struct {
	repository user.Repository
	validator  *validator.Validate
	log        log.Logger
	jwt        jwt.Manager[jwt.AuthClaims]
}

func NewLogoutHandler(
	repository user.Repository,
	validator *validator.Validate,
	log log.Logger,
	jwt jwt.Manager[jwt.AuthClaims],
) LogoutHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators[LogoutCommand](
		&LogoutHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
			jwt:        jwt,
		},
		log,
		validator,
	)
}

func (lh *LogoutHandlerImpl) Handle(
	c context.Context, cmd LogoutCommand,
) error {
	refreshToken, refreshErr := lh.jwt.Verify(cmd.RefreshToken)
	if refreshErr != nil {
		return errors.NewHandlerError(
			refreshErr,
			codes.InvalidArgument,
		)
	}

	sessionToken, sessionErr := lh.jwt.Verify(cmd.SessionToken)
	if sessionErr != nil {
		return errors.NewHandlerError(
			sessionErr,
			codes.InvalidArgument,
		)
	}
	if !(sessionToken.ID == cmd.UserID &&
		refreshToken.ID == cmd.UserID) {
		return errors.NewHandlerError(
			errors.ErrTokenInvalid,
			codes.InvalidArgument,
		)
	}

	expire := time.Until(time.Unix(refreshToken.Exp, 0))
	blackListErr := lh.jwt.BlackList(refreshToken.UUID, expire)
	if blackListErr != nil {
		return errors.NewHandlerError(
			blackListErr,
			codes.Internal,
		)
	}

	expire = time.Until(time.Unix(sessionToken.Exp, 0))
	blackListErr = lh.jwt.BlackList(sessionToken.UUID, expire)
	if blackListErr != nil {
		return errors.NewHandlerError(
			blackListErr,
			codes.Internal,
		)
	}
	return nil
}
