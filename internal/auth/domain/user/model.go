package user

import "time"

type Model[ID any] struct {
	ID         ID        `db:"id" validate:"required,uuid"`
	Email      string    `db:"email" validate:"required,email"`
	Password   string    `db:"password" validate:"required,min=8" encrypt:"random"`
	IsActive   bool      `db:"is_active"`
	IsVerified bool      `db:"is_verified"`
	CreatedAt  time.Time `db:"created_at" validate:"required"`
	UpdatedAt  time.Time `db:"updated_at" validate:"required"`
}

func MapUserToModel[New any](
	mappingFunc func(string) (New, error),
	usr User,
) (*Model[New], error) {
	// Map the ids
	id, err := mappingFunc(usr.ID)
	if err != nil {
		return nil, err
	}

	// return the mapped user profile.
	return &Model[New]{
		ID:         id,
		Email:      usr.Email,
		Password:   usr.Password,
		IsVerified: usr.IsVerified,
		IsActive:   usr.IsActive,
		CreatedAt:  usr.Metadata.CreatedAt,
		UpdatedAt:  usr.Metadata.UpdatedAt,
	}, err
}

type User struct {
	ID         string   `validate:"required"`
	Email      string   `validate:"required"`
	Password   string   `validate:"required"`
	IsVerified bool     `validate:"omitempty"`
	IsActive   bool     `validate:"omitempty"`
	Metadata   Metadata `validate:"required"`
}

type Metadata struct {
	CreatedAt time.Time `validate:"required"`
	UpdatedAt time.Time `validate:"required"`
}

func MapModelToUser[Old any](
	mappingFunc func(Old) (string, error),
	user Model[Old],
) (*User, error) {
	id, err := mappingFunc(user.ID)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:         id,
		Email:      user.Email,
		Password:   user.Password,
		IsVerified: user.IsVerified,
		IsActive:   user.IsActive,
		Metadata: Metadata{
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	}, nil
}
