package app

import (
	"harun1804/e-commerce/configs"
	"harun1804/e-commerce/middlewares"
	accessMod "harun1804/e-commerce/modules/access"
	accessCtrl "harun1804/e-commerce/modules/access/controllers"
	authMod "harun1804/e-commerce/modules/auth"
	authCtrl "harun1804/e-commerce/modules/auth/controllers"
	authRepo "harun1804/e-commerce/modules/auth/repositories"
	"harun1804/e-commerce/pkg/jwt"
	"harun1804/e-commerce/pkg/token"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Containers struct {
	RoleController       accessCtrl.RoleControllerInterface
	PermissionController accessCtrl.PermissionControllerInterface
	UserController       accessCtrl.UserControllerInterface
	MenuController       accessCtrl.MenuControllerInterface
	AuthController       authCtrl.AuthControllerInterface
	AuthMiddleware       *middlewares.AuthMiddleware
}

func BuildContainers() *Containers {
	return NewContainers(configs.DB, configs.Redis)
}

func NewContainers(db *gorm.DB, redis *redis.Client) *Containers {
	cfg := configs.NewConfig()
	roleController, _, permissionController, _, userController, userUsecase, menuController, _ := accessMod.BuildAccessModule(db)
	jwtService := jwt.New(
		cfg.Jwt.Secret,
		time.Duration(cfg.Jwt.ExpiredTime)*time.Second,
		cfg.Jwt.Issuer,
	)
	refreshToken := token.New(cfg.Auth.RefreshTokenLength)
	sessionRepository := authRepo.NewSessionRepository(redis)
	refreshExpiredTime := time.Duration(cfg.Auth.RefreshExpiredTime) * time.Second

	authController, _ := authMod.BuildAuthModule(userUsecase, jwtService, refreshToken, sessionRepository, refreshExpiredTime)

	return &Containers{
		RoleController:       roleController,
		PermissionController: permissionController,
		UserController:       userController,
		MenuController:       menuController,
		AuthController:       authController,
		AuthMiddleware:       middlewares.NewAuthMiddleware(jwtService),
	}
}
