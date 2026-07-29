package routes

import (
	"harun1804/e-commerce/middlewares"
	"harun1804/e-commerce/modules/access/controllers"

	"github.com/gofiber/fiber/v3"
)

func PermissionRoutes(router fiber.Router, permissionController controllers.PermissionControllerInterface, authMiddleware *middlewares.AuthMiddleware) {
	permissionRoutes := router.Group("/permissions")

	permissionRoutes.Get("/", authMiddleware.RequirePermissionPrefixes("permission-read-"), permissionController.GetAllPermissions)
	permissionRoutes.Get("/:id", authMiddleware.RequirePermissionPrefixes("permission-read-"), permissionController.GetPermissionByID)
	permissionRoutes.Post("/", authMiddleware.RequirePermissionPrefixes("permission-create-"), permissionController.CreatePermission)
	permissionRoutes.Put("/:id", authMiddleware.RequirePermissionPrefixes("permission-update-"), permissionController.UpdatePermission)
	permissionRoutes.Delete("/:id", authMiddleware.RequirePermissionPrefixes("permission-delete-"), permissionController.DeletePermission)
}
