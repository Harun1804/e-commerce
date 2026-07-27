package app

import (
	"harun1804/e-commerce/configs"
	"harun1804/e-commerce/middlewares"
	accessMod "harun1804/e-commerce/modules/access"
	accessCtrl "harun1804/e-commerce/modules/access/controllers"
	authMod "harun1804/e-commerce/modules/auth"
	authCtrl "harun1804/e-commerce/modules/auth/controllers"
	jwtHelper "harun1804/e-commerce/pkg/jwt"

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
	return NewContainers(configs.DB)
}

func NewContainers(db *gorm.DB) *Containers {
	cfg := configs.NewConfig()
	roleController, _, permissionController, _, userController, userUsecase, menuController, _ := accessMod.BuildAccessModule(db)
	jwt := jwtHelper.NewHelper(cfg.Jwt.Secret, cfg.Jwt.ExpiredTime)
	authController, _ := authMod.BuildAuthModule(userUsecase, jwt)

	return &Containers{
		RoleController:       roleController,
		PermissionController: permissionController,
		UserController:       userController,
		MenuController:       menuController,
		AuthController:       authController,
		AuthMiddleware:       middlewares.NewAuthMiddleware(jwt),
	}
}
