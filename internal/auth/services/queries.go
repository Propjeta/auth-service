package service

import (
	"auth-service/internal/auth/app"
	"auth-service/internal/auth/app/query"
)

func (d dependencies) createQueries() app.Queries {
	return app.Queries{
		GetUserByEmail: query.NewGetUserByEmailHandler(
			d.Repo.UserRepository,
			d.L,
			d.V,
		),
		GetUserByID: query.NewGetUserHandler(
			d.Repo.UserRepository,
			d.L,
			d.V,
		),
		Login: query.NewLoginHandler(
			d.Repo.UserRepository,
			d.L,
			d.V,
			d.Jwt.authentication,
		),
		LoginRefresh: query.NewLoginRefreshHandler(
			d.Repo.UserRepository,
			d.L,
			d.V,
			d.Jwt.authentication,
		),
	}
}
