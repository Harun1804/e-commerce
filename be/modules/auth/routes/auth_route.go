package routes

import (
	"harun1804/e-commerce/modules/auth/controllers"

	"github.com/gofiber/fiber/v3"
)

func AuthRoutes(router fiber.Router, authController controllers.AuthControllerInterface) {
	router.Post("/login", authController.Login)
	router.Post("/refresh", authController.Refresh)
}
