package auth

import (
	"time"
)

type LoginResponse struct {
	Token     string       `json:"token"`
	TokenType string       `json:"tokenType"`
	ExpiredAt string       `json:"expiredAt"`
}

func NewLoginResponse(token string, expiredAt time.Time) LoginResponse {
	return LoginResponse{
		Token:     token,
		TokenType: "Bearer",
		ExpiredAt: expiredAt.Format("2006-01-02 15:04:05"),
	}
}
