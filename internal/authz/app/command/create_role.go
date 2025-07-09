package command

import (
	"auth-service/internal/authz/domain/role"
	"auth-service/pkg/decorator"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
)

type CreateRoleCommand struct {
	ID          string   `json:"role_id" validate:"required,uuid"`
	Name        string   `json:"name" validate:"required"`
	Permissions []string `json:"permissions" validate:"required"`
}

type CreateRoleHandler decorator.CommandHandler[CreateRoleCommand]

type CreateRoleHandlerImpl struct {
	repository role.Repository
	validator  *validator.Validate
	log        log.Logger
}

func NewCreateRoleHandler(
	repository role.Repository,
	validator *validator.Validate,
	log log.Logger,
) CreateRoleHandler {
	if repository == nil {
		panic("repository cannot be nil")
	}
	return decorator.ApplyCommandDecorators(
		&CreateRoleHandlerImpl{
			repository: repository,
			validator:  validator,
			log:        log,
		},
		log,
		validator,
	)
}

func (rph *CreateRoleHandlerImpl) Handle(
	c context.Context, cmd CreateRoleCommand,
) error {
	if _, err := rph.repository.Create(
		c,
		role.NewRoleParams{
			ID:          cmd.ID,
			Name:        cmd.Name,
			Permissions: cmd.Permissions,
		},
	); err != nil {
		return err
	}
	return nil
}
