package user

import (
	"time"

	"github.com/go-playground/validator/v10"
)

var _ Factory[any] = (*FactoryImpl[any])(nil)

// Factory is a struct that creates and validates the model.
type FactoryImpl[databaseID comparable] struct {
	NewID             func() (string, error)
	mapToDomainFunc   func(databaseID) (string, error)
	mapToDatabaseFunc func(string) (databaseID, error)
	mapToDomain       func(mapper func(databaseID) (string, error), his Model[databaseID]) (*User, error)
	mapToDatabase     func(mapper func(string) (databaseID, error), his User) (*Model[databaseID], error)
	v                 *validator.Validate // validator used for validating the factory configuration
}

// NewFactory creates a new Factory with the given configuration and returns an error if the configuration is invalid.
func NewFactory[databaseID comparable](
	v *validator.Validate,
	newID func() (string, error),
	mappingFunc func(databaseID) (string, error),
	mapHistory func(mappingFunc func(databaseID) (string, error), databaseModel Model[databaseID]) (*User, error),
	mapToDatabaseFunc func(string) (databaseID, error),
	mapToDatabase func(mappingFunc func(string) (databaseID, error), domainModel User) (*Model[databaseID], error),
) (FactoryImpl[databaseID], error) {
	return FactoryImpl[databaseID]{
		v:                 v,
		NewID:             newID,
		mapToDomainFunc:   mappingFunc,
		mapToDomain:       mapHistory,
		mapToDatabase:     mapToDatabase,
		mapToDatabaseFunc: mapToDatabaseFunc,
	}, nil
}

// MustNewFactory creates a new Factory with the given configuration and panics if the configuration is invalid.
func MustNewFactory[databaseID comparable](
	v *validator.Validate, newID func() (string, error),
	mappingFunc func(databaseID) (string, error),
	mapHistory func(mappingFunc func(databaseID) (string, error), databaseModel Model[databaseID]) (*User, error),
	mapToDatabaseFunc func(string) (databaseID, error),
	mapToDatabase func(mappingFunc func(string) (databaseID, error), domainModel User) (*Model[databaseID], error),
) FactoryImpl[databaseID] {
	f, err := NewFactory(v, newID, mappingFunc, mapHistory, mapToDatabaseFunc, mapToDatabase)
	if err != nil {
		panic(err)
	}
	return f
}

func (fi FactoryImpl[databaseID]) validate(la *User) error {
	return fi.v.Struct(la)
}

type NewUserParams struct {
	ID       string `validate:"required"`
	Email    string `validate:"required"`
	Password string `validate:"required"`
}

func (fi FactoryImpl[databaseID]) New(
	params NewUserParams,
) (*User, error) {
	userModel := &User{
		ID:         params.ID,
		Email:      params.Email,
		Password:   params.Password,
		IsVerified: false,
		IsActive:   true,
		Metadata: Metadata{
			CreatedAt: time.Now(),
			UpdatedAt: time.Time{},
		},
	}
	if err := userModel.ChangePassword(params.Password); err != nil {
		return nil, err
	}
	return userModel, fi.validate(userModel)
}

func (fi FactoryImpl[databaseID]) ToDomain(userDatabaseModel Model[databaseID]) (*User, error) {
	userDomainModel, err := fi.mapToDomain(fi.mapToDomainFunc, userDatabaseModel)
	if err != nil {
		return nil, err
	}
	return userDomainModel, fi.validate(userDomainModel)
}

func (fi FactoryImpl[databaseID]) ToDatabase(userDomainModel User) (*Model[databaseID], error) {
	validationErr := fi.validate(&userDomainModel)
	if validationErr != nil {
		return nil, validationErr
	}
	userDatabaseModel, err := fi.mapToDatabase(fi.mapToDatabaseFunc, userDomainModel)
	if err != nil {
		return nil, err
	}
	return userDatabaseModel, nil
}
