package controllers

import (
	"errors"
	authDto "harun1804/e-commerce/modules/auth/dtos/auth"
	"harun1804/e-commerce/modules/auth/usecases"
	"harun1804/e-commerce/pkg/httpresponse"
	"harun1804/e-commerce/pkg/logger"
	"harun1804/e-commerce/pkg/validator"

	"github.com/gofiber/fiber/v3"
)

type AuthControllerInterface interface {
	Login(c fiber.Ctx) error
	Refresh(c fiber.Ctx) error
	Logout(c fiber.Ctx) error
	LogoutAll(c fiber.Ctx) error
}

type AuthController struct {
	authUsecase usecases.AuthUsecaseInterface
}

func NewAuthController(authUsecase usecases.AuthUsecaseInterface) AuthControllerInterface {
	return &AuthController{
		authUsecase: authUsecase,
	}
}

func (a *AuthController) Login(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	req := authDto.LoginRequest{}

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
	req.IPAddress = c.IP()
	req.UserAgent = c.Get("User-Agent")

	resp, err := a.authUsecase.Login(ctx, req)
	if err != nil {
		logger.FailIfError(3, err)
		if errors.Is(err, usecases.ErrInvalidCredentials) {
			return httpresponse.Unauthorized(c)
		}

		return httpresponse.Error(c, err)
	}

	return httpresponse.Success(c, "Login successfully", resp)
}

// Refresh implements [AuthControllerInterface].
func (a *AuthController) Refresh(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	req := authDto.RefreshTokenRequest{}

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
	req.IPAddress = c.IP()
	req.UserAgent = c.Get("User-Agent")

	resp, err := a.authUsecase.Refresh(ctx, req)
	if err != nil {
		logger.FailIfError(3, err)
		if errors.Is(err, usecases.ErrInvalidCredentials) {
			return httpresponse.Unauthorized(c)
		}

		return httpresponse.Error(c, err)
	}

	return httpresponse.Success(c, "Generate refresh successfully", resp)
}

// Logout implements [AuthControllerInterface].
func (a *AuthController) Logout(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	req := authDto.LogoutRequest{}

	req.UserID = c.Locals("userID").(uint)
	req.SessionID = c.Locals("sessionID").(string)

	err := a.authUsecase.Logout(ctx, req)
	if err != nil {
		logger.FailIfError(1, err)
		if errors.Is(err, usecases.ErrInvalidCredentials) {
			return httpresponse.Unauthorized(c)
		}

		return httpresponse.Error(c, err)
	}

	return httpresponse.Success(c, "Logout successfully", nil)
}

// LogoutAll implements [AuthControllerInterface].
func (a *AuthController) LogoutAll(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	req := authDto.LogoutRequest{}

	req.UserID = c.Locals("userID").(uint)
	req.SessionID = c.Locals("sessionID").(string)

	err := a.authUsecase.LogoutAll(ctx, req)
	if err != nil {
		logger.FailIfError(1, err)
		if errors.Is(err, usecases.ErrInvalidCredentials) {
			return httpresponse.Unauthorized(c)
		}

		return httpresponse.Error(c, err)
	}

	return httpresponse.Success(c, "Logout All successfully", nil)
}
