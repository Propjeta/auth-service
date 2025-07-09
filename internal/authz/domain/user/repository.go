package user

import "context"

type Repository interface {
	Register(c context.Context, params NewUserParams) (*User, error)
	Delete(c context.Context, userID string) error
	FindByID(c context.Context, userID string) (*User, error)
	FindByRole(c context.Context, roleID string) ([]User, error)
}
