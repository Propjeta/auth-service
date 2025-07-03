package user

import (
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"auth-service/pkg/jwt"
	"time"

	"github.com/google/uuid"
)

func (u *User) CreateVerifyEmail(
	j jwt.Manager[jwt.AuthClaims],
) (string, error) {
	if u.IsVerified {
		return "", errors.NewDomainError(
			errors.ErrUserAlreadyVerified,
			codes.AlreadyExists,
		)
	}
	// Create the jwt token for the user.
	return j.Sign(
		jwt.AuthClaims{
			UUID: uuid.NewString(),
			ID:   u.ID,
			Iss:  "AuthService",
			Sub:  "verify-email",
			Exp:  time.Now().Add(jwt.RefreshTime).Unix(),
			Nbf:  time.Now().Unix(),
		},
	)
}

func (u *User) CreateResetPassword(
	j jwt.Manager[jwt.AuthClaims],
) (string, error) {
	// Create the jwt token for the user.
	return j.Sign(
		jwt.AuthClaims{
			UUID: uuid.NewString(),
			ID:   u.ID,
			Iss:  "AuthService",
			Sub:  "reset-password",
			Exp:  time.Now().Add(jwt.RefreshTime).Unix(),
			Nbf:  time.Now().Unix(),
		},
	)
}

func (u *User) CreateRefresh(
	j jwt.Manager[jwt.AuthClaims],
) (string, error) {
	// Create the jwt token for the user.
	return j.Sign(
		jwt.AuthClaims{
			UUID: uuid.NewString(),
			ID:   u.ID,
			Iss:  "AuthService",
			Sub:  "refresh",
			Exp:  time.Now().Add(jwt.RefreshTime).Unix(),
			Nbf:  time.Now().Unix(),
		},
	)
}

func (u *User) CreateSession(
	j jwt.Manager[jwt.AuthClaims],
) (string, error) {
	// Create the jwt token for the user.
	return j.Sign(
		jwt.AuthClaims{
			UUID: uuid.NewString(),
			ID:   u.ID,
			Iss:  "AuthService",
			Sub:  "session",
			Exp:  time.Now().Add(jwt.SessionTime).Unix(),
			Nbf:  time.Now().Unix(),
		},
	)
}

func (u *User) CreateLogin(
	j jwt.Manager[jwt.AuthClaims],
) (string, string, error) {
	// Create the jwt token for the user.
	session, sessionErr := u.CreateSession(j)
	refresh, refreshErr := u.CreateRefresh(j)

	return session, refresh, errors.Join(sessionErr, refreshErr)

}

func (u *User) CanLogin() bool {
	return u.IsActive && u.IsVerified
}
