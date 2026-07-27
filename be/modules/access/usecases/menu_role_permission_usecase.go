package usecases

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/access/dtos/role"
	"harun1804/e-commerce/modules/access/models"
	"harun1804/e-commerce/modules/access/repositories"
	"harun1804/e-commerce/pkg/conv"
	"harun1804/e-commerce/pkg/httpresponse"

	"gorm.io/gorm"
)

type MenuRolePermissionUsecaseInterface interface {
	AttachRolePermission(ctx context.Context, roleID uint, permissionIDs []uint) error
	DetachRolePermission(ctx context.Context, roleID uint, permissionIDs []uint) error
	SyncRolePermissions(ctx context.Context, roleID uint, permissionIDs []uint) error
	AttachMenuRole(ctx context.Context, roleID uint, menuIDs []uint) error
	DetachMenuRole(ctx context.Context, roleID uint, menuIDs []uint) error
	SyncMenuRoles(ctx context.Context, roleID uint, menuIDs []uint) error
}

type menuRolePermissionUsecase struct {
	rolePermissionRepo repositories.RolePermissionRepositoryInterface
	menuRoleRepo       repositories.MenuRoleRepositoryInterface
	roleRepo           repositories.RoleRepositoryInterface
	permissionRepo     repositories.PermissionRepositoryInterface
	menuRepo           repositories.MenuRepositoryInterface
}

func NewMenuRolePermissionUsecase(
	rolePermissionRepo repositories.RolePermissionRepositoryInterface,
	menuRoleRepo repositories.MenuRoleRepositoryInterface,
	roleRepo repositories.RoleRepositoryInterface,
	permissionRepo repositories.PermissionRepositoryInterface,
	menuRepo repositories.MenuRepositoryInterface,
) MenuRolePermissionUsecaseInterface {
	return &menuRolePermissionUsecase{
		rolePermissionRepo: rolePermissionRepo,
		menuRoleRepo:       menuRoleRepo,
		roleRepo:           roleRepo,
		permissionRepo:     permissionRepo,
		menuRepo:           menuRepo,
	}
}

// AttachRolePermission implements [MenuRolePermissionUsecaseInterface].
func (m *menuRolePermissionUsecase) AttachRolePermission(ctx context.Context, roleID uint, permissionIDs []uint) error {
	if err := m.validateRolePermissions(ctx, roleID, permissionIDs); err != nil {
		return err
	}

	return m.rolePermissionRepo.AttachRolePermission(ctx, roleID, conv.UniqueValues(permissionIDs))
}

// AttachMenuRole implements [MenuRolePermissionUsecaseInterface].
func (m *menuRolePermissionUsecase) AttachMenuRole(ctx context.Context, roleID uint, menuIDs []uint) error {
	if err := m.validateMenuRoles(ctx, roleID, menuIDs); err != nil {
		return err
	}

	return m.menuRoleRepo.AttachMenuRole(ctx, roleID, conv.UniqueValues(menuIDs))
}

// DetachRolePermission implements [MenuRolePermissionUsecaseInterface].
func (m *menuRolePermissionUsecase) DetachRolePermission(ctx context.Context, roleID uint, permissionIDs []uint) error {
	if err := m.validateRolePermissions(ctx, roleID, permissionIDs); err != nil {
		return err
	}

	return m.rolePermissionRepo.DetachRolePermission(ctx, roleID, conv.UniqueValues(permissionIDs))
}

// DetachMenuRole implements [MenuRolePermissionUsecaseInterface].
func (m *menuRolePermissionUsecase) DetachMenuRole(ctx context.Context, roleID uint, menuIDs []uint) error {
	if err := m.validateMenuRoles(ctx, roleID, menuIDs); err != nil {
		return err
	}

	return m.menuRoleRepo.DetachMenuRole(ctx, roleID, conv.UniqueValues(menuIDs))
}

// SyncRolePermissions implements [MenuRolePermissionUsecaseInterface].
func (m *menuRolePermissionUsecase) SyncRolePermissions(ctx context.Context, roleID uint, permissionIDs []uint) error {
	if err := m.validateRolePermissions(ctx, roleID, permissionIDs); err != nil {
		return err
	}

	uniquePermissionIDs := conv.UniqueValues(permissionIDs)
	existingPermissionIDs, err := m.rolePermissionRepo.GetPermissionIDsByRoleID(ctx, roleID)
	if err != nil {
		return err
	}

	permissionIDsToAttach := conv.MissingValues(uniquePermissionIDs, existingPermissionIDs)
	permissionIDsToDetach := conv.MissingValues(existingPermissionIDs, uniquePermissionIDs)

	if err := m.rolePermissionRepo.AttachRolePermission(ctx, roleID, permissionIDsToAttach); err != nil {
		return err
	}

	return m.rolePermissionRepo.DetachRolePermission(ctx, roleID, permissionIDsToDetach)
}

// SyncMenuRoles implements [MenuRolePermissionUsecaseInterface].
func (m *menuRolePermissionUsecase) SyncMenuRoles(ctx context.Context, roleID uint, menuIDs []uint) error {
	if err := m.validateMenuRoles(ctx, roleID, menuIDs); err != nil {
		return err
	}

	uniqueMenuIDs := conv.UniqueValues(menuIDs)
	existingMenuIDs, err := m.menuRoleRepo.GetMenuIDsByRoleID(ctx, roleID)
	if err != nil {
		return err
	}

	menuIDsToAttach := conv.MissingValues(uniqueMenuIDs, existingMenuIDs)
	menuIDsToDetach := conv.MissingValues(existingMenuIDs, uniqueMenuIDs)

	if err := m.menuRoleRepo.AttachMenuRole(ctx, roleID, menuIDsToAttach); err != nil {
		return err
	}

	return m.menuRoleRepo.DetachMenuRole(ctx, roleID, menuIDsToDetach)
}

func (m *menuRolePermissionUsecase) validateRolePermissions(ctx context.Context, roleID uint, permissionIDs []uint) error {
	if err := m.validateRole(ctx, roleID); err != nil {
		return err
	}

	uniquePermissionIDs := conv.UniqueValues(permissionIDs)
	permissions, err := m.permissionRepo.GetPermissionsByIDs(ctx, uniquePermissionIDs)
	if err != nil {
		return err
	}

	if len(permissions) != len(uniquePermissionIDs) {
		return errors.New(httpresponse.NotFoundMessage("Permission", "id", conv.MissingValues(uniquePermissionIDs, extractPermissionIDs(permissions))))
	}

	return nil
}

func (m *menuRolePermissionUsecase) validateMenuRoles(ctx context.Context, roleID uint, menuIDs []uint) error {
	if err := m.validateRole(ctx, roleID); err != nil {
		return err
	}

	uniqueMenuIDs := conv.UniqueValues(menuIDs)
	menus, err := m.menuRepo.GetMenuByIds(ctx, uniqueMenuIDs)
	if err != nil {
		return err
	}

	if len(menus) != len(uniqueMenuIDs) {
		return errors.New(httpresponse.NotFoundMessage("Menu", "id", conv.MissingValues(uniqueMenuIDs, extractMenuIDs(menus))))
	}

	return nil
}

func (m *menuRolePermissionUsecase) validateRole(ctx context.Context, roleID uint) error {
	additionInfo := role.AdditionalResponse{
		NeedDetailPermission: false,
		NeedDetailMenu: false,
	}

	if _, err := m.roleRepo.GetRoleByID(ctx, roleID, additionInfo); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New(httpresponse.NotFoundMessage("Role", "id", roleID))
		}
		return err
	}

	return nil
}

func extractPermissionIDs(permissions []models.Permission) []uint {
	ids := make([]uint, 0, len(permissions))
	for _, permission := range permissions {
		ids = append(ids, permission.ID)
	}
	return ids
}

func extractMenuIDs(menus []models.Menu) []uint {
	ids := make([]uint, 0, len(menus))
	for _, menu := range menus {
		ids = append(ids, menu.ID)
	}
	return ids
}
