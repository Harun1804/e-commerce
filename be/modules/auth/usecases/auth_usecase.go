package usecases

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/access/usecases"
	authDto "harun1804/e-commerce/modules/auth/dtos/auth"
	"harun1804/e-commerce/pkg/hash"
	jwtHelper "harun1804/e-commerce/pkg/jwt"
	"harun1804/e-commerce/pkg/logger"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type AuthUsecaseInterface interface {
	Login(ctx context.Context, req authDto.LoginRequest) (*authDto.LoginResponse, error)
}

type AuthUsecase struct {
	userUsecase usecases.UserUsecaseInterface
	jwtHelper   jwtHelper.HelperInterface
}

func NewAuthUsecase(
	userUsecase usecases.UserUsecaseInterface,
	jwtHelper jwtHelper.HelperInterface,
) AuthUsecaseInterface {
	return &AuthUsecase{
		userUsecase: userUsecase,
		jwtHelper:   jwtHelper,
	}
}

func (a *AuthUsecase) Login(ctx context.Context, req authDto.LoginRequest) (*authDto.LoginResponse, error) {
	user, err := a.userUsecase.GetUserByUsername(ctx, req.Username)
	if err != nil {
		logger.FailIfError(1, err)
		return nil, ErrInvalidCredentials
	}

	if !hash.CheckPasswordHash(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	token, expiredAt, err := a.jwtHelper.GenerateToken(user.ID)
	if err != nil {
		logger.FailIfError(2, err)
		return nil, err
	}

	resp := authDto.NewLoginResponse(token, expiredAt)
	return &resp, nil
}
