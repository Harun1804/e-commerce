package controllers

import (
	"errors"
	"harun1804/e-commerce/modules/access/dtos/menu"
	"harun1804/e-commerce/modules/access/usecases"
	"harun1804/e-commerce/pkg/httpresponse"
	"harun1804/e-commerce/pkg/logger"
	"harun1804/e-commerce/pkg/validator"
	"harun1804/e-commerce/pkg/conv"

	"github.com/gofiber/fiber/v3"
)

type MenuControllerInterface interface {
	GetAllMenus(c fiber.Ctx) error
	GetMenuTree(c fiber.Ctx) error
	GetMenuByID(c fiber.Ctx) error
	CreateMenu(c fiber.Ctx) error
	UpdateMenu(c fiber.Ctx) error
	DeleteMenu(c fiber.Ctx) error
}

type MenuController struct {
	menuUsecase usecases.MenuUsecaseInterface
	entity      string
}

func NewMenuController(menuUsecase usecases.MenuUsecaseInterface) MenuControllerInterface {
	return &MenuController{
		menuUsecase: menuUsecase,
		entity:      "Menu",
	}
}

// GetAllMenus implements [MenuControllerInterface].
func (m *MenuController) GetAllMenus(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	var searchReq menu.MenuSearchRequest

	if err := c.Bind().Query(&searchReq); err != nil {
		logger.FailIfError(1, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.BadRequest(c, details)
	}

	filter := menu.NewMenuFilter(searchReq)

	Menus, totalData, err := m.menuUsecase.GetAllMenus(ctx, filter)
	if err != nil {
		logger.FailIfError(2, err)
		return httpresponse.Error(c, err)
	}

	var MenuResponses []menu.MenuResponse
	for _, MenuModel := range Menus {
		MenuResp := menu.NewMenuResponseList(MenuModel)
		MenuResponses = append(MenuResponses, MenuResp)
	}

	return httpresponse.SuccessWithPagination(c, httpresponse.FetchMessage(m.entity, true), MenuResponses, searchReq.Page, searchReq.Limit, totalData)
}

// GetMenuTree implements [MenuControllerInterface].
func (m *MenuController) GetMenuTree(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	var searchReq menu.MenuSearchRequest

	if err := c.Bind().Query(&searchReq); err != nil {
		logger.FailIfError(1, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.BadRequest(c, details)
	}

	filter := menu.NewMenuFilter(searchReq)
	filter.NeedFullData = true

	MenuResponses, err := m.menuUsecase.GetMenuTree(ctx, filter)
	if err != nil {
		logger.FailIfError(2, err)
		return httpresponse.Error(c, err)
	}

	return httpresponse.Success(c, httpresponse.FetchMessage(m.entity, true), MenuResponses)
}

// GetMenuByID implements [MenuControllerInterface].
func (m *MenuController) GetMenuByID(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	MenuID := c.Params("id")
	if MenuID == "" {
		logger.FailIfError(1, errors.New("id parameter is required"))
		details := httpresponse.ErrorDetail(errors.New("id parameter is required"))
		return httpresponse.BadRequest(c, details)
	}

	id, err := conv.ParseToUint(MenuID)
	if err != nil {
		logger.FailIfError(2, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.BadRequest(c, details)
	}

	MenuModel, err := m.menuUsecase.GetMenuByID(ctx, id)
	if err != nil {
		logger.FailIfError(3, err)
		return httpresponse.Error(c, err)
	}

	MenuResp := menu.NewMenuResponse(MenuModel)
	return httpresponse.Success(c, httpresponse.FetchMessage(m.entity, true), MenuResp)
}

// CreateMenu implements [MenuControllerInterface].
func (m *MenuController) CreateMenu(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	req := menu.MenuRequest{}

	if err := c.Bind().Body(&req); err != nil {
		logger.FailIfError(1, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.BadRequest(c, details)
	}

	if err := validator.Validate(&req); err != nil {
		logger.FailIfError(2, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.ValidationError(c, details)
	}

	if err := m.menuUsecase.CreateMenu(ctx, req); err != nil {
		logger.FailIfError(3, err)
		return httpresponse.Error(c, err)
	}

	return httpresponse.Success(c, httpresponse.CreateMessage(m.entity, true), nil)
}

// UpdateMenu implements [MenuControllerInterface].
func (m *MenuController) UpdateMenu(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	MenuID := c.Params("id")
	if MenuID == "" {
		logger.FailIfError(1, errors.New("id parameter is required"))
		details := httpresponse.ErrorDetail(errors.New("id parameter is required"))
		return httpresponse.BadRequest(c, details)
	}

	id, err := conv.ParseToUint(MenuID)
	if err != nil {
		logger.FailIfError(2, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.BadRequest(c, details)
	}

	req := menu.MenuRequest{}

	if err := c.Bind().Body(&req); err != nil {
		logger.FailIfError(3, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.BadRequest(c, details)
	}

	if err := validator.Validate(&req); err != nil {
		logger.FailIfError(4, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.ValidationError(c, details)
	}

	if err := m.menuUsecase.UpdateMenu(ctx, req, id); err != nil {
		logger.FailIfError(5, err)
		return httpresponse.Error(c, err)
	}

	return httpresponse.Success(c, httpresponse.UpdateMessage(m.entity, true), nil)
}

// DeleteMenu implements [MenuControllerInterface].
func (m *MenuController) DeleteMenu(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	MenuID := c.Params("id")
	if MenuID == "" {
		logger.FailIfError(1, errors.New("id parameter is required"))
		details := httpresponse.ErrorDetail(errors.New("id parameter is required"))
		return httpresponse.BadRequest(c, details)
	}

	id, err := conv.ParseToUint(MenuID)
	if err != nil {
		logger.FailIfError(2, err)
		details := httpresponse.ErrorDetail(err)
		return httpresponse.BadRequest(c, details)
	}

	if err := m.menuUsecase.DeleteMenu(ctx, id); err != nil {
		logger.FailIfError(3, err)
		return httpresponse.Error(c, err)
	}

	return httpresponse.Success(c, httpresponse.DeleteMessage(m.entity, true), nil)
}
