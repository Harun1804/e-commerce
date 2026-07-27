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
	authRoutes.AuthRoutes(auth, container.AuthController)

	// Access module routes
	access := api.Group("/access", container.AuthMiddleware.Handle)
	accessRoutes.RoleRoutes(access, container.RoleController)
	accessRoutes.PermissionRoutes(access, container.PermissionController)
	accessRoutes.UserRoutes(access, container.UserController)
	accessRoutes.MenuRoutes(access, container.MenuController)

}
