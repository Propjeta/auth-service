//go:build cse
// +build cse

package command_test

import (
	"auth-service/internal/auth/app/command"
	service "auth-service/internal/auth/services"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/database"
	"auth-service/pkg/infrastructure/log"
	"context"
	"math/rand"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/suite"
)

type RegisterUserTestSuite struct {
	suite.Suite
	ctx        context.Context
	log        log.Logger
	config     configs.Config
	validator  *validator.Validate
	handler    command.RegisterUserHandler
	params     command.RegisterUserCommand
	ServiceDep service.Dependencies
}

func (s *RegisterUserTestSuite) SetupTest() {
	s.params = command.RegisterUserCommand{
		UserID:   database.NewStringID(),
		Email:    "test" + strconv.Itoa(rand.Intn(1000)) + "@test.com",
		Password: "password123",
	}
	s.handler = command.NewRegisterUserHandler(
		s.ServiceDep.Repo.UserRepository,
		s.validator,
		s.log,
	)
}
func (s *RegisterUserTestSuite) TestRegisterUser() {
	err := s.handler.Handle(s.ctx, s.params)
	s.NoError(err)

	// Verify that the user was registered correctly
	user, err := s.ServiceDep.Repo.UserRepository.Get(s.ctx, s.params.UserID)
	s.NoError(err)
	s.NotNil(user)
	s.Equal(s.params.Email, user.Email)
	s.Equal(s.params.UserID, user.ID)
}

func (s *RegisterUserTestSuite) TearDownTest() {
	// Clean up the user after the test
	err := s.ServiceDep.Repo.UserRepository.Delete(s.ctx, s.params.UserID)
	s.NoError(err)
}
