package jwt

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type HelperInterface interface {
	GenerateToken(userID uint) (string, time.Time, error)
	DecodeToken(tokenString string) (uint, error)
}

type Helper struct {
	secret         string
	expiredSeconds int
}

func NewHelper(secret string, expiredSeconds int) HelperInterface {
	return &Helper{
		secret:         secret,
		expiredSeconds: expiredSeconds,
	}
}

func (h *Helper) GenerateToken(userID uint) (string, time.Time, error) {
	if h.secret == "" {
		return "", time.Time{}, errors.New("JWT secret is required")
	}

	if h.expiredSeconds <= 0 {
		return "", time.Time{}, errors.New("JWT expired time must be greater than zero")
	}

	expirationTime := time.Now().Add(time.Duration(h.expiredSeconds) * time.Second)
	claims := &jwt.RegisteredClaims{
		Subject:   fmt.Sprintf("%d", userID),
		ExpiresAt: jwt.NewNumericDate(expirationTime),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	tokenString, err := token.SignedString([]byte(h.secret))

	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expirationTime, nil
}

func (h *Helper) DecodeToken(tokenString string) (uint, error) {
	if h.secret == "" {
		return 0, errors.New("JWT secret is required")
	}

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(h.secret), nil
	})

	if err != nil || !token.Valid {
		return 0, fmt.Errorf("invalid or expired token: %v", err)
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return 0, fmt.Errorf("invalid userID in token subject: %v", err)
	}

	return uint(userID), nil
}
