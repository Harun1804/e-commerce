package jwt

import (
	jwtgo "github.com/golang-jwt/jwt/v5"
)

type claims struct {
	UserID uint `json:"uid"`
	SessionID string `json:"sid"`
	jwtgo.RegisteredClaims
}