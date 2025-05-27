package service

import (
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/log"

	"github.com/go-playground/validator/v10"
)

type factories struct {
}

func createFactories(
	_ log.Logger,
	v *validator.Validate,
	_ *configs.Config,
) factories {
	return factories{}
}
