package repositories

import "fmt"

const (
	sessionKeyPrefix = "auth:session"
	userKeyPrefix    = "auth:user"
)

func sessionKey(sessionID string) string {
	return fmt.Sprintf("%s:%s", sessionKeyPrefix, sessionID)
}

func userSessionKey(userID uint) string {
	return fmt.Sprintf("%s:%d:sessions", userKeyPrefix, userID)
}