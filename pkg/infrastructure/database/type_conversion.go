package database

import "github.com/google/uuid"

func StringToID(idHex string) (uuid.UUID, error) {
	id, err := uuid.Parse(idHex)

	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func IDToString(id uuid.UUID) (string, error) {
	return id.String(), nil
}

func NewID() (uuid.UUID, error) {
	return uuid.NewUUID()
}

func NewStringID() (string, error) {
	newID, newIDErr := uuid.NewUUID()
	if newIDErr != nil {
		return "", newIDErr
	}
	return newID.String(), nil
}
