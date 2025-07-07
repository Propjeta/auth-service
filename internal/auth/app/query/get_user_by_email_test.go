//go:build cse
// +build cse

package query_test

import (
	"auth-service/internal/auth/app/query"
	"auth-service/internal/auth/domain/user"
	service "auth-service/internal/auth/services"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/database"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/suite"
)

type GetUserByEmailTestSuite struct {
	suite.Suite
	ctx        context.Context
	log        log.Logger
	config     configs.Config
	validator  *validator.Validate
	handler    query.GetUserByEmailHandler
	params     query.GetUserByEmailQuery
	newParams  user.NewUserParams
	ServiceDep service.Dependencies
}

func (s *GetUserByEmailTestSuite) SetupTest() {
	s.newParams = user.NewUserParams{
		ID:       database.NewStringID(),
		Email:    "test" + database.NewStringID() + "@example.com",
		Password: "password123",
	}

	s.params = query.GetUserByEmailQuery{
		Email: s.newParams.Email,
	}

	s.handler = query.NewGetUserByEmailHandler(
		s.ServiceDep.Repo.UserRepository,
		s.log,
		s.validator,
	)

	if _, err := s.ServiceDep.Repo.UserRepository.Register(
		s.ctx,
		s.newParams,
	); err != nil {
		s.log.Panic("failed to register user: " + err.Error())
	}
}

func (s *GetUserByEmailTestSuite) TestGetUserByEmail() {
	user, err := s.handler.Handle(s.ctx, s.params)
	s.NoError(err)
	s.NotNil(user)
	s.Equal(s.newParams.Email, user.Email)
	s.Equal(s.newParams.ID, user.ID)
	s.log.Info("User retrieved successfully", "user_id", user.ID, "email", user.Email)
}

func (s *GetUserByEmailTestSuite) TearDownTest() {
	// Clean up the user after the test
	err := s.ServiceDep.Repo.UserRepository.Delete(s.ctx, s.newParams.ID)
	s.NoError(err)
	s.log.Info("User deleted successfully", "user_id", s.newParams.ID)
}
