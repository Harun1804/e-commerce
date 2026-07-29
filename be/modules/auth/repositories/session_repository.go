package repositories

import (
	"context"
	"errors"
	"harun1804/e-commerce/modules/auth/models"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// Redis Hash Fields
	sessionFieldUserID           = "user_id"
	sessionFieldRefreshTokenHash = "refresh_token_hash"
	sessionFieldRevoked          = "revoked"
	sessionFieldCreatedAt        = "created_at"
	sessionFieldLastActivity     = "last_activity"
	sessionFieldRefreshExpiredAt = "refresh_expired_at"
	sessionFieldIPAddress        = "ip_address"
	sessionFieldUserAgent        = "user_agent"
)
type SessionRepositoryInterface interface {
	Create(ctx context.Context, session models.Session, ttl time.Duration) error
	Get(ctx context.Context, sessionID string) (*models.Session, error)
	Update(ctx context.Context, sessionID string, update *SessionUpdate) error
	Delete(ctx context.Context, sessionID string) error
	GetUserSessions(ctx context.Context, userID uint) ([]string, error)
	DeleteUserSession(ctx context.Context, userID uint, sessionID string) error
}

type SessionRepository struct {
	redis *redis.Client
}

func NewSessionRepository(redis *redis.Client) SessionRepositoryInterface {
	return &SessionRepository{
		redis: redis,
	}
}

func (r *SessionRepository) Create(ctx context.Context, session models.Session, ttl time.Duration) error {

	sessionKey := sessionKey(session.ID)
	userSessionKey := userSessionKey(session.UserID)

	values := map[string]interface{}{
		sessionFieldUserID:           session.UserID,
		sessionFieldRefreshTokenHash: session.RefreshTokenHash,
		sessionFieldRevoked:          boolToString(session.Revoked),
		sessionFieldCreatedAt:        session.CreatedAt.Unix(),
		sessionFieldLastActivity:     session.LastActivity.Unix(),
		sessionFieldRefreshExpiredAt: session.RefreshExpiredAt.Unix(),
		sessionFieldIPAddress:        session.IPAddress,
		sessionFieldUserAgent:        session.UserAgent,
	}

	pipe := r.redis.TxPipeline()

	pipe.HSet(ctx, sessionKey, values)
	pipe.Expire(ctx, sessionKey, ttl)

	pipe.SAdd(ctx, userSessionKey, session.ID)

	_, err := pipe.Exec(ctx)

	return err
}

func (r *SessionRepository) Get(ctx context.Context, sessionID string) (*models.Session, error) {

	result, err := r.redis.HGetAll(ctx, sessionKey(sessionID)).Result()
	if err != nil {
		return nil, err
	}

	if len(result) == 0 {
		return nil, redis.Nil
	}

	userID, err := strconv.ParseUint(result[sessionFieldUserID], 10, 64)
	if err != nil {
		return nil, err
	}

	createdAt, err := parseUnix(result[sessionFieldCreatedAt])
	if err != nil {
		return nil, err
	}

	lastActivity, err := parseUnix(result[sessionFieldLastActivity])
	if err != nil {
		return nil, err
	}

	refreshExpiredAt, err := parseUnix(result[sessionFieldRefreshExpiredAt])
	if err != nil {
		return nil, err
	}

	session := &models.Session{
		ID:               sessionID,
		UserID:           uint(userID),
		RefreshTokenHash: result[sessionFieldRefreshTokenHash],
		Revoked:          result[sessionFieldRevoked] == "true",
		CreatedAt:        createdAt,
		LastActivity:     lastActivity,
		RefreshExpiredAt: refreshExpiredAt,
		IPAddress:        result[sessionFieldIPAddress],
		UserAgent:        result[sessionFieldUserAgent],
	}

	return session, nil
}

func (r *SessionRepository) Update(ctx context.Context, sessionID string, update *SessionUpdate) error {
	if update == nil {
		return nil
	}

	if len(update.Values()) == 0 {
		return nil
	}

	return r.redis.HSet(
		ctx,
		sessionKey(sessionID),
		update.Values(),
	).Err()
}

func (r *SessionRepository) Delete(
	ctx context.Context,
	sessionID string,
) error {

	session, err := r.Get(ctx, sessionID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}

		return err
	}

	pipe := r.redis.TxPipeline()

	pipe.Del(ctx, sessionKey(sessionID))

	pipe.SRem(
		ctx,
		userSessionKey(session.UserID),
		sessionID,
	)

	_, err = pipe.Exec(ctx)

	return err
}

func (r *SessionRepository) GetUserSessions(
	ctx context.Context,
	userID uint,
) ([]string, error) {

	return r.redis.SMembers(
		ctx,
		userSessionKey(userID),
	).Result()
}

func (r *SessionRepository) DeleteUserSession(
	ctx context.Context,
	userID uint,
	sessionID string,
) error {

	return r.redis.SRem(
		ctx,
		userSessionKey(userID),
		sessionID,
	).Err()
}

func parseUnix(value string) (time.Time, error) {

	if value == "" {
		return time.Time{}, nil
	}

	unix, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return time.Time{}, err
	}

	return time.Unix(unix, 0), nil
}

func boolToString(value bool) string {

	if value {
		return "true"
	}

	return "false"
}
