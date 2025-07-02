package user

import "context"

type Repository interface {
	Verify(c context.Context, ID string) error
	Register(c context.Context, parms NewUserParams) (*User, error)
	Delete(c context.Context, ID string) error
	ResetPassword(c context.Context, ID string, newPassword string) error
	Get(c context.Context, ID string) (*User, error)
	GetByEmail(c context.Context, email string) (*User, error)
}
