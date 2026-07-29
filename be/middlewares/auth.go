package middlewares

import (
	"strings"

	"harun1804/e-commerce/pkg/httpresponse"
	"harun1804/e-commerce/pkg/jwt"

	"github.com/gofiber/fiber/v3"
)

const (
	AuthorizationHeader    = "Authorization"
	BearerScheme           = "Bearer"
	AuthenticatedUserID    = "userID"
	AuthenticatedSessionID = "sessionID"
)

type AuthMiddleware struct {
	jwtService jwt.Service
}

func NewAuthMiddleware(jwtService jwt.Service) *AuthMiddleware {
	return &AuthMiddleware{
		jwtService: jwtService,
	}
}

func (m *AuthMiddleware) Handle(c fiber.Ctx) error {
	authHeader := strings.TrimSpace(c.Get(AuthorizationHeader))
	if authHeader == "" {
		return httpresponse.Unauthorized(c)
	}

	parts := strings.Fields(authHeader)
	if len(parts) != 2 || !strings.EqualFold(parts[0], BearerScheme) {
		return httpresponse.Unauthorized(c)
	}

	payload, err := m.jwtService.Parse(parts[1])
	if err != nil {
		return httpresponse.Unauthorized(c)
	}

	c.Locals(AuthenticatedUserID, payload.UserID)
	c.Locals(AuthenticatedSessionID, payload.SessionID)
	return c.Next()
}
