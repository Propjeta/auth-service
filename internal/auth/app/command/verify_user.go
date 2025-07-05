package command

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

type VerifyUserCommand struct {
	Token string `json:"token" validate:"required"`
}

type VerifyUserHandler decorator.CommandHandler[VerifyUserCommand]

type VerifyUserHandlerImpl struct {
	repository user.Repository
	validator  *validator.Validate
	log        log.Logger
	jwt        jwt.Manager[jwt.AuthClaims]
}

func NewVerifyUserHandler(
	repository user.Repository,
	validator *validator.Validate,
	log log.Logger,
	jwt jwt.Manager[jwt.AuthClaims],
) VerifyUserHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators(
		&VerifyUserHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
			jwt:        jwt,
		},
		log,
		validator,
	)
}

func (vuh *VerifyUserHandlerImpl) Handle(
	c context.Context, cmd VerifyUserCommand,
) error {
	jwtClaims, err := vuh.jwt.Verify(cmd.Token)
	if err != nil {
		return errors.NewHandlerError(
			err,
			codes.InvalidArgument,
		)
	}
	if err := vuh.repository.Verify(c, jwtClaims.ID); err != nil {
		return err
	}
	return nil
}
