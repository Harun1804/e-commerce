package models

import "time"

type Session struct {
	ID               string
	UserID           uint
	RefreshTokenHash string
	Revoked          bool
	CreatedAt        time.Time
	LastActivity     time.Time
	RefreshExpiredAt time.Time
	IPAddress        string
	UserAgent        string
}
