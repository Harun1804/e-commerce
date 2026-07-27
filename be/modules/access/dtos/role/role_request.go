package role

import "harun1804/e-commerce/pkg/query"

type RoleFilterSearch struct {
	query.BaseFilter
}

type RoleSearchRequest struct {
	Search       string `json:"search" query:"search" validate:"omitempty"`
	Page         int    `json:"page" query:"page" validate:"omitempty,min=1"`
	Limit        int    `json:"limit" query:"limit" validate:"omitempty"`
	SortBy       string `json:"sortBy" query:"sortBy" validate:"omitempty,oneof=id name description created_at updated_at"`
	SortOrder    string `json:"sortOrder" query:"sortOrder" validate:"omitempty,oneof=asc desc"`
	NeedFullData bool   `json:"needFullData" query:"needFullData" validate:"omitempty"`
}

type RoleRequest struct {
	Name          string `json:"name" validate:"required"`
	Description   string `json:"description" validate:"omitempty,max=255"`
	PermissionIds []uint `json:"permissionIds" validate:"required,min=1,dive,required"`
	MenuIds       []uint `json:"menuIds" validate:"required,min=1,dive,required"`
}

type RolePermissionRequest struct {
	PermissionIds []uint `json:"permissionIds" validate:"required,min=1,dive,required"`
}

type MenuRoleRequest struct {
	MenuIds []uint `json:"menuIds" validate:"required,min=1,dive,required"`
}

var roleAllowedSort = map[string]bool{
	"id":          true,
	"name":        true,
	"description": true,
	"created_at":  true,
	"updated_at":  true,
}

func NewRoleFilter(req RoleSearchRequest) RoleFilterSearch {
	filter := RoleFilterSearch{
		BaseFilter: query.BaseFilter{
			Page:         req.Page,
			Limit:        req.Limit,
			SortBy:       req.SortBy,
			SortOrder:    req.SortOrder,
			Search:       req.Search,
			NeedFullData: req.NeedFullData,
		},
	}

	filter.Normalize("id", roleAllowedSort)
	return filter
}
