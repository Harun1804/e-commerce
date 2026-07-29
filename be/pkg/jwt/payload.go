package jwt

import "time"

type Payload struct {
	UserID    uint
	SessionID string
	ExpiresAt time.Time
}
