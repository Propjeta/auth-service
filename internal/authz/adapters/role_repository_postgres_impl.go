package adapters

import (
	"auth-service/internal/authz/domain/role"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/infrastructure/database"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/google/uuid"
)

var _ role.Repository = (*RoleRepositoryPostgresImpl)(nil)

type RoleRepositoryPostgresImpl struct {
	log     log.Logger
	role    database.FinderInserterUpdaterRemoverPostgresImpl[role.Role]
	factory role.Factory[uuid.UUID]
}

func NewPostgresRoleRepository(
	log log.Logger,
	role database.FinderInserterUpdaterRemoverPostgresImpl[role.Role],
	factory role.Factory[uuid.UUID],
) *RoleRepositoryPostgresImpl {
	return &RoleRepositoryPostgresImpl{
		log:     log,
		role:    role,
		factory: factory,
	}
}

// Create implements role.Repository.
func (r *RoleRepositoryPostgresImpl) Create(c context.Context, params role.NewRoleParams) (*role.Role, error) {
	roleModel, err := r.factory.New(params)
	if err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.InvalidArgument,
		)
	}

	if _, err := r.role.Inserter.InsertOne(c, *roleModel); err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}

	return roleModel, nil
}

// Delete implements role.Repository.
func (r *RoleRepositoryPostgresImpl) Delete(c context.Context, roleID string) error {
	if _, err := r.role.Remover.DeleteOneByID(
		c,
		roleID,
	); err != nil {
		return errors.NewRepositoryError(
			err,
			codes.InvalidArgument,
		)
	}
	return nil
}

// FindByID implements role.Repository.
func (r *RoleRepositoryPostgresImpl) FindByID(c context.Context, roleID string) (*role.Role, error) {
	role, err := r.role.Finder.FindOneByID(
		c,
		roleID,
	)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, errors.NewRepositoryError(
			errors.New("role not found"),
			codes.NotFound,
		)

	}
	return role, nil
}

// FindByName implements role.Repository.
func (r *RoleRepositoryPostgresImpl) FindByName(c context.Context, roleName string) (*role.Role, error) {
	role, err := r.role.Finder.FindOne(
		c,
		map[string]any{"name": roleName},
	)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, errors.NewRepositoryError(
			errors.New("role not found"),
			codes.NotFound,
		)
	}
	return role, nil
}
