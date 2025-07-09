package command

import (
	"auth-service/internal/authz/domain/role"
	"auth-service/pkg/decorator"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
)

type DeleteRoleCommand struct {
	RoleID string `json:"role_id" validate:"required,uuid"`
}

type DeleteRoleHandler decorator.CommandHandler[DeleteRoleCommand]

type DeleteRoleHandlerImpl struct {
	repository role.Repository
	validator  *validator.Validate
	log        log.Logger
}

func NewDeleteRoleHandler(
	repository role.Repository,
	validator *validator.Validate,
	log log.Logger,
) DeleteRoleHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators(
		&DeleteRoleHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
		},
		log,
		validator,
	)
}

func (rph *DeleteRoleHandlerImpl) Handle(
	c context.Context, cmd DeleteRoleCommand,
) error {
	if err := rph.repository.Delete(
		c,
		cmd.RoleID,
	); err != nil {
		return err
	}
	return nil
}
