package role

type Model[ID any] struct {
	ID          ID       `db:"id" validate:"required,uuid"`
	Name        string   `db:"name" validate:"required"`
	Permissions []string `db:"permissions" validate:"required"`
}

type Role struct {
	ID          string   `validate:"required,uuid"`
	Name        string   `validate:"required"`
	Permissions []string `validate:"required"`
}

func MapRoleToModel[New any](
	mappingFunc func(string) (New, error),
	role Role,
) (*Model[New], error) {
	// Map the id
	id, err := mappingFunc(role.ID)
	if err != nil {
		return nil, err
	}

	// return the mapped role.
	return &Model[New]{
		ID:          id,
		Name:        role.Name,
		Permissions: role.Permissions,
	}, err
}

func MapModelToRole[Old any](
	mappingFunc func(Old) (string, error),
	role Model[Old],
) (*Role, error) {
	id, err := mappingFunc(role.ID)
	if err != nil {
		return nil, err
	}

	// return the mapped role.
	return &Role{
		ID:          id,
		Name:        role.Name,
		Permissions: role.Permissions,
	}, nil
}
