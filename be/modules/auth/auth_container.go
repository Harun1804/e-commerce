package auth

import (
	accessUsecase "harun1804/e-commerce/modules/access/usecases"
	"harun1804/e-commerce/modules/auth/controllers"
	"harun1804/e-commerce/modules/auth/repositories"
	"harun1804/e-commerce/modules/auth/usecases"
	"harun1804/e-commerce/pkg/jwt"
	"harun1804/e-commerce/pkg/token"
	"time"
)

func BuildAuthModule(
	userUsecase accessUsecase.UserUsecaseInterface,
	jwt jwt.Service,
	refreshTokenService token.RefreshTokenInterface,
	sessionRepository repositories.SessionRepositoryInterface,
	refreshExpiredTime time.Duration,
) (
	controllers.AuthControllerInterface,
	usecases.AuthUsecaseInterface,
) {

	authUsecase := usecases.NewAuthUsecase(userUsecase, jwt, refreshTokenService, sessionRepository, refreshExpiredTime)
	authController := controllers.NewAuthController(authUsecase)

	return authController, authUsecase
}
