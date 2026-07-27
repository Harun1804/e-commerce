package repositories

import (
	"context"
	"harun1804/e-commerce/modules/access/dtos/role"
	"harun1804/e-commerce/modules/access/models"
	"harun1804/e-commerce/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type RoleRepositoryInterface interface {
	GetAllRoles(ctx context.Context, filter role.RoleFilterSearch) ([]models.Role, int64, error)
	GetRoleByID(ctx context.Context, id uint, additional role.AdditionalResponse) (*models.Role, error)
	GetRolesByIDs(ctx context.Context, ids []uint, additional role.AdditionalResponse) ([]models.Role, error)
	CreateRole(ctx context.Context, role *models.Role) error
	UpdateRole(ctx context.Context, role models.Role) error
	DeleteRole(ctx context.Context, id uint) error
}

type RoleRepository struct {
	db *gorm.DB
}

var roleAttrFields = []string{"id", "name", "description"}

func NewRoleRepository(db *gorm.DB) RoleRepositoryInterface {
	return &RoleRepository{db: db}
}

// GetAllRoles implements [RoleRepositoryInterface].
func (r *RoleRepository) GetAllRoles(ctx context.Context, filter role.RoleFilterSearch) ([]models.Role, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Role{})

	if filter.HasSearch() {
		search := "%" + filter.Search + "%"
		query = query.Where("name ILIKE ?", search)
	}

	if !filter.NeedFullData {
		query = query.
			Limit(filter.Limit).
			Offset(filter.Offset())
	}

	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		logger.FailIfError(1, err)
		return nil, 0, err
	}

	modelRoles := []models.Role{}
	if err := query.
		Select(roleAttrFields).
		Order(filter.Order()).
		Find(&modelRoles).Error; err != nil {
		logger.FailIfError(2, err)
		return nil, 0, err
	}

	return modelRoles, totalRecords, nil
}

// GetRoleByID implements [RoleRepositoryInterface].
func (r *RoleRepository) GetRoleByID(ctx context.Context, id uint, additional role.AdditionalResponse) (*models.Role, error) {
	roleModel := &models.Role{}
	query := r.db.WithContext(ctx).
		Select(roleAttrFields).
		Model(&models.Role{})

	if additional.NeedDetailPermission {
		query = query.Preload("Permissions", func(db *gorm.DB) *gorm.DB {
			return db.Select(permissionAttrFields)
		})
	}

	if additional.NeedDetailMenu {
		query = query.Preload("Menus", func(db *gorm.DB) *gorm.DB {
			return db.Select(menuAttrFields)
		})
	}

	if err := query.First(roleModel, id).Error; err != nil {
		logger.FailIfError(1, err)
		return nil, err
	}

	return roleModel, nil
}

// GetRolesByIDs implements [RoleRepositoryInterface].
func (r *RoleRepository) GetRolesByIDs(ctx context.Context, ids []uint, additional role.AdditionalResponse) ([]models.Role, error) {
	roles := []models.Role{}
	if len(ids) == 0 {
		return roles, nil
	}

	if err := r.db.WithContext(ctx).
		Select(roleAttrFields).
		Where("id IN ?", ids).
		Find(&roles).Error; err != nil {
		logger.FailIfError(1, err)
		return nil, err
	}

	if additional.NeedDetailPermission {
		for i := range roles {
			if err := r.db.WithContext(ctx).
				Model(&roles[i]).
				Association("Permissions").
				Find(&roles[i].Permissions); err != nil {
				logger.FailIfError(2, err)
				return nil, err
			}
		}
	}

	if additional.NeedDetailMenu {
		for i := range roles {
			if err := r.db.WithContext(ctx).
				Model(&roles[i]).
				Association("Menus").
				Find(&roles[i].Menus); err != nil {
				logger.FailIfError(3, err)
				return nil, err
			}
		}
	}

	return roles, nil
}

// CreateRole implements [RoleRepositoryInterface].
func (r *RoleRepository) CreateRole(ctx context.Context, role *models.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

// UpdateRole implements [RoleRepositoryInterface].
func (r *RoleRepository) UpdateRole(ctx context.Context, role models.Role) error {
	result := r.db.WithContext(ctx).Model(&models.Role{}).Where("id = ?", role.ID).Updates(models.Role{
		Name:        role.Name,
		Description: role.Description,
	})

	if err := logger.FailIfError(1, result.Error); err != nil {
		return err
	}

	if err := logger.FailIfRowsAffectedZero(2, result.RowsAffected, zap.Uint("id", role.ID)); err != nil {
		return err
	}

	return nil
}

// DeleteRole implements [RoleRepositoryInterface].
func (r *RoleRepository) DeleteRole(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&models.Role{}, id)
	if err := logger.FailIfError(1, result.Error); err != nil {
		return err
	}

	if err := logger.FailIfRowsAffectedZero(2, result.RowsAffected, zap.Uint("id", id)); err != nil {
		return err
	}

	return nil
}
