package role

import "auth-service/pkg/helper/factory"

type Factory[ID any] interface {
	New(
		params NewRoleParams,
	) (*Role, error)
	factory.Factory[Role, Model[ID]]
}
