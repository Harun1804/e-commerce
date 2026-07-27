package access

import (
	"harun1804/e-commerce/modules/access/controllers"
	"harun1804/e-commerce/modules/access/repositories"

	"harun1804/e-commerce/modules/access/usecases"

	"gorm.io/gorm"
)

func BuildAccessModule(db *gorm.DB) (
	controllers.RoleControllerInterface,
	usecases.RoleUsecaseInterface,
	controllers.PermissionControllerInterface,
	usecases.PermissionUsecaseInterface,
	controllers.UserControllerInterface,
	usecases.UserUsecaseInterface,
	controllers.MenuControllerInterface,
	usecases.MenuUsecaseInterface,
) {
	roleRepo := repositories.NewRoleRepository(db)
	permissionRepo := repositories.NewPermissionRepository(db)
	rolePermissionRepo := repositories.NewRolePermissionRepository(db)
	userRepo := repositories.NewUserRepository(db)
	roleUserRepo := repositories.NewRoleUserRepository(db)
	menuRepo := repositories.NewMenuRepository(db)
	menuRoleRepo := repositories.NewMenuRoleRepository(db)

	permissionUsecase := usecases.NewPermissionUsecase(permissionRepo)
	menuRolePermissionUsecase := usecases.NewMenuRolePermissionUsecase(rolePermissionRepo, menuRoleRepo, roleRepo, permissionRepo, menuRepo)
	roleUsecase := usecases.NewRoleUsecase(roleRepo, menuRolePermissionUsecase)
	userUsecase := usecases.NewUserUsecase(userRepo, roleUsecase, roleUserRepo)
	menuUsecase := usecases.NewMenuUsecase(menuRepo)

	roleController := controllers.NewRoleController(roleUsecase)
	permissionController := controllers.NewPermissionController(permissionUsecase)
	userController := controllers.NewUserController(userUsecase)
	menuController := controllers.NewMenuController(menuUsecase)

	return roleController, roleUsecase, permissionController, permissionUsecase, userController, userUsecase, menuController, menuUsecase
}
