package usecases

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/access/dtos/role"
	"harun1804/e-commerce/modules/access/models"
	"harun1804/e-commerce/modules/access/repositories"
	"harun1804/e-commerce/pkg/httpresponse"

	"gorm.io/gorm"
)

type RoleUsecaseInterface interface {
	GetAllRoles(ctx context.Context, filter role.RoleFilterSearch) ([]models.Role, int64, error)
	GetRoleByID(ctx context.Context, roleID uint, additional role.AdditionalResponse) (*models.Role, error)
	GetRolesByIDs(ctx context.Context, ids []uint, additional role.AdditionalResponse) ([]models.Role, error)
	CreateRole(ctx context.Context, req role.RoleRequest) error
	UpdateRole(ctx context.Context, req role.RoleRequest, id uint) error
	DeleteRole(ctx context.Context, roleID uint) error
}

type roleUsecase struct {
	roleRepo                  repositories.RoleRepositoryInterface
	menuRolePermissionUsecase MenuRolePermissionUsecaseInterface
	entity                    string
}

func NewRoleUsecase(
	roleRepo repositories.RoleRepositoryInterface,
	menuRolePermissionUsecase MenuRolePermissionUsecaseInterface,
) RoleUsecaseInterface {
	return &roleUsecase{
		roleRepo:                  roleRepo,
		menuRolePermissionUsecase: menuRolePermissionUsecase,
		entity:                    "Role",
	}
}

// GetAllRoles implements RoleUsecaseInterface.
func (r *roleUsecase) GetAllRoles(ctx context.Context, filter role.RoleFilterSearch) ([]models.Role, int64, error) {
	return r.roleRepo.GetAllRoles(ctx, filter)
}

// GetRoleByID implements RoleUsecaseInterface.
func (r *roleUsecase) GetRoleByID(ctx context.Context, roleID uint, additional role.AdditionalResponse) (*models.Role, error) {
	role, err := r.roleRepo.GetRoleByID(ctx, roleID, additional)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New(httpresponse.NotFoundMessage(r.entity, "id", roleID))
	}
	return role, err
}

// GetRolesByIDs implements [RoleUsecaseInterface].
func (r *roleUsecase) GetRolesByIDs(ctx context.Context, ids []uint, additional role.AdditionalResponse) ([]models.Role, error) {
	return r.roleRepo.GetRolesByIDs(ctx, ids, additional)
}

// CreateRole implements RoleUsecaseInterface.
func (r *roleUsecase) CreateRole(ctx context.Context, req role.RoleRequest) error {
	reqModel := models.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := r.roleRepo.CreateRole(ctx, &reqModel); err != nil {
		return err
	}

	if len(req.PermissionIds) > 0 {
		if err := r.menuRolePermissionUsecase.AttachRolePermission(ctx, reqModel.ID, req.PermissionIds); err != nil {
			return err
		}
	}

	if len(req.MenuIds) > 0 {
		if err := r.menuRolePermissionUsecase.AttachMenuRole(ctx, reqModel.ID, req.MenuIds); err != nil {
			return err
		}
	}

	return nil
}

// UpdateRole implements RoleUsecaseInterface.
func (r *roleUsecase) UpdateRole(ctx context.Context, req role.RoleRequest, id uint) error {
	reqModel := models.Role{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
	}

	err := r.roleRepo.UpdateRole(ctx, reqModel)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New(httpresponse.NotFoundMessage(r.entity, "id", reqModel.ID))
	}

	if err != nil {
		return err
	}

	if len(req.PermissionIds) > 0 {
		if err := r.menuRolePermissionUsecase.SyncRolePermissions(ctx, reqModel.ID, req.PermissionIds); err != nil {
			return err
		}
	}

	if len(req.MenuIds) > 0 {
		if err := r.menuRolePermissionUsecase.SyncMenuRoles(ctx, reqModel.ID, req.MenuIds); err != nil {
			return err
		}
	}

	return nil
}

// DeleteRole implements RoleUsecaseInterface.
func (r *roleUsecase) DeleteRole(ctx context.Context, roleID uint) error {
	err := r.roleRepo.DeleteRole(ctx, roleID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New(httpresponse.NotFoundMessage(r.entity, "id", roleID))
	}
	return err
}
