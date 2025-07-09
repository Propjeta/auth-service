package command

import (
	"auth-service/internal/authz/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
)

type DeleteUserCommand struct {
	UserID string `json:"user_id" validate:"required,uuid"`
}

type DeleteUserHandler decorator.CommandHandler[DeleteUserCommand]

type DeleteUserHandlerImpl struct {
	repository user.Repository
	validator  *validator.Validate
	log        log.Logger
}

func NewDeleteUserHandler(
	repository user.Repository,
	validator *validator.Validate,
	log log.Logger,
) DeleteUserHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators(
		&DeleteUserHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
		},
		log,
		validator,
	)
}

func (rph *DeleteUserHandlerImpl) Handle(
	c context.Context, cmd DeleteUserCommand,
) error {
	if err := rph.repository.Delete(
		c,
		cmd.UserID,
	); err != nil {
		return err
	}
	return nil
}
