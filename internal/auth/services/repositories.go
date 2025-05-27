package service

import (
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
)

const _DatabaseName = "authentication"

type repositories struct {
}

func createRepositories(
	l log.Logger,
	config *configs.Config,
	factory factories,
	v *validator.Validate,
) repositories {
	return repositories{}
}
