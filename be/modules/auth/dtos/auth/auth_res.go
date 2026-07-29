package auth

import (
	"time"
)

type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	TokenType    string `json:"tokenType"`
	ExpiredAt    string `json:"expiredAt"`
}

func NewLoginResponse(token, refreshToken string, expiredAt time.Time) LoginResponse {
	return LoginResponse{
		AccessToken: token,
		RefreshToken: refreshToken,
		TokenType:   "Bearer",
		ExpiredAt:   expiredAt.Format("2006-01-02 15:04:05"),
	}
}
