package routes

import (
	"harun1804/e-commerce/middlewares"
	"harun1804/e-commerce/modules/access/controllers"

	"github.com/gofiber/fiber/v3"
)

func RoleRoutes(router fiber.Router, roleController controllers.RoleControllerInterface, authMiddleware *middlewares.AuthMiddleware) {
	roleRoutes := router.Group("/roles")

	roleRoutes.Get("/", authMiddleware.RequirePermissionPrefixes("role-read-"), roleController.GetAllRoles)
	roleRoutes.Get("/:id", authMiddleware.RequirePermissionPrefixes("role-read-"), roleController.GetRoleByID)
	roleRoutes.Post("/", authMiddleware.RequirePermissionPrefixes("role-create-"), roleController.CreateRole)
	roleRoutes.Put("/:id", authMiddleware.RequirePermissionPrefixes("role-update-"), roleController.UpdateRole)
	roleRoutes.Delete("/:id", authMiddleware.RequirePermissionPrefixes("role-delete-"), roleController.DeleteRole)
}
