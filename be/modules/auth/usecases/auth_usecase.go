package usecases

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/access/usecases"
	"harun1804/e-commerce/modules/auth/dtos/auth"
	"harun1804/e-commerce/pkg/hash"
	"harun1804/e-commerce/pkg/jwt"
	"harun1804/e-commerce/pkg/logger"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type AuthUsecaseInterface interface {
	Login(ctx context.Context, req auth.LoginRequest) (*auth.LoginResponse, error)
}

type AuthUsecase struct {
	userUsecase usecases.UserUsecaseInterface
	jwtService   jwt.Service
}

func NewAuthUsecase(
	userUsecase usecases.UserUsecaseInterface,
	jwtService jwt.Service,
) AuthUsecaseInterface {
	return &AuthUsecase{
		userUsecase: userUsecase,
		jwtService:   jwtService,
	}
}

func (a *AuthUsecase) Login(ctx context.Context, req auth.LoginRequest) (*auth.LoginResponse, error) {
	user, err := a.userUsecase.GetUserByUsername(ctx, req.Username)
	if err != nil {
		logger.FailIfError(1, err)
		return nil, ErrInvalidCredentials
	}

	if !hash.CheckPasswordHash(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	token, payload, err := a.jwtService.Generate(user.ID, "abc")
	if err != nil {
		logger.FailIfError(2, err)
		return nil, err
	}

	resp := auth.NewLoginResponse(token, payload.ExpiresAt)
	return &resp, nil
}
