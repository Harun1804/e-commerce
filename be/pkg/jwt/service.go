package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	jwtgo "github.com/golang-jwt/jwt/v5"
)

type Service interface {
	Generate(userID uint, sessionID string, roles []RoleClaim, permissions []string, menus []MenuClaim) (string, *Payload, error)
	Parse(token string) (*Payload, error)
	ParseAllowExpired(token string) (*Payload, error)
}

type service struct {
	secretKey   []byte
	expiredTime time.Duration
	issuer      string
}

func New(
	secretKey string,
	expiredTime time.Duration,
	issuer string,
) Service {

	return &service{
		secretKey:   []byte(secretKey),
		expiredTime: expiredTime,
		issuer:      issuer,
	}
}

// Generate implements [Service].
func (s *service) Generate(userID uint, sessionID string, roles []RoleClaim, permissions []string, menus []MenuClaim) (string, *Payload, error) {
	now := time.Now()
	expiresAt := now.Add(s.expiredTime)

	c := claims{
		UserID:      userID,
		SessionID:   sessionID,
		Roles:       roles,
		Permissions: permissions,
		Menus:       menus,
	}

	c.RegisteredClaims = jwtgo.RegisteredClaims{
		Issuer:    s.issuer,
		IssuedAt:  jwtgo.NewNumericDate(now),
		NotBefore: jwtgo.NewNumericDate(now),
		ExpiresAt: jwtgo.NewNumericDate(expiresAt),
	}

	token := jwtgo.NewWithClaims(
		jwtgo.SigningMethodHS256,
		c,
	)

	signedToken, err := token.SignedString(s.secretKey)
	if err != nil {
		return "", nil, err
	}

	payload := &Payload{
		UserID:      userID,
		SessionID:   sessionID,
		Roles:       roles,
		Permissions: permissions,
		Menus:       menus,
		ExpiresAt:   expiresAt,
	}

	return signedToken, payload, nil
}

// Parse implements [Service].
func (s *service) Parse(token string) (*Payload, error) {
	c := new(claims)

	parsedToken, err := jwtgo.ParseWithClaims(
		token,
		c,
		func(token *jwtgo.Token) (interface{}, error) {
			method, ok := token.Method.(*jwtgo.SigningMethodHMAC)
			if !ok {
				return nil, errors.New("unexpected signing method")
			}

			if method != jwtgo.SigningMethodHS256 {
				return nil, errors.New("invalid signing method")
			}
			return s.secretKey, nil
		},
		jwtgo.WithIssuer(s.issuer),
	)

	if err != nil {
		return nil, err
	}

	if !parsedToken.Valid {
		return nil, errors.New("invalid token")
	}

	payload := &Payload{
		UserID:      c.UserID,
		SessionID:   c.SessionID,
		Roles:       c.Roles,
		Permissions: c.Permissions,
		Menus:       c.Menus,
	}

	if c.ExpiresAt != nil {
		payload.ExpiresAt = c.ExpiresAt.Time
	}

	return payload, nil
}

// ParseAllowExpired implements [Service].
func (s *service) ParseAllowExpired(token string) (*Payload, error) {
	c := &claims{}

	_, err := jwt.ParseWithClaims(
		token,
		c,
		func(t *jwt.Token) (interface{}, error) {
			return []byte(s.secretKey), nil
		},
		jwt.WithIssuer(s.issuer),
	)

	if err != nil {
		// Hanya abaikan error expired.
		if !errors.Is(err, jwt.ErrTokenExpired) {
			return nil, err
		}
	}

	return &Payload{
		UserID:      c.UserID,
		SessionID:   c.SessionID,
		Roles:       c.Roles,
		Permissions: c.Permissions,
		Menus:       c.Menus,
		ExpiresAt:   c.ExpiresAt.Time,
	}, nil
}
