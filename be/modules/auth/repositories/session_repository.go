package repositories

import (
	"context"
	"harun1804/e-commerce/modules/auth/models"
	"time"
)

type SessionRepositoryInterface interface {
	Create(ctx context.Context, session models.Session, ttl time.Duration) error
	Get(ctx context.Context, sessionID string) (*models.Session, error)
	Update(ctx context.Context, sessionID string, update *SessionUpdate) error
	Delete(ctx context.Context, sessionID string) error
	GetUserSessions(ctx context.Context, userID uint) ([]string, error)
	DeleteUserSession(ctx context.Context, userID uint, sessionID string) error
}
