package service

import (
	"auth-service/internal/authz/app"
	"auth-service/internal/authz/app/command"
)

func (d Dependencies) createCommands() app.Commands {
	return app.Commands{
		CreateRole: command.NewCreateRoleHandler(
			d.Repo.RoleRepository,
			d.V,
			d.L,
		),
		DeleteRole: command.NewDeleteRoleHandler(
			d.Repo.RoleRepository,
			d.V,
			d.L,
		),
		RegisterUser: command.NewRegisterUserHandler(
			d.Repo.UserRepository,
			d.V,
			d.L,
		),
		DeleteUser: command.NewDeleteUserHandler(
			d.Repo.UserRepository,
			d.V,
			d.L,
		),
	}
}
