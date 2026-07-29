package jwt

import (
	"time"

	jwtgo "github.com/golang-jwt/jwt/v5"
)

type RoleClaim struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type MenuClaim struct {
	ID          uint   `json:"id"`
	ParentID    *uint  `json:"parentId"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Icon        string `json:"icon"`
	Path        string `json:"path"`
	MenuOrder   uint   `json:"menuOrder"`
	Description string `json:"description"`
}

type claims struct {
	UserID      uint        `json:"uid"`
	SessionID   string      `json:"sid"`
	Roles       []RoleClaim `json:"roles,omitempty"`
	Permissions []string    `json:"permissions,omitempty"`
	Menus       []MenuClaim `json:"menus,omitempty"`
	jwtgo.RegisteredClaims
}

type Payload struct {
	UserID      uint
	SessionID   string
	Roles       []RoleClaim
	Permissions []string
	Menus       []MenuClaim
	ExpiresAt   time.Time
}
