package user

import (
	"auth-service/pkg/crypto/hash"
	"auth-service/pkg/errors"
	"auth-service/pkg/errors/codes"
	"crypto/rand"
)

func (u *User) ChangePassword(password string) error {
	b := make([]byte, _saltSize)
	_, saltErr := rand.Read(b)
	if saltErr != nil {
		return errors.NewDomainError(
			saltErr,
			codes.Internal,
		)
	}
	u.Password = hash.GenerateHash([]byte(password), b)
	return nil
}

func (u *User) IsPasswordCorrect(password string) (bool, error) {
	isCorrect, err := hash.VerifyPassword(password, u.Password)
	if err != nil {
		return false, err
	}
	return isCorrect, nil
}
