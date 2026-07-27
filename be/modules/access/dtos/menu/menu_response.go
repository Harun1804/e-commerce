package menu

import "harun1804/e-commerce/modules/access/models"

type MenuResponse struct {
	Id          uint   `json:"id"`
	ParentId    *uint  `json:"parentId"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Icon        string `json:"icon"`
	Path        string `json:"path"`
	MenuOrder   uint   `json:"menuOrder"`
	Description string `json:"description"`
}

type MenuTreeResponse struct {
	Id          uint               `json:"id"`
	ParentId    *uint              `json:"parentId"`
	Name        string             `json:"name"`
	Slug        string             `json:"slug"`
	Icon        string             `json:"icon"`
	Path        string             `json:"path"`
	MenuOrder   uint               `json:"menuOrder"`
	Description string             `json:"description"`
	Childs      []MenuTreeResponse `json:"childs"`
}

func NewMenuResponseList(menu models.Menu) MenuResponse {
	return MenuResponse{
		Id:          menu.ID,
		ParentId:    menu.ParentId,
		Name:        menu.Name,
		Slug:        menu.Slug,
		Icon:        menu.Icon,
		Path:        menu.Path,
		MenuOrder:   menu.MenuOrder,
		Description: menu.Description,
	}
}

func NewMenuResponse(menu *models.Menu) MenuResponse {
	return MenuResponse{
		Id:          menu.ID,
		ParentId:    menu.ParentId,
		Name:        menu.Name,
		Slug:        menu.Slug,
		Icon:        menu.Icon,
		Path:        menu.Path,
		MenuOrder:   menu.MenuOrder,
		Description: menu.Description,
	}
}

func NewMenuTreeResponse(menuModel models.Menu) MenuTreeResponse {
	return MenuTreeResponse{
		Id:          menuModel.ID,
		ParentId:    menuModel.ParentId,
		Name:        menuModel.Name,
		Slug:        menuModel.Slug,
		Icon:        menuModel.Icon,
		Path:        menuModel.Path,
		MenuOrder:   menuModel.MenuOrder,
		Description: menuModel.Description,
		Childs:      []MenuTreeResponse{},
	}
}
