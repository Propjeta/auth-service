package user

type Model[ID any] struct {
	RoleID ID `db:"role_id" validate:"required,uuid"`
	UserID ID `db:"user_id" validate:"required,uuid"`
}

type User struct {
	RoleID string `validate:"required,uuid"`
	UserID string `validate:"required,uuid"`
}

func MapUserToModel[New any](
	mappingFunc func(string) (New, error),
	user User,
) (*Model[New], error) {
	// Map the ids
	roleID, err := mappingFunc(user.RoleID)
	if err != nil {
		return nil, err
	}

	userID, userIDErr := mappingFunc(user.UserID)
	if userIDErr != nil {
		return nil, userIDErr
	}

	return &Model[New]{
		RoleID: roleID,
		UserID: userID,
	}, err
}

func MapModelToUser[Old any](
	mappingFunc func(Old) (string, error),
	user Model[Old],
) (*User, error) {
	roleID, roleIDErr := mappingFunc(user.RoleID)
	if roleIDErr != nil {
		return nil, roleIDErr
	}

	userID, err := mappingFunc(user.UserID)
	if err != nil {
		return nil, err
	}

	return &User{
		RoleID: roleID,
		UserID: userID,
	}, nil
}
