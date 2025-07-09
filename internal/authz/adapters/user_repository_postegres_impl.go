package adapters

import (
	"auth-service/internal/authz/domain/user"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/infrastructure/database"
	"auth-service/pkg/infrastructure/log"
	"context"

	"github.com/google/uuid"
)

var _ user.Repository = (*UserRepositoryPostgresImpl)(nil)

type UserRepositoryPostgresImpl struct {
	log     log.Logger
	user    database.FinderInserterUpdaterRemoverPostgresImpl[user.User]
	factory user.Factory[uuid.UUID]
}

func NewPostgresUserRepository(
	log log.Logger,
	user database.FinderInserterUpdaterRemoverPostgresImpl[user.User],
	factory user.Factory[uuid.UUID],
) *UserRepositoryPostgresImpl {
	return &UserRepositoryPostgresImpl{
		log:     log,
		user:    user,
		factory: factory,
	}
}

// Delete implements user.Repository.
func (u *UserRepositoryPostgresImpl) Delete(c context.Context, userID string) error {
	query := map[string]any{"user_id": userID}
	if _, err := u.user.Remover.DeleteOne(
		c,
		query,
	); err != nil {
		return errors.NewRepositoryError(
			err,
			codes.InvalidArgument,
		)
	}
	return nil
}

// FindByID implements user.Repository.
func (u *UserRepositoryPostgresImpl) FindByID(c context.Context, userID string) (*user.User, error) {
	query := map[string]any{"user_id": userID}
	userModel, err := u.user.Finder.FindOne(
		c,
		query,
	)
	if err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.NotFound,
		)
	}
	if userModel == nil {
		return nil, errors.NewRepositoryError(
			errors.New("user not found"),
			codes.NotFound,
		)
	}
	return userModel, nil
}

// FindByRole implements user.Repository.
func (u *UserRepositoryPostgresImpl) FindByRole(c context.Context, roleID string) ([]user.User, error) {
	query := map[string]any{"role_id": roleID}
	users, err := u.user.Finder.FindMany(
		c,
		query,
	)
	if err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}
	if users == nil {
		return nil, errors.NewRepositoryError(
			errors.New("no users found for the given role"),
			codes.NotFound,
		)
	}
	return users, nil
}

// Register implements user.Repository.
func (u *UserRepositoryPostgresImpl) Register(c context.Context, params user.NewUserParams) (*user.User, error) {
	newUser, err := u.factory.New(params)
	if err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.InvalidArgument,
		)
	}
	if _, insertErr := u.user.Inserter.InsertOne(
		c,
		*newUser,
	); insertErr != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}
	return newUser, nil
}
