package role

import (
	"github.com/go-playground/validator/v10"
)

var _ Factory[any] = (*FactoryImpl[any])(nil)

// Factory is a struct that creates and validates the model.
type FactoryImpl[databaseID comparable] struct {
	NewID             func() string
	mapToDomainFunc   func(databaseID) (string, error)
	mapToDatabaseFunc func(string) (databaseID, error)
	mapToDomain       func(mapper func(databaseID) (string, error), his Model[databaseID]) (*Role, error)
	mapToDatabase     func(mapper func(string) (databaseID, error), his Role) (*Model[databaseID], error)
	v                 *validator.Validate // validator used for validating the factory configuration
}

// NewFactory creates a new Factory with the given configuration and returns an error if the configuration is invalid.
func NewFactory[databaseID comparable](
	v *validator.Validate,
	newID func() string,
	mappingFunc func(databaseID) (string, error),
	mapHistory func(mappingFunc func(databaseID) (string, error), databaseModel Model[databaseID]) (*Role, error),
	mapToDatabaseFunc func(string) (databaseID, error),
	mapToDatabase func(mappingFunc func(string) (databaseID, error), domainModel Role) (*Model[databaseID], error),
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
	v *validator.Validate, newID func() string,
	mappingFunc func(databaseID) (string, error),
	mapHistory func(mappingFunc func(databaseID) (string, error), databaseModel Model[databaseID]) (*Role, error),
	mapToDatabaseFunc func(string) (databaseID, error),
	mapToDatabase func(mappingFunc func(string) (databaseID, error), domainModel Role) (*Model[databaseID], error),
) FactoryImpl[databaseID] {
	f, err := NewFactory(v, newID, mappingFunc, mapHistory, mapToDatabaseFunc, mapToDatabase)
	if err != nil {
		panic(err)
	}
	return f
}

func (fi FactoryImpl[databaseID]) validate(la *Role) error {
	return fi.v.Struct(la)
}

type NewRoleParams struct {
	ID          string   `validate:"required"`
	Name        string   `validate:"required"`
	Permissions []string `validate:"required"`
}

func (fi FactoryImpl[databaseID]) New(
	params NewRoleParams,
) (*Role, error) {
	RoleModel := &Role{
		ID:          params.ID,
		Name:        params.Name,
		Permissions: params.Permissions,
	}
	return RoleModel, fi.validate(RoleModel)
}

func (fi FactoryImpl[databaseID]) ToDomain(RoleDatabaseModel Model[databaseID]) (*Role, error) {
	RoleDomainModel, err := fi.mapToDomain(fi.mapToDomainFunc, RoleDatabaseModel)
	if err != nil {
		return nil, err
	}
	return RoleDomainModel, fi.validate(RoleDomainModel)
}

func (fi FactoryImpl[databaseID]) ToDatabase(RoleDomainModel Role) (*Model[databaseID], error) {
	validationErr := fi.validate(&RoleDomainModel)
	if validationErr != nil {
		return nil, validationErr
	}
	RoleDatabaseModel, err := fi.mapToDatabase(fi.mapToDatabaseFunc, RoleDomainModel)
	if err != nil {
		return nil, err
	}
	return RoleDatabaseModel, nil
}
