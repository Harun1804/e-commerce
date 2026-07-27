package routes

import (
	"harun1804/e-commerce/modules/access/controllers"

	"github.com/gofiber/fiber/v3"
)

func MenuRoutes(router fiber.Router, menuController controllers.MenuControllerInterface) {
	menuRoutes := router.Group("/menus")

	menuRoutes.Get("/", menuController.GetAllMenus)
	menuRoutes.Get("/tree", menuController.GetMenuTree)
	menuRoutes.Get("/:id", menuController.GetMenuByID)
	menuRoutes.Post("/", menuController.CreateMenu)
	menuRoutes.Put("/:id", menuController.UpdateMenu)
	menuRoutes.Delete("/:id", menuController.DeleteMenu)
}
