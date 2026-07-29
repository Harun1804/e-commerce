package routes

import (
	"harun1804/e-commerce/middlewares"
	"harun1804/e-commerce/modules/access/controllers"

	"github.com/gofiber/fiber/v3"
)

func UserRoutes(router fiber.Router, userController controllers.UserControllerInterface, authMiddleware *middlewares.AuthMiddleware) {
	userRoutes := router.Group("/users")

	userRoutes.Get("/", authMiddleware.RequirePermissionPrefixes("user-read-"), userController.GetAllUsers)
	userRoutes.Get("/:id", authMiddleware.RequirePermissionPrefixes("user-read-"), userController.GetUserByID)
	userRoutes.Post("/", authMiddleware.RequirePermissionPrefixes("user-create-"), userController.CreateUser)
	userRoutes.Put("/:id", authMiddleware.RequirePermissionPrefixes("user-update-"), userController.UpdateUser)
	userRoutes.Delete("/:id", authMiddleware.RequirePermissionPrefixes("user-delete-"), userController.DeleteUser)
}
