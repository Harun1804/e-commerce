package auth

type LoginRequest struct {
	Username  string `json:"username" binding:"required" validate:"required,min=3,max=100"`
	Password  string `json:"password" binding:"required" validate:"required,min=5"`
	IPAddress string
	UserAgent string
}

type RefreshTokenRequest struct {
	AccessToken  string `json:"accessToken" validate:"required"`
	RefreshToken string `json:"refreshToken" validate:"required"`

	IPAddress string
	UserAgent string
}

type LogoutRequest struct {
	SessionID string
	UserID    uint
}
