package routes

import (
	"harun1804/e-commerce/middlewares"
	"harun1804/e-commerce/modules/auth/controllers"

	"github.com/gofiber/fiber/v3"
)

func AuthRoutes(router fiber.Router, authMiddleware *middlewares.AuthMiddleware, authController controllers.AuthControllerInterface) {
	router.Post("/login", authController.Login)
	router.Post("/refresh", authController.Refresh)
	router.Post("/logout", authMiddleware.Handle, authController.Logout)
	router.Post("/logout-all", authMiddleware.Handle, authController.LogoutAll)
}
