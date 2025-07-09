package service

import (
	"auth-service/pkg/configs"
	"auth-service/pkg/infrastructure/log"
)

type client struct {
}

func createClients(
	l log.Logger,
	config *configs.Config,
) client {
	return client{}
}
