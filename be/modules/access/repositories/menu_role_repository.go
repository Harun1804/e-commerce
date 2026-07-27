package repositories

import (
	"context"
	"harun1804/e-commerce/modules/access/models/pivot"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MenuRoleRepositoryInterface interface {
	GetMenuIDsByRoleID(ctx context.Context, roleId uint) ([]uint, error)
	AttachMenuRole(ctx context.Context, roleId uint, menuIds []uint) error
	DetachMenuRole(ctx context.Context, roleId uint, menuIds []uint) error
}

type MenuRoleRepository struct {
	db *gorm.DB
}

func NewMenuRoleRepository(db *gorm.DB) MenuRoleRepositoryInterface {
	return &MenuRoleRepository{
		db: db,
	}
}

// GetMenuIDsByRoleID implements [MenuRoleRepositoryInterface].
func (m *MenuRoleRepository) GetMenuIDsByRoleID(ctx context.Context, roleId uint) ([]uint, error) {
	menuIds := []uint{}

	if err := m.db.WithContext(ctx).
		Model(&pivot.MenuRole{}).
		Where("role_id = ?", roleId).
		Pluck("menu_id", &menuIds).Error; err != nil {
		return nil, err
	}

	return menuIds, nil
}

// AttachMenuRole implements [MenuRoleRepositoryInterface].
func (m *MenuRoleRepository) AttachMenuRole(ctx context.Context, roleId uint, menuIds []uint) error {
	var menuRole []pivot.MenuRole
	for _, menuId := range menuIds {
		menuRole = append(menuRole, pivot.MenuRole{
			RoleId: roleId,
			MenuId: menuId,
		})
	}

	if len(menuRole) == 0 {
		return nil
	}

	return m.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&menuRole).Error
}

// DetachMenuRole implements [MenuRoleRepositoryInterface].
func (m *MenuRoleRepository) DetachMenuRole(ctx context.Context, roleId uint, menuIds []uint) error {
	if len(menuIds) == 0 {
		return nil
	}

	return m.db.WithContext(ctx).Where("role_id = ? AND menu_id IN ?", roleId, menuIds).Delete(&pivot.MenuRole{}).Error
}
