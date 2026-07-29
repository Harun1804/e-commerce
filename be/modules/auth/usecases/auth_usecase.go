package usecases

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/access/usecases"
	"harun1804/e-commerce/modules/auth/dtos/auth"
	"harun1804/e-commerce/modules/auth/models"
	"harun1804/e-commerce/modules/auth/repositories"
	"harun1804/e-commerce/pkg/hash"
	"harun1804/e-commerce/pkg/jwt"
	"harun1804/e-commerce/pkg/logger"
	"harun1804/e-commerce/pkg/token"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type AuthUsecaseInterface interface {
	Login(ctx context.Context, req auth.LoginRequest) (*auth.LoginResponse, error)
}

type AuthUsecase struct {
	userUsecase        usecases.UserUsecaseInterface
	jwtService         jwt.Service
	refreshToken       token.RefreshTokenInterface
	sessionRepo        repositories.SessionRepositoryInterface
	refreshExpiredTime time.Duration
}

func NewAuthUsecase(
	userUsecase usecases.UserUsecaseInterface,
	jwtService jwt.Service,
	refreshToken token.RefreshTokenInterface,
	sessionRepo repositories.SessionRepositoryInterface,
	refreshExpiredTime time.Duration,
) AuthUsecaseInterface {
	return &AuthUsecase{
		userUsecase:        userUsecase,
		jwtService:         jwtService,
		refreshToken:       refreshToken,
		sessionRepo:        sessionRepo,
		refreshExpiredTime: refreshExpiredTime,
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

	sessionID := uuid.NewString()

	token, payload, err := a.jwtService.Generate(user.ID, sessionID)
	if err != nil {
		logger.FailIfError(2, err)
		return nil, err
	}

	refreshToken, refreshTokenHash, err := a.refreshToken.Generate()
	if err != nil {
		logger.FailIfError(3, err)
		return nil, err
	}

	session := a.newSession(user.ID, sessionID, refreshTokenHash, req.IPAddress, req.UserAgent)

	err = a.sessionRepo.Create(
		ctx,
		session,
		a.refreshExpiredTime,
	)

	if err != nil {
		logger.FailIfError(4, err)
		return nil, err
	}

	resp := auth.NewLoginResponse(token, refreshToken, payload.ExpiresAt)
	return &resp, nil
}

func (a *AuthUsecase) newSession(userID uint, sessionID, refreshTokenHash, ipAddress, userAgent string) models.Session {
	return models.Session{
		ID:               sessionID,
		UserID:           userID,
		RefreshTokenHash: refreshTokenHash,
		Revoked:          false,
		CreatedAt:        time.Now(),
		LastActivity:     time.Now(),
		RefreshExpiredAt: time.Now().Add(a.refreshExpiredTime),
		IPAddress:        ipAddress,
		UserAgent:        userAgent,
	}
}
