package repositories

import (
	"context"
	"harun1804/e-commerce/modules/access/dtos/menu"
	"harun1804/e-commerce/modules/access/models"
	"harun1804/e-commerce/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type MenuRepositoryInterface interface {
	GetAllMenus(ctx context.Context, filter menu.MenuFilterSearch) ([]models.Menu, int64, error)
	GetMenuById(ctx context.Context, id uint) (*models.Menu, error)
	GetMenuByIds(ctx context.Context, ids []uint) ([]models.Menu, error)
	CreateMenu(ctx context.Context, menu models.Menu) error
	UpdateMenu(ctx context.Context, menu models.Menu) error
	DeleteMenu(ctx context.Context, id uint) error
}

type MenuRepository struct {
	db *gorm.DB
}

var menuAttrFields = []string{"id", "parent_id", "name", "slug", "description", "icon", "path", "menu_order"}

func NewMenuRepository(db *gorm.DB) MenuRepositoryInterface {
	return &MenuRepository{db: db}
}

// GetAllMenus implements [MenuRepositoryInterface].
func (m *MenuRepository) GetAllMenus(ctx context.Context, filter menu.MenuFilterSearch) ([]models.Menu, int64, error) {
	query := m.db.WithContext(ctx).Model(&models.Menu{})

	if filter.HasSearch() {
		search := "%" + filter.Search + "%"
		query = query.Where("name ILIKE ?", search)
	}

	if filter.ParentId != nil {
		query = query.Where("parent_id = ?", *filter.ParentId)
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

	modelMenu := []models.Menu{}
	if err := query.
		Select(menuAttrFields).
		Order(filter.Order()).
		Find(&modelMenu).Error; err != nil {
		logger.FailIfError(2, err)
		return nil, 0, err
	}

	return modelMenu, totalRecords, nil
}

// GetMenuById implements [MenuRepositoryInterface].
func (m *MenuRepository) GetMenuById(ctx context.Context, id uint) (*models.Menu, error) {
	menuModel := &models.Menu{}
	if err := m.db.WithContext(ctx).
		Select(menuAttrFields).
		First(menuModel, id).Error; err != nil {
		logger.FailIfError(1, err)
		return nil, err
	}
	return menuModel, nil
}

// GetMenuByIds implements [MenuRepositoryInterface].
func (m *MenuRepository) GetMenuByIds(ctx context.Context, ids []uint) ([]models.Menu, error) {
	menus := []models.Menu{}
	if len(ids) == 0 {
		return menus, nil
	}

	if err := m.db.WithContext(ctx).
		Select(menuAttrFields).
		Where("id IN ?", ids).
		Find(&menus).Error; err != nil {
		logger.FailIfError(1, err)
		return nil, err
	}

	return menus, nil
}

// CreateMenu implements [MenuRepositoryInterface].
func (m *MenuRepository) CreateMenu(ctx context.Context, menu models.Menu) error {
	if err := m.db.WithContext(ctx).Create(&menu).Error; err != nil {
		logger.FailIfError(1, err)
		return err
	}
	return nil
}

// UpdateMenu implements [MenuRepositoryInterface].
func (m *MenuRepository) UpdateMenu(ctx context.Context, menu models.Menu) error {
	result := m.db.WithContext(ctx).Model(&models.Menu{}).Where("id = ?", menu.ID).Select(menuAttrFields).Updates(menu)
	if err := logger.FailIfError(1, result.Error); err != nil {
		return err
	}

	if err := logger.FailIfRowsAffectedZero(2, result.RowsAffected, zap.Uint("id", menu.ID)); err != nil {
		return err
	}

	return nil
}

// DeleteMenu implements [MenuRepositoryInterface].
func (m *MenuRepository) DeleteMenu(ctx context.Context, id uint) error {
	result := m.db.WithContext(ctx).Delete(&models.Menu{}, id)
	if err := logger.FailIfError(1, result.Error); err != nil {
		return err
	}

	if err := logger.FailIfRowsAffectedZero(2, result.RowsAffected, zap.Uint("id", id)); err != nil {
		return err
	}

	return nil
}
