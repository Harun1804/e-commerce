package auth

type LoginRequest struct {
	Username  string `json:"username" binding:"required" validate:"required,min=3,max=100"`
	Password  string `json:"password" binding:"required" validate:"required,min=5"`
	IPAddress string
	UserAgent string
}
