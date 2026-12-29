package helpers

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
)

// GenerateVerificationToken generates a cryptographically secure
// 256-bit token and encodes it using URL-safe Base64.
func GenerateVerificationToken() (string, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	token := base64.RawURLEncoding.EncodeToString(randomBytes)

	return token, nil
}

// HashVerificationToken generates a SHA-256 hash of the token.
// Store this hash in the database, never the original token.
func HashVerificationToken(token string) ([]byte, error) {
	if token == "" {
		return nil, errors.New("verification token is required")
	}

	hash := sha256.Sum256([]byte(token))

	return hash[:], nil
}

// VerifyVerificationToken compares a submitted token with its stored hash.
func VerifyVerificationToken(
	submittedToken string,
	storedHash []byte,
) (bool, error) {
	if submittedToken == "" {
		return false, errors.New("verification token is required")
	}

	if len(storedHash) != sha256.Size {
		return false, errors.New("invalid stored verification token hash")
	}

	submittedHash := sha256.Sum256([]byte(submittedToken))

	return subtle.ConstantTimeCompare(submittedHash[:], storedHash) == 1, nil
}
