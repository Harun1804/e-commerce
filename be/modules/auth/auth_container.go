package auth

import (
	accessUsecase "harun1804/e-commerce/modules/access/usecases"
	"harun1804/e-commerce/modules/auth/controllers"
	"harun1804/e-commerce/modules/auth/usecases"
	jwtHelper "harun1804/e-commerce/pkg/jwt"
)

func BuildAuthModule(
	userUsecase accessUsecase.UserUsecaseInterface,
	jwt jwtHelper.HelperInterface,
) (
	controllers.AuthControllerInterface,
	usecases.AuthUsecaseInterface,
) {
	authUsecase := usecases.NewAuthUsecase(userUsecase, jwt)
	authController := controllers.NewAuthController(authUsecase)

	return authController, authUsecase
}
