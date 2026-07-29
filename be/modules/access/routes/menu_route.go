package routes

import (
	"harun1804/e-commerce/middlewares"
	"harun1804/e-commerce/modules/access/controllers"

	"github.com/gofiber/fiber/v3"
)

func MenuRoutes(router fiber.Router, menuController controllers.MenuControllerInterface, authMiddleware *middlewares.AuthMiddleware) {
	menuRoutes := router.Group("/menus")

	menuRoutes.Get("/", authMiddleware.RequirePermissionPrefixes("menu-read-"), menuController.GetAllMenus)
	menuRoutes.Get("/tree", authMiddleware.RequirePermissionPrefixes("menu-read-"), menuController.GetMenuTree)
	menuRoutes.Get("/:id<int>", authMiddleware.RequirePermissionPrefixes("menu-read-"), menuController.GetMenuByID)
	menuRoutes.Post("/", authMiddleware.RequirePermissionPrefixes("menu-create-"), menuController.CreateMenu)
	menuRoutes.Put("/:id<int>", authMiddleware.RequirePermissionPrefixes("menu-update-"), menuController.UpdateMenu)
	menuRoutes.Delete("/:id<int>", authMiddleware.RequirePermissionPrefixes("menu-delete-"), menuController.DeleteMenu)
}
