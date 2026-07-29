package middlewares

import (
	"strings"

	"harun1804/e-commerce/pkg/httpresponse"
	"harun1804/e-commerce/pkg/jwt"

	"github.com/gofiber/fiber/v3"
)

const (
	AuthorizationHeader      = "Authorization"
	BearerScheme             = "Bearer"
	AuthenticatedUserID      = "userID"
	AuthenticatedSessionID   = "sessionID"
	AuthenticatedRoles       = "roles"
	AuthenticatedPermissions = "permissions"
	AuthenticatedMenus       = "menus"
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
	c.Locals(AuthenticatedRoles, payload.Roles)
	c.Locals(AuthenticatedPermissions, payload.Permissions)
	c.Locals(AuthenticatedMenus, payload.Menus)
	return c.Next()
}

func (m *AuthMiddleware) RequireRoles(roles ...string) fiber.Handler {
	requiredRoles := stringSet(roles)
	return func(c fiber.Ctx) error {
		userRoles, ok := c.Locals(AuthenticatedRoles).([]jwt.RoleClaim)
		if !ok {
			return httpresponse.Forbidden(c)
		}

		for _, role := range userRoles {
			if requiredRoles[role.Name] {
				return c.Next()
			}
		}

		return httpresponse.Forbidden(c)
	}
}

func (m *AuthMiddleware) RequirePermissions(permissions ...string) fiber.Handler {
	requiredPermissions := stringSet(permissions)
	return func(c fiber.Ctx) error {
		userPermissions, ok := c.Locals(AuthenticatedPermissions).([]string)
		if !ok {
			return httpresponse.Forbidden(c)
		}

		for _, permission := range userPermissions {
			if requiredPermissions[permission] {
				return c.Next()
			}
		}

		return httpresponse.Forbidden(c)
	}
}

func (m *AuthMiddleware) RequirePermissionPrefixes(prefixes ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		userPermissions, ok := c.Locals(AuthenticatedPermissions).([]string)
		if !ok {
			return httpresponse.Forbidden(c)
		}

		for _, permission := range userPermissions {
			for _, prefix := range prefixes {
				if strings.HasPrefix(permission, prefix) {
					return c.Next()
				}
			}
		}

		return httpresponse.Forbidden(c)
	}
}

func stringSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}
