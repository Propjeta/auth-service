package user

import "auth-service/pkg/helper/factory"

type Factory[ID any] interface {
	New(
		params NewUserParams,
	) (*User, error)
	factory.Factory[User, Model[ID]]
}
