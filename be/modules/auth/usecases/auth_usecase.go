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
var ErrUnauthorize = errors.New("Unauthorize")

type AuthUsecaseInterface interface {
	Login(ctx context.Context, req auth.LoginRequest) (*auth.LoginResponse, error)
	Refresh(ctx context.Context, req auth.RefreshTokenRequest) (*auth.LoginResponse, error)
	Logout(ctx context.Context, req auth.LogoutRequest) error
	LogoutAll(ctx context.Context, req auth.LogoutRequest) error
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
	roles, permissions, menus, err := a.userUsecase.GetUserAccessClaims(ctx, user.ID)
	if err != nil {
		logger.FailIfError(2, err)
		return nil, err
	}

	token, payload, err := a.jwtService.Generate(user.ID, sessionID, roles, permissions, menus)
	if err != nil {
		logger.FailIfError(3, err)
		return nil, err
	}

	refreshToken, refreshTokenHash, err := a.refreshToken.Generate()
	if err != nil {
		logger.FailIfError(4, err)
		return nil, err
	}

	session := a.newSession(user.ID, sessionID, refreshTokenHash, req.IPAddress, req.UserAgent)

	err = a.sessionRepo.Create(
		ctx,
		session,
		a.refreshExpiredTime,
	)

	if err != nil {
		logger.FailIfError(5, err)
		return nil, err
	}

	resp := auth.NewLoginResponse(token, refreshToken, payload.ExpiresAt)
	return &resp, nil
}

// Refresh implements [AuthUsecaseInterface].
func (a *AuthUsecase) Refresh(ctx context.Context, req auth.RefreshTokenRequest) (*auth.LoginResponse, error) {
	payload, err := a.jwtService.ParseAllowExpired(req.AccessToken)
	if err != nil {
		logger.FailIfError(1, err)
		return nil, err
	}

	session, err := a.sessionRepo.Get(
		ctx,
		payload.SessionID,
	)

	if err != nil {
		logger.FailIfError(2, err)
		return nil, err
	}

	if session == nil {
		return nil, ErrUnauthorize
	}

	if session.Revoked {
		return nil, ErrUnauthorize
	}

	if !a.refreshToken.Compare(
		req.RefreshToken,
		session.RefreshTokenHash,
	) {
		return nil, ErrUnauthorize
	}

	roles, permissions, menus, err := a.userUsecase.GetUserAccessClaims(ctx, session.UserID)
	if err != nil {
		logger.FailIfError(3, err)
		return nil, err
	}

	accessToken, jwtPayload, err := a.jwtService.Generate(
		session.UserID,
		session.ID,
		roles,
		permissions,
		menus,
	)
	if err != nil {
		logger.FailIfError(4, err)
		return nil, err
	}

	refreshToken,
		refreshTokenHash,
		err := a.refreshToken.Generate()
	if err != nil {
		logger.FailIfError(5, err)
		return nil, err
	}

	now := time.Now()

	update := repositories.NewSessionUpdate().
		SetRefreshTokenHash(refreshTokenHash).
		SetRefreshExpiredAt(now.Add(a.refreshExpiredTime)).
		SetLastActivity(now).
		SetIPAddress(req.IPAddress).
		SetUserAgent(req.UserAgent)

	err = a.sessionRepo.Update(
		ctx,
		session.ID,
		update,
	)
	if err != nil {
		logger.FailIfError(6, err)
		return nil, err
	}

	response := auth.NewLoginResponse(
		accessToken,
		refreshToken,
		jwtPayload.ExpiresAt,
	)

	return &response, nil
}

// Logout implements [AuthUsecaseInterface].
func (a *AuthUsecase) Logout(ctx context.Context, req auth.LogoutRequest) error {
	return a.sessionRepo.Delete(ctx, req.SessionID)
}

// LogoutAll implements [AuthUsecaseInterface].
func (a *AuthUsecase) LogoutAll(ctx context.Context, req auth.LogoutRequest) error {
	sessions, err := a.sessionRepo.GetUserSessions(
		ctx,
		req.UserID,
	)
	if err != nil {
		logger.FailIfError(1, err)
		return err
	}

	for _, sessionID := range sessions {
		if err := a.sessionRepo.Delete(
			ctx,
			sessionID,
		); err != nil {
			logger.FailIfError(2, err)
			return err
		}
	}

	return nil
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
