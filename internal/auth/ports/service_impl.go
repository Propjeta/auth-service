package ports

import (
	"auth-service/internal/auth/app"
	"auth-service/internal/auth/app/command"
	"auth-service/internal/auth/app/query"
	"auth-service/internal/auth/domain/user"
	service "auth-service/internal/auth/services"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/log"
	"context"
)

// ServiceImpl: holds the dependencies.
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
	email string,
	password string,
) error {
	return s.App.Commands.RegisterUser.Handle(
		ctx,
		command.RegisterUserCommand{
			UserID:   id,
			Email:    email,
			Password: password,
		},
	)
}

func (s *ServiceImpl) DeleteUser(
	ctx context.Context,
	id string,
) error {
	return s.App.Commands.DeleteUser.Handle(
		ctx,
		command.DeleteUserCommand{
			UserID: id,
		},
	)
}

func (s *ServiceImpl) DeleteUserWithPassword(
	ctx context.Context,
	id string,
	password string,
) error {
	return s.App.Commands.DeleteUserWithPassword.Handle(
		ctx,
		command.DeleteUserWithPasswordCommand{
			UserID:   id,
			Password: password,
		},
	)
}

func (s *ServiceImpl) ResetPassword(
	ctx context.Context,
	id string,
	newPassword string,
) error {
	return s.App.Commands.ResetPassword.Handle(
		ctx,
		command.ResetPasswordCommand{
			UserID:      id,
			NewPassword: newPassword,
		},
	)
}

func (s *ServiceImpl) VerifyUser(
	ctx context.Context,
	token string,
) error {
	return s.App.Commands.VerifyUser.Handle(
		ctx,
		command.VerifyUserCommand{
			Token: token,
		},
	)
}

func (s *ServiceImpl) Login(
	ctx context.Context,
	email string,
	password string,
) (string, string, error) {
	res, err := s.App.Queries.Login.Handle(
		ctx,
		query.LoginCommand{
			Email:    email,
			Password: password,
		},
	)
	return res.SessionToken, res.RefreshToken, err
}

func (s *ServiceImpl) Logout(
	ctx context.Context,
	userID string,
	sessionToken string,
	refreshToken string,
) error {
	return s.App.Commands.Logout.Handle(
		ctx,
		command.LogoutCommand{
			UserID:       userID,
			SessionToken: sessionToken,
			RefreshToken: refreshToken,
		},
	)
}

func (s *ServiceImpl) RefreshLogin(
	ctx context.Context,
	refreshToken string,
) (string, string, error) {
	res, err := s.App.Queries.LoginRefresh.Handle(
		ctx,
		query.LoginRefreshCommand{
			RefreshToken: refreshToken,
		},
	)
	return res.SessionToken, res.RefreshToken, err
}

func (s *ServiceImpl) GetUserByEmail(
	ctx context.Context,
	email string,
) (*user.User, error) {
	return s.App.Queries.GetUserByEmail.Handle(
		ctx,
		query.GetUserByEmailQuery{
			Email: email,
		},
	)
}

func (s *ServiceImpl) GetUserByID(
	ctx context.Context,
	id string,
) (*user.User, error) {
	return s.App.Queries.GetUserByID.Handle(
		ctx,
		query.GetUserQuery{
			ID: id,
		},
	)
}
