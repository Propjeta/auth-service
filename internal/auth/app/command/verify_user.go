package command

import (
	"auth-service/internal/auth/domain/user"
	"auth-service/pkg/decorator"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
)

type VerifyUserHandler decorator.CommandHandler[string]

type VerifyUserHandlerImpl struct {
	repository user.Repository
	validator  *validator.Validate
	log        log.Logger
}

func NewVerifyUserHandler(
	repository user.Repository,
	validator *validator.Validate,
	log log.Logger,
) VerifyUserHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators[string](
		&VerifyUserHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
		},
		log,
		validator,
	)
}

func (rph *VerifyUserHandlerImpl) Handle(
	c context.Context, id string,
) error {
	if err := rph.repository.Verify(c, id); err != nil {
		return err
	}
	return nil
}
