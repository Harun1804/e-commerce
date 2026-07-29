package token

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

type RefreshTokenInterface interface {
	Generate() (string, string, error)
	Compare(token string,hashedToken string) bool
}

type refreshToken struct {
	length int
}

func New(length int) RefreshTokenInterface {
	if length <= 0 {
		length = 32
	}

	return &refreshToken{
		length: length,
	}
}

// Compare implements [RefreshTokenInterface].
func (r *refreshToken) Compare(plainToken string, hashToken string) bool {
	hash := sha256.Sum256([]byte(plainToken))
	currentHash := hex.EncodeToString(hash[:])
	return subtle.ConstantTimeCompare(
		[]byte(currentHash),
		[]byte(hashToken),
	) == 1
}

func (s *refreshToken) Generate() (string, string, error) {
	bytes := make([]byte, s.length)

	if _, err := rand.Read(bytes); err != nil {
		return "", "", err
	}

	plainToken := hex.EncodeToString(bytes)
	hash := sha256.Sum256([]byte(plainToken))
	hashedToken := hex.EncodeToString(hash[:])

	return plainToken, hashedToken, nil
}
