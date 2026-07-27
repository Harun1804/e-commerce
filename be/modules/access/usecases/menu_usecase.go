package usecases

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/access/dtos/menu"
	"harun1804/e-commerce/modules/access/models"
	"harun1804/e-commerce/modules/access/repositories"
	"harun1804/e-commerce/pkg/conv"
	"harun1804/e-commerce/pkg/hierarchy"
	"harun1804/e-commerce/pkg/httpresponse"

	"gorm.io/gorm"
)

type MenuUsecaseInterface interface {
	GetAllMenus(ctx context.Context, filter menu.MenuFilterSearch) ([]models.Menu, int64, error)
	GetMenuTree(ctx context.Context, filter menu.MenuFilterSearch) ([]menu.MenuTreeResponse, error)
	GetMenuByID(ctx context.Context, menuID uint) (*models.Menu, error)
	GetMenusByIDs(ctx context.Context, ids []uint) ([]models.Menu, error)
	CreateMenu(ctx context.Context, menuReq menu.MenuRequest) error
	UpdateMenu(ctx context.Context, menuReq menu.MenuRequest, id uint) error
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

// GetMenuTree implements [MenuUsecaseInterface].
func (m *MenuUsecase) GetMenuTree(ctx context.Context, filter menu.MenuFilterSearch) ([]menu.MenuTreeResponse, error) {
	menus, _, err := m.menuRepo.GetAllMenus(ctx, filter)
	if err != nil {
		return nil, err
	}

	menuResponses := make([]menu.MenuTreeResponse, 0, len(menus))
	for _, menuModel := range menus {
		menuResponses = append(menuResponses, menu.NewMenuTreeResponse(menuModel))
	}

	return hierarchy.BuildTree(
		menuResponses,
		func(item menu.MenuTreeResponse) uint {
			return item.Id
		},
		func(item menu.MenuTreeResponse) *uint {
			return item.ParentId
		},
		func(item *menu.MenuTreeResponse, children []menu.MenuTreeResponse) {
			item.Childs = children
		},
	), nil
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
func (m *MenuUsecase) CreateMenu(ctx context.Context, menuReq menu.MenuRequest) error {
	reqModel := models.Menu{
		Name:        menuReq.Name,
		Description: menuReq.Description,
		Icon:        menuReq.Icon,
		Path:        menuReq.Path,
		MenuOrder:   menuReq.MenuOrder,
	}

	if menuReq.ParentId != nil {
		menu, err := m.GetMenuByID(ctx, *menuReq.ParentId)
		if err != nil {
			return err
		}
		reqModel.ParentId = &menu.ID
	}

	reqModel.Slug = conv.GenerateSlug(menuReq.Name, true)
	if err := m.menuRepo.CreateMenu(ctx, reqModel); err != nil {
		return err
	}

	return nil
}

// UpdateMenu implements [MenuUsecaseInterface].
func (m *MenuUsecase) UpdateMenu(ctx context.Context, menuReq menu.MenuRequest, id uint) error {
	reqModel := models.Menu{
		ID:          id,
		Name:        menuReq.Name,
		Description: menuReq.Description,
		Icon:        menuReq.Icon,
		Path:        menuReq.Path,
		MenuOrder:   menuReq.MenuOrder,
	}

	if menuReq.ParentId != nil {
		menu, err := m.GetMenuByID(ctx, *menuReq.ParentId)
		if err != nil {
			return err
		}
		reqModel.ParentId = &menu.ID
	}

	if menuReq.Name != "" {
		reqModel.Slug = conv.GenerateSlug(menuReq.Name, true)
	}

	err := m.menuRepo.UpdateMenu(ctx, reqModel)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New(httpresponse.NotFoundMessage(m.entity, "id", reqModel.ID))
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
