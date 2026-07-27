package usecases

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/access/dtos/menu"
	"harun1804/e-commerce/modules/access/models"
	"harun1804/e-commerce/modules/access/repositories"
	"harun1804/e-commerce/pkg/conv"
	"harun1804/e-commerce/pkg/httpresponse"

	"gorm.io/gorm"
)

type MenuUsecaseInterface interface {
	GetAllMenus(ctx context.Context, filter menu.MenuFilterSearch) ([]models.Menu, int64, error)
	GetMenuByID(ctx context.Context, menuID uint) (*models.Menu, error)
	GetMenusByIDs(ctx context.Context, ids []uint) ([]models.Menu, error)
	CreateMenu(ctx context.Context, menu models.Menu) error
	UpdateMenu(ctx context.Context, menu models.Menu) error
	DeleteMenu(ctx context.Context, menuID uint) error
}

type MenuUsecase struct {
	menuRepo repositories.MenuRepositoryInterface
	entity   string
}

func NewMenuUsecase(
	menuRepo repositories.MenuRepositoryInterface,
) MenuUsecaseInterface {
	return &MenuUsecase{
		menuRepo: menuRepo,
		entity:   "Menu",
	}
}

// GetAllMenus implements [MenuUsecaseInterface].
func (m *MenuUsecase) GetAllMenus(ctx context.Context, filter menu.MenuFilterSearch) ([]models.Menu, int64, error) {
	return m.menuRepo.GetAllMenus(ctx, filter)
}

// GetMenuByID implements [MenuUsecaseInterface].
func (m *MenuUsecase) GetMenuByID(ctx context.Context, menuID uint) (*models.Menu, error) {
	menu, err := m.menuRepo.GetMenuById(ctx, menuID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New(httpresponse.NotFoundMessage(m.entity, "id", menuID))
	}
	return menu, err
}

// GetMenusByIDs implements [MenuUsecaseInterface].
func (m *MenuUsecase) GetMenusByIDs(ctx context.Context, ids []uint) ([]models.Menu, error) {
	return m.menuRepo.GetMenuByIds(ctx, ids)
}

// CreateMenu implements [MenuUsecaseInterface].
func (m *MenuUsecase) CreateMenu(ctx context.Context, menu models.Menu) error {
	if menu.ParentId != nil {
		_, err := m.GetMenuByID(ctx, *menu.ParentId)
		return err
	}

	menu.Slug = conv.GenerateSlug(menu.Name, true)
	if err := m.menuRepo.CreateMenu(ctx, menu); err != nil {
		return err
	}

	return nil
}

// UpdateMenu implements [MenuUsecaseInterface].
func (m *MenuUsecase) UpdateMenu(ctx context.Context, menu models.Menu) error {
	if menu.ParentId != nil {
		_, err := m.GetMenuByID(ctx, *menu.ParentId)
		return err
	}

	if menu.Name != "" {
		menu.Slug = conv.GenerateSlug(menu.Name, true)
	}

	err := m.menuRepo.UpdateMenu(ctx, menu)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New(httpresponse.NotFoundMessage(m.entity, "id", menu.ID))
	}

	if err != nil {
		return err
	}

	return nil
}

// DeleteMenu implements [MenuUsecaseInterface].
func (m *MenuUsecase) DeleteMenu(ctx context.Context, menuID uint) error {
	err := m.menuRepo.DeleteMenu(ctx, menuID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New(httpresponse.NotFoundMessage(m.entity, "id", menuID))
	}
	return err
}
