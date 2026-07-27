package user

import "harun1804/e-commerce/pkg/query"

type UserFilterSearch struct {
	query.BaseFilter
}

type UserSearchRequest struct {
	Search       string `json:"search" query:"search" validate:"omitempty"`
	Page         int    `json:"page" query:"page" validate:"omitempty,min=1"`
	Limit        int    `json:"limit" query:"limit" validate:"omitempty"`
	SortBy       string `json:"sortBy" query:"sortBy" validate:"omitempty,oneof=id username created_at updated_at"`
	SortOrder    string `json:"sortOrder" query:"sortOrder" validate:"omitempty,oneof=asc desc"`
	NeedFullData bool   `json:"needFullData" query:"needFullData" validate:"omitempty"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required" validate:"required,min=3,max=100"`
	Password string `json:"password" binding:"required" validate:"required,min=5"`
	RoleIds  []uint `json:"roleIds" validate:"required,min=1,dive,required"`
}

type UpdateUserRequest struct {
	Username string `json:"username" binding:"required" validate:"required,min=3,max=100"`
	Password string `json:"password" binding:"required" validate:"omitempty,min=5"`
	RoleIds  []uint `json:"roleIds" validate:"required,min=1,dive,required"`
}

type UserRoleRequest struct {
	RoleIds []uint `json:"roleIds" validate:"required,dive,required"`
}

var userAllowedSort = map[string]bool{
	"id":         true,
	"username":   true,
	"created_at": true,
	"updated_at": true,
}

func NewUserFilter(req UserSearchRequest) UserFilterSearch {
	filter := UserFilterSearch{
		BaseFilter: query.BaseFilter{
			Page:         req.Page,
			Limit:        req.Limit,
			SortBy:       req.SortBy,
			SortOrder:    req.SortOrder,
			Search:       req.Search,
			NeedFullData: req.NeedFullData,
		},
	}

	filter.Normalize("id", userAllowedSort)
	return filter
}
