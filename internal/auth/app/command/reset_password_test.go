//go:build cse
// +build cse

package command_test

import (
	"auth-service/internal/auth/app/command"
	service "auth-service/internal/auth/services"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/suite"
)

type ResetPasswordUserTestSuite struct {
	suite.Suite
	ctx        context.Context
	log        log.Logger
	config     configs.Config
	validator  *validator.Validate
	handler    command.ResetPasswordHandler
	params     command.ResetPasswordCommand
	ServiceDep service.Dependencies
}

func (s *ResetPasswordUserTestSuite) SetupTest() {
	s.params = command.ResetPasswordCommand{
		UserID:      "994b86fe-f12d-43fd-90e4-b57059d42e6c",
		NewPassword: "password123",
	}
	s.handler = command.NewResetPasswordHandler(
		s.ServiceDep.Repo.UserRepository,
		s.validator,
		s.log,
	)
}
func (s *ResetPasswordUserTestSuite) TestResetPassword() {
	err := s.handler.Handle(s.ctx, s.params)
	s.NoError(err)

	// Verify that the user was registered correctly
	user, err := s.ServiceDep.Repo.UserRepository.Get(s.ctx, s.params.UserID)
	s.NoError(err)
	s.NotNil(user.IsPasswordCorrect(s.params.NewPassword))
	s.Equal(s.params.UserID, user.ID)
}

func (s *ResetPasswordUserTestSuite) TearDownTest() {
	// Clean up the user after the test
	err := s.ServiceDep.Repo.UserRepository.Delete(s.ctx, s.params.UserID)
	s.NoError(err)
}
