package service

import (
	"auth-service/internal/authz/app"
	"auth-service/internal/authz/app/query"
)

func (d Dependencies) createQueries() app.Queries {
	return app.Queries{
		GetUserByID: query.NewGetUserByIDHandler(
			d.Repo.UserRepository,
			d.V,
			d.L,
		),
		GetUserByRole: query.NewGetUserByRoleHandler(
			d.Repo.UserRepository,
			d.V,
			d.L,
		),
		GetRoleByID: query.NewGetRoleByIDHandler(
			d.Repo.RoleRepository,
			d.V,
			d.L,
		),
		GetRoleByName: query.NewGetRoleByNameHandler(
			d.Repo.RoleRepository,
			d.V,
			d.L,
		),
	}
}
