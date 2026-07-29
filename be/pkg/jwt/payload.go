package jwt

import (
	"time"
	jwtgo "github.com/golang-jwt/jwt/v5"
)

type claims struct {
	UserID uint `json:"uid"`
	SessionID string `json:"sid"`
	jwtgo.RegisteredClaims
}
type Payload struct {
	UserID    uint
	SessionID string
	ExpiresAt time.Time
}
