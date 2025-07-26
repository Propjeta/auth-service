package service

import (
	"auth-service/internal/auth/app"
	"auth-service/internal/auth/app/command"
)

func (d Dependencies) createCommands() app.Commands {
	return app.Commands{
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
		DeleteUserWithPassword: command.NewDeleteUserWithPasswordHandler(
			d.Repo.UserRepository,
			d.V,
			d.L,
		),
		ResetPassword: command.NewResetPasswordHandler(
			d.Repo.UserRepository,
			d.V,
			d.L,
		),
		VerifyUser: command.NewVerifyUserHandler(
			d.Repo.UserRepository,
			d.V,
			d.L,
			d.Jwt.authentication,
		),
		Logout: command.NewLogoutHandler(
			d.Repo.UserRepository,
			d.V,
			d.L,
			d.Jwt.authentication,
		),
	}
}
