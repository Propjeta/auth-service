package adapters

import (
	"auth-service/internal/auth/domain/user"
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
func (u *UserRepositoryPostgresImpl) Delete(c context.Context, ID string) error {
	if _, err := u.user.Remover.DeleteOneByID(c, ID); err != nil {
		return errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}
	return nil
}

// Get implements user.Repository.
func (u *UserRepositoryPostgresImpl) Get(c context.Context, ID string) (*user.User, error) {
	user, err := u.user.Finder.FindOneByID(c, ID)
	if err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}
	if user == nil {
		return nil, errors.NewRepositoryError(
			nil,
			codes.NotFound,
		)
	}
	return user, nil
}

// GetByEmail implements user.Repository.
func (u *UserRepositoryPostgresImpl) GetByEmail(c context.Context, email string) (*user.User, error) {
	query := map[string]any{"email": email}
	user, err := u.user.Finder.FindOne(c, query)
	if err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}
	if user == nil {
		return nil, errors.NewRepositoryError(
			nil,
			codes.NotFound,
		)
	}
	return user, nil
}

// Register implements user.Repository.
func (u *UserRepositoryPostgresImpl) Register(c context.Context, parms user.NewUserParams) (*user.User, error) {
	newUser, err := u.factory.New(parms)
	if err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}

	if _, err := u.user.Inserter.InsertOne(c, *newUser); err != nil {
		return nil, errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}

	return newUser, nil
}

// ResetPassword implements user.Repository.
func (u *UserRepositoryPostgresImpl) ResetPassword(c context.Context, ID string, newPassword string) error {
	user, err := u.Get(c, ID)
	if err != nil {
		return errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}
	if user == nil {
		return errors.NewRepositoryError(
			nil,
			codes.NotFound,
		)
	}

	if err := user.ChangePassword(newPassword); err != nil {
		return errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}
	data := map[string]any{
		"password": user.Password,
	}
	if err := u.user.Updater.UpdateOneByID(c, ID, data); err != nil {
		return errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}

	return nil
}

// Verify implements user.Repository.
func (u *UserRepositoryPostgresImpl) Verify(c context.Context, ID string) error {
	user, err := u.Get(c, ID)
	if err != nil {
		return errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}
	if user == nil {
		return errors.NewRepositoryError(
			nil,
			codes.NotFound,
		)
	}

	user.IsVerified = true
	data := map[string]any{
		"is_verified": user.IsVerified,
	}
	if err := u.user.Updater.UpdateOneByID(c, ID, data); err != nil {
		return errors.NewRepositoryError(
			err,
			codes.Internal,
		)
	}

	return nil
}
