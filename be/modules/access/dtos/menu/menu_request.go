package menu

import "harun1804/e-commerce/pkg/query"

type MenuFilterSearch struct {
	query.BaseFilter
	ParentId *uint `json:"parentId" validate:"omitempty"`
}

type MenuSearchRequest struct {
	Search       string `json:"search" query:"search" validate:"omitempty"`
	Page         int    `json:"page" query:"page" validate:"omitempty,min=1"`
	Limit        int    `json:"limit" query:"limit" validate:"omitempty"`
	SortBy       string `json:"sortBy" query:"sortBy" validate:"omitempty,oneof=id name description created_at updated_at"`
	SortOrder    string `json:"sortOrder" query:"sortOrder" validate:"omitempty,oneof=asc desc"`
	NeedFullData bool   `json:"needFullData" query:"needFullData" validate:"omitempty"`
	ParentId     *uint  `json:"parentId" query:"parentId" validate:"omitempty"`
}

type MenuRequest struct {
	ParentId    *uint  `json:"parentId" validate:"omitempty"`
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"omitempty,max=255"`
	Icon        string `json:"icon" validate:"omitempty"`
	Path        string `json:"path" validate:"omitempty"`
	MenuOrder   uint   `json:"menuOrder" validate:"required"`
}

var menuAllowedSort = map[string]bool{
	"id":          true,
	"name":        true,
	"slug":        true,
	"icon":        true,
	"path":        true,
	"menu_order":  true,
	"description": true,
	"created_at":  true,
	"updated_at":  true,
}

func NewMenuFilter(req MenuSearchRequest) MenuFilterSearch {
	filter := MenuFilterSearch{
		BaseFilter: query.BaseFilter{
			Page:         req.Page,
			Limit:        req.Limit,
			SortBy:       req.SortBy,
			SortOrder:    req.SortOrder,
			Search:       req.Search,
			NeedFullData: req.NeedFullData,
		},
		ParentId: req.ParentId,
	}

	filter.Normalize("id", menuAllowedSort)
	return filter
}
