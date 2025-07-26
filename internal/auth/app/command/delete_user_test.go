//go:build cse
// +build cse

package command_test

import (
	"auth-service/internal/auth/app/command"
	"auth-service/internal/auth/domain/user"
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

type DeleteUserTestSuite struct {
	suite.Suite
	ctx        context.Context
	log        log.Logger
	config     configs.Config
	validator  *validator.Validate
	handler    command.DeleteUserWithPasswordHandler
	params     command.DeleteUserWithPasswordCommand
	newParams  user.NewUserParams
	ServiceDep service.Dependencies
}

func (s *DeleteUserTestSuite) SetupTest() {
	s.params = command.DeleteUserWithPasswordCommand{
		UserID:   database.NewStringID(),
		Password: "password123",
	}

	s.newParams = user.NewUserParams{
		ID:       s.params.UserID,
		Email:    "test" + strconv.Itoa(rand.Intn(1000)) + "@test.com",
		Password: s.params.Password,
	}

	s.handler = command.NewDeleteUserWithPasswordHandler(
		s.ServiceDep.Repo.UserRepository,
		s.validator,
		s.log,
	)

	if _, err := s.ServiceDep.Repo.UserRepository.Register(s.ctx, s.newParams); err != nil {
		s.log.Panic("Failed to register user for delete test: %v", err)
	}
}

func (s *DeleteUserTestSuite) TestDeleteUser() {
	err := s.handler.Handle(s.ctx, s.params)
	s.NoError(err)

	// Verify that the user was deleted correctly
	_, err = s.ServiceDep.Repo.UserRepository.Get(s.ctx, s.params.UserID)
	s.Error(err) // Expect an error since the user should be deleted
}
