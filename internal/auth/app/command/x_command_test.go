//go:build cse
// +build cse

package command_test

import (
	"context"
	"testing"

	service "auth-service/internal/auth/services"
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
)

func TestCommandTestSuite(t *testing.T) {
	// Load env from file.
	envLoadingError := godotenv.Load("../../../../dev.env")
	if envLoadingError != nil {
		panic("can not load config " + envLoadingError.Error())
	}

	/////nolint: exhaustruct // Magic is done here.
	config := configs.New()
	log := log.NewZapImpl(&config.Backend)
	v := validator.New()
	s := service.BuildDependencies(config)
	// Initialize the test suite

	suite.Run(t, &RegisterUserTestSuite{
		ctx:        context.Background(),
		log:        log,
		config:     config,
		validator:  v,
		ServiceDep: s,
	})

	suite.Run(t, &DeleteUserTestSuite{
		ctx:        context.Background(),
		log:        log,
		config:     config,
		validator:  v,
		ServiceDep: s,
	})
	suite.Run(t, &ResetPasswordUserTestSuite{
		ctx:        context.Background(),
		log:        log,
		config:     config,
		validator:  v,
		ServiceDep: s,
	})
}
