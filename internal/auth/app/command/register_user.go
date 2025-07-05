package command

import (
	"auth-service/internal/auth/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
)

type RegisterUserCommand struct {
	UserID   string `json:"user_id" validate:"required,uuid"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"new_password" validate:"required,min=8"`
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
			ID:       cmd.UserID,
			Email:    cmd.Email,
			Password: cmd.Password,
		},
	); err != nil {
		return err
	}
	return nil
}
