package jwt

import (
	"time"

	jwtgo "github.com/golang-jwt/jwt/v5"
)

type claims struct {
	UserID      uint     `json:"uid"`
	SessionID   string   `json:"sid"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	jwtgo.RegisteredClaims
}

type Payload struct {
	UserID      uint
	SessionID   string
	Roles       []string
	Permissions []string
	ExpiresAt   time.Time
}
