package command

import (
	"auth-service/internal/auth/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
)

type DeleteUserWithPasswordCommand struct {
	UserID   string `validate:"required"`
	Password string `validate:"required"`
}

type DeleteUserWithPasswordHandler decorator.CommandHandler[DeleteUserWithPasswordCommand]

type DeleteUserWithPasswordHandlerImpl struct {
	repository user.Repository
	validator  *validator.Validate
	log        log.Logger
}

func NewDeleteUserWithPasswordHandler(
	repository user.Repository,
	validator *validator.Validate,
	log log.Logger,
) DeleteUserWithPasswordHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators(
		&DeleteUserWithPasswordHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
		},
		log,
		validator,
	)
}

func (rph *DeleteUserWithPasswordHandlerImpl) Handle(
	c context.Context, cmd DeleteUserWithPasswordCommand,
) error {
	user, getUserErr := rph.repository.Get(c, cmd.UserID)
	if getUserErr != nil {
		return getUserErr
	}
	isCorrect, passwordErr := user.IsPasswordCorrect(cmd.Password)
	if passwordErr != nil {
		return passwordErr
	}
	if !isCorrect {
		return errors.NewHandlerError(
			errors.ErrIncorrectPassword,
			codes.InvalidArgument,
		)
	}
	if err := rph.repository.Delete(c, cmd.UserID); err != nil {
		return err
	}
	return nil
}
