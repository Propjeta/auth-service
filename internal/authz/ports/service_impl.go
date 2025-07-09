package ports

import (
	"auth-service/internal/authz/app"
	"auth-service/internal/authz/app/command"
	"auth-service/internal/authz/app/query"
	"auth-service/internal/authz/domain/role"
	"auth-service/internal/authz/domain/user"
	service "auth-service/internal/authz/services"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/log"
	"context"
)

type ServiceImpl struct {
	App app.Application
	Log log.Logger
}

func NewService(
	configs configs.Config,
	log log.Logger,
) *ServiceImpl {
	return &ServiceImpl{
		App: service.NewApplication(
			configs,
		),
		Log: log,
	}
}
func (s *ServiceImpl) RegisterUser(
	ctx context.Context,
	id string,
	roleID string,
) error {
	return s.App.Commands.RegisterUser.Handle(
		ctx,
		command.RegisterUserCommand{
			UserID: id,
			RoleID: roleID,
		},
	)
}

func (s *ServiceImpl) CreateRole(
	ctx context.Context,
	id string,
	name string,
	permissions []string,
) error {
	return s.App.Commands.CreateRole.Handle(
		ctx,
		command.CreateRoleCommand{
			ID:          id,
			Name:        name,
			Permissions: permissions,
		},
	)
}

func (s *ServiceImpl) DeleteUser(
	ctx context.Context,
	userID string,
) error {
	return s.App.Commands.DeleteUser.Handle(
		ctx,
		command.DeleteUserCommand{
			UserID: userID,
		},
	)
}

func (s *ServiceImpl) DeleteRole(
	ctx context.Context,
	roleID string,
) error {
	return s.App.Commands.DeleteRole.Handle(
		ctx,
		command.DeleteRoleCommand{
			RoleID: roleID,
		},
	)
}

func (s *ServiceImpl) GetUserByID(
	ctx context.Context,
	userID string,
) (*user.User, error) {
	return s.App.Queries.GetUserByID.Handle(
		ctx,
		query.GetUserByIDQuery{
			ID: userID,
		},
	)
}

func (s *ServiceImpl) GetUserByRole(
	ctx context.Context,
	roleID string,
) ([]user.User, error) {
	return s.App.Queries.GetUserByRole.Handle(
		ctx,
		query.GetUserByRoleQuery{
			ID: roleID,
		},
	)
}

func (s *ServiceImpl) GetRoleByID(
	ctx context.Context,
	roleID string,
) (*role.Role, error) {
	return s.App.Queries.GetRoleByID.Handle(
		ctx,
		query.GetRoleByIDQuery{
			ID: roleID,
		},
	)
}

func (s *ServiceImpl) GetRoleByName(
	ctx context.Context,
	roleName string,
) (*role.Role, error) {
	return s.App.Queries.GetRoleByName.Handle(
		ctx,
		query.GetRoleByNameQuery{
			Name: roleName,
		},
	)
}
