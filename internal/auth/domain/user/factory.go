package user

import (
	"auth-service/pkg/helper/factory"
)

const _saltSize = 16

type Factory[ID any] interface {
	New(
		params NewUserParams,
	) (*User, error)
	factory.Factory[User, Model[ID]]
}

type UpdateUserParams struct {
	Name      *string `json:"name,omitempty" db:"name"`
	Email     *string `json:"email,omitempty" db:"email"`
	Telephone *string `json:"telephone,omitempty" db:"telephone"`
}
