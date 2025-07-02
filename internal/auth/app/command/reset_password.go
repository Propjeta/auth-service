package command

import (
	"auth-service/internal/auth/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
)

type ResetPasswordCommand struct {
	UserID      string `json:"user_id"`
	NewPassword string `json:"new_password"`
}

type ResetPasswordHandler decorator.CommandHandler[ResetPasswordCommand]

type ResetPasswordHandlerImpl struct {
	repository user.Repository
	validator  *validator.Validate
	log        log.Logger
}

func NewResetPasswordHandler(
	repository user.Repository,
	validator *validator.Validate,
	log log.Logger,
) ResetPasswordHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators[ResetPasswordCommand](
		&ResetPasswordHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
		},
		log,
		validator,
	)
}

func (rph *ResetPasswordHandlerImpl) Handle(
	c context.Context, cmd ResetPasswordCommand,
) error {
	if err := rph.repository.ResetPassword(c, cmd.UserID, cmd.NewPassword); err != nil {
		return err
	}
	return nil
}
