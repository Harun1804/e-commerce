package middlewares

import (
	"strings"

	"harun1804/e-commerce/pkg/httpresponse"
	jwtHelper "harun1804/e-commerce/pkg/jwt"

	"github.com/gofiber/fiber/v3"
)

const (
	AuthorizationHeader = "Authorization"
	BearerScheme        = "Bearer"
	AuthenticatedUserID = "userID"
)

type AuthMiddleware struct {
	jwtHelper jwtHelper.HelperInterface
}

func NewAuthMiddleware(jwtHelper jwtHelper.HelperInterface) *AuthMiddleware {
	return &AuthMiddleware{
		jwtHelper: jwtHelper,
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

	userID, err := m.jwtHelper.DecodeToken(parts[1])
	if err != nil {
		return httpresponse.Unauthorized(c)
	}

	c.Locals(AuthenticatedUserID, userID)
	return c.Next()
}
