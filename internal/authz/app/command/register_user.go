package command

import (
	"auth-service/internal/authz/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
)

type RegisterUserCommand struct {
	UserID string `json:"user_id" validate:"required,uuid"`
	RoleID string `json:"email" validate:"required"`
}

type RegisterUserHandler decorator.CommandHandler[RegisterUserCommand]

type RegisterUserHandlerImpl struct {
	repository user.Repository
	validator  *validator.Validate
	log        log.Logger
}

func NewRegisterUserHandler(
	repository user.Repository,
	validator *validator.Validate,
	log log.Logger,
) RegisterUserHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators(
		&RegisterUserHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
		},
		log,
		validator,
	)
}

func (rph *RegisterUserHandlerImpl) Handle(
	c context.Context, cmd RegisterUserCommand,
) error {
	if _, err := rph.repository.Register(
		c,
		user.NewUserParams{
			UserID: cmd.UserID,
			RoleID: cmd.RoleID,
		},
	); err != nil {
		return err
	}
	return nil
}
