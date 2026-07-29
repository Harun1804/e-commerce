package app

import (
	accessRoutes "harun1804/e-commerce/modules/access/routes"
	authRoutes "harun1804/e-commerce/modules/auth/routes"

	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App, container *Containers) {
	api := app.Group("/api")

	// Auth module routes
	auth := api.Group("auth")
	authRoutes.AuthRoutes(auth, container.AuthMiddleware, container.AuthController)

	// Guarded Api
	guarded := api.Group("/", container.AuthMiddleware.Handle)

	// Access module routes
	access := guarded.Group("/access")
	accessRoutes.RoleRoutes(access, container.RoleController)
	accessRoutes.PermissionRoutes(access, container.PermissionController)
	accessRoutes.UserRoutes(access, container.UserController)
	accessRoutes.MenuRoutes(access, container.MenuController)
}
