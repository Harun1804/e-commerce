package jwt

type Service interface {
	Generate(userID uint, sessionID string) (string, *Payload, error)
	Parse(token string) (*Payload, error)
}