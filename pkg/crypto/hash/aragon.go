package hash

import (
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"errors"

	"golang.org/x/crypto/argon2"
)

const (
	// Parameters for the Argon2id algorithm.
	paramTime    = 3
	paramMemory  = 64 * 1024
	paramThreads = 4
	paramKeyLen  = 32

	// Expected count of segments when splitting the encoded hash.
	numSegments = 6
)

var (
	// Custom errors corresponding to decoding issues.
	ErrHashFormat   = errors.New("hash format is invalid")
	ErrVersionCheck = errors.New("argon2 version mismatch")
)

// GenerateHash computes an Argon2id hash using given password and salt.
func GenerateHash(password []byte, salt []byte) string {
	hashedKey := argon2.IDKey(password, salt, paramTime, paramMemory, paramThreads, paramKeyLen)
	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hashedKey)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, paramMemory, paramTime, paramThreads, encodedSalt, encodedHash)
}

// parseEncodedHash decodes an encoded Argon2 hash into its salt and raw hash bytes.
func parseEncodedHash(encoded string) ([]byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != numSegments {
		return nil, nil, ErrHashFormat
	}

	// Validate version info in the hash.
	if err := checkVersion(parts[2]); err != nil {
		return nil, nil, err
	}

	salt, errSalt := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if errSalt != nil {
		return nil, nil, errSalt
	}
	rawHash, errHash := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if errHash != nil {
		return nil, nil, errHash
	}

	return salt, rawHash, nil
}

// checkVersion verifies that the version information from the encoded hash matches the current Argon2 version.
func checkVersion(versionPart string) error {
	var ver int
	_, err := fmt.Sscanf(versionPart, "v=%d", &ver)
	if err != nil {
		return fmt.Errorf("failed to parse version: %w", err)
	}
	if ver != argon2.Version {
		return ErrVersionCheck
	}
	return nil
}

// VerifyPassword compares the given password with the stored encoded hash.
// Returns true if they match; otherwise, false along with an error if any occurs.
func VerifyPassword(password string, encodedHash string) (bool, error) {
	salt, storedHash, err := parseEncodedHash(encodedHash)
	if err != nil {
		return false, fmt.Errorf("unable to decode hash: %w", err)
	}

	newHash := argon2.IDKey([]byte(password), salt, paramTime, paramMemory, paramThreads, paramKeyLen)

	// Use constant time comparison to protect against timing attacks.
	if subtle.ConstantTimeCompare(storedHash, newHash) == 1 {
		return true, nil
	}
	return false, nil
}
