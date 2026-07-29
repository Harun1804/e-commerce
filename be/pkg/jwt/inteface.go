package jwt

type Service interface {
	Generate(userID uint, sessionID string) (string, error)
	Parse(token string) (*Payload, error)
}