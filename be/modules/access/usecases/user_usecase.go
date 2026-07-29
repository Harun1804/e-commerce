package usecases

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/access/dtos/role"
	"harun1804/e-commerce/modules/access/dtos/user"
	"harun1804/e-commerce/modules/access/models"
	"harun1804/e-commerce/modules/access/repositories"
	"harun1804/e-commerce/pkg/conv"
	"harun1804/e-commerce/pkg/hash"
	"harun1804/e-commerce/pkg/httpresponse"
	"harun1804/e-commerce/pkg/jwt"
	"harun1804/e-commerce/pkg/logger"
	"sort"

	"gorm.io/gorm"
)

type UserUsecaseInterface interface {
	GetAllUsers(ctx context.Context, filter user.UserFilterSearch) ([]models.User, int64, error)
	GetUserByID(ctx context.Context, id uint) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	GetUserAccessClaims(ctx context.Context, id uint) ([]jwt.RoleClaim, []string, []jwt.MenuClaim, error)
	CreateUser(ctx context.Context, req user.CreateUserRequest) error
	UpdateUser(ctx context.Context, req user.UpdateUserRequest, id uint) error
	DeleteUser(ctx context.Context, id uint) error
	AttachRoleToUser(ctx context.Context, userID uint, roleIDs []uint) error
	DetachRoleFromUser(ctx context.Context, userID uint, roleIDs []uint) error
	SyncUserRoles(ctx context.Context, userID uint, roleIDs []uint) error
}

type UserUsecase struct {
	userRepo     repositories.UserRepositoryInterface
	roleUsecase  RoleUsecaseInterface
	roleUserRepo repositories.RoleUserRepositoryInterface
	entity       string
}

func NewUserUsecase(
	userRepo repositories.UserRepositoryInterface,
	roleUsecase RoleUsecaseInterface,
	roleUserRepo repositories.RoleUserRepositoryInterface,
) UserUsecaseInterface {
	return &UserUsecase{
		userRepo:     userRepo,
		roleUsecase:  roleUsecase,
		roleUserRepo: roleUserRepo,
		entity:       "User",
	}
}

// GetAllUsers implements [UserUsecaseInterface].
func (u *UserUsecase) GetAllUsers(ctx context.Context, filter user.UserFilterSearch) ([]models.User, int64, error) {
	return u.userRepo.GetAllUsers(ctx, filter)
}

// GetUserByID implements [UserUsecaseInterface].
func (u *UserUsecase) GetUserByID(ctx context.Context, id uint) (*models.User, error) {
	user, err := u.userRepo.GetUserByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.FailIfError(1, err)
		return nil, errors.New(httpresponse.NotFoundMessage(u.entity, "id", id))
	}
	return user, err
}

// GetUserByUsername implements [UserUsecaseInterface].
func (u *UserUsecase) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	user, err := u.userRepo.GetUserByUsername(ctx, username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.FailIfError(1, err)
		return nil, errors.New(httpresponse.NotFoundMessage(u.entity, "username", username))
	}
	return user, err
}

func (u *UserUsecase) GetUserAccessClaims(ctx context.Context, id uint) ([]jwt.RoleClaim, []string, []jwt.MenuClaim, error) {
	user, err := u.userRepo.GetUserAccessByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.FailIfError(1, err)
		return nil, nil, nil, errors.New(httpresponse.NotFoundMessage(u.entity, "id", id))
	}
	if err != nil {
		return nil, nil, nil, err
	}

	roleSet := map[uint]jwt.RoleClaim{}
	permissionSet := map[string]bool{}
	menuSet := map[uint]jwt.MenuClaim{}
	for _, role := range user.Roles {
		roleSet[role.ID] = jwt.RoleClaim{
			ID:   role.ID,
			Name: role.Name,
		}
		for _, permission := range role.Permissions {
			permissionSet[permission.Slug] = true
		}
		for _, menu := range role.Menus {
			menuSet[menu.ID] = jwt.MenuClaim{
				ID:          menu.ID,
				ParentID:    menu.ParentId,
				Name:        menu.Name,
				Slug:        menu.Slug,
				Icon:        menu.Icon,
				Path:        menu.Path,
				MenuOrder:   menu.MenuOrder,
				Description: menu.Description,
			}
		}
	}

	roles := make([]jwt.RoleClaim, 0, len(roleSet))
	for _, roleClaim := range roleSet {
		roles = append(roles, roleClaim)
	}

	permissions := make([]string, 0, len(permissionSet))
	for permissionSlug := range permissionSet {
		permissions = append(permissions, permissionSlug)
	}

	menus := make([]jwt.MenuClaim, 0, len(menuSet))
	for _, menuClaim := range menuSet {
		menus = append(menus, menuClaim)
	}
	sort.Slice(roles, func(i, j int) bool {
		return roles[i].ID < roles[j].ID
	})
	sort.Strings(permissions)
	sort.Slice(menus, func(i, j int) bool {
		if menus[i].MenuOrder == menus[j].MenuOrder {
			return menus[i].ID < menus[j].ID
		}
		return menus[i].MenuOrder < menus[j].MenuOrder
	})

	return roles, permissions, menus, nil
}

// CreateUser implements [UserUsecaseInterface].
func (u *UserUsecase) CreateUser(ctx context.Context, req user.CreateUserRequest) error {
	reqModel := models.User{
		Username: req.Username,
		Password: req.Password,
	}

	hashedPassword, err := hash.GenerateHashPassword(reqModel.Password)
	if err != nil {
		logger.FailIfError(1, err)
		return err
	}
	reqModel.Password = hashedPassword

	if err := u.userRepo.CreateUser(ctx, reqModel); err != nil {
		return err
	}

	if len(req.RoleIds) > 0 {
		user, err := u.userRepo.GetUserByUsername(ctx, reqModel.Username)
		if err != nil {
			logger.FailIfError(2, err)
			return err
		}
		return u.AttachRoleToUser(ctx, user.ID, req.RoleIds)
	}

	return nil
}

// UpdateUser implements [UserUsecaseInterface].
func (u *UserUsecase) UpdateUser(ctx context.Context, req user.UpdateUserRequest, id uint) error {
	reqModel := models.User{
		ID:       id,
		Username: req.Username,
	}

	if req.Password != "" {
		reqModel.Password = req.Password
	}

	if req.Password != "" {
		hashedPassword, err := hash.GenerateHashPassword(req.Password)
		if err != nil {
			logger.FailIfError(1, err)
			return err
		}
		reqModel.Password = hashedPassword
	}

	err := u.userRepo.UpdateUser(ctx, reqModel)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.FailIfError(2, err)
		return errors.New(httpresponse.NotFoundMessage(u.entity, "id", reqModel.ID))
	}

	if len(req.RoleIds) > 0 {
		if err := u.SyncUserRoles(ctx, reqModel.ID, req.RoleIds); err != nil {
			return err
		}
	}

	return err
}

// DeleteUser implements [UserUsecaseInterface].
func (u *UserUsecase) DeleteUser(ctx context.Context, id uint) error {
	err := u.userRepo.DeleteUser(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.FailIfError(1, err)
		return errors.New(httpresponse.NotFoundMessage(u.entity, "id", id))
	}

	return err
}

// AttachRoleToUser implements [UserUsecaseInterface].
func (u *UserUsecase) AttachRoleToUser(ctx context.Context, userID uint, roleIDs []uint) error {
	if err := u.validateUserRoles(ctx, userID, roleIDs); err != nil {
		return err
	}

	return u.roleUserRepo.AttachRoleUser(ctx, userID, conv.UniqueValues(roleIDs))
}

// DetachRoleFromUser implements [UserUsecaseInterface].
func (u *UserUsecase) DetachRoleFromUser(ctx context.Context, userID uint, roleIDs []uint) error {
	if err := u.validateUserRoles(ctx, userID, roleIDs); err != nil {
		return err
	}

	return u.roleUserRepo.DetachRoleUser(ctx, userID, conv.UniqueValues(roleIDs))
}

// SyncUserRoles makes a user's roles exactly match the provided role IDs.
func (u *UserUsecase) SyncUserRoles(ctx context.Context, userID uint, roleIDs []uint) error {
	if err := u.validateUserRoles(ctx, userID, roleIDs); err != nil {
		return err
	}

	uniqueRoleIDs := conv.UniqueValues(roleIDs)
	existingRoleIDs, err := u.roleUserRepo.GetRoleIDsByUserID(ctx, userID)
	if err != nil {
		return err
	}

	roleIDsToAttach := conv.MissingValues(uniqueRoleIDs, existingRoleIDs)
	roleIDsToDetach := conv.MissingValues(existingRoleIDs, uniqueRoleIDs)

	if err := u.roleUserRepo.AttachRoleUser(ctx, userID, roleIDsToAttach); err != nil {
		return err
	}

	return u.roleUserRepo.DetachRoleUser(ctx, userID, roleIDsToDetach)
}

func (u *UserUsecase) validateUserRoles(ctx context.Context, userID uint, roleIDs []uint) error {
	if _, err := u.GetUserByID(ctx, userID); err != nil {
		return err
	}

	uniqueRoleIDs := conv.UniqueValues(roleIDs)
	additionInfo := role.AdditionalResponse{
		NeedDetailPermission: false,
		NeedDetailMenu:       false,
	}
	roles, err := u.roleUsecase.GetRolesByIDs(ctx, uniqueRoleIDs, additionInfo)
	if err != nil {
		return err
	}

	if len(roles) != len(uniqueRoleIDs) {
		return errors.New(httpresponse.NotFoundMessage("Role", "id", conv.MissingValues(uniqueRoleIDs, extractRoleIDs(roles))))
	}

	return nil
}

func extractRoleIDs(roles []models.Role) []uint {
	ids := make([]uint, 0, len(roles))
	for _, role := range roles {
		ids = append(ids, role.ID)
	}
	return ids
}
