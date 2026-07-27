package permission

import "harun1804/e-commerce/pkg/query"

type PermissionFilterSearch struct {
	query.BaseFilter
}

type PermissionSearchRequest struct {
	Search       string `json:"search" query:"search" validate:"omitempty"`
	Page         int    `json:"page" query:"page" validate:"omitempty,min=1"`
	Limit        int    `json:"limit" query:"limit" validate:"omitempty"`
	SortBy       string `json:"sortBy" query:"sortBy" validate:"omitempty,oneof=id name description created_at updated_at"`
	SortOrder    string `json:"sortOrder" query:"sortOrder" validate:"omitempty,oneof=asc desc"`
	NeedFullData bool   `json:"needFullData" query:"needFullData" validate:"omitempty"`
}

type PermissionRequest struct {
	Name        string `json:"name" validate:"required"`
	Module      string `json:"module" validate:"required"`
	Description string `json:"description" validate:"omitempty,max=255"`
}

var permissionAllowedSort = map[string]bool{
	"id":          true,
	"name":        true,
	"description": true,
	"created_at":  true,
	"updated_at":  true,
}

func NewPermissionFilter(req PermissionSearchRequest) PermissionFilterSearch {
	filter := PermissionFilterSearch{
		BaseFilter: query.BaseFilter{
			Page:         req.Page,
			Limit:        req.Limit,
			SortBy:       req.SortBy,
			SortOrder:    req.SortOrder,
			Search:       req.Search,
			NeedFullData: req.NeedFullData,
		},
	}

	filter.Normalize("id", permissionAllowedSort)
	return filter
}
