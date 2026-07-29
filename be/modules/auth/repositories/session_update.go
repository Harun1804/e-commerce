package repositories

import "time"

type SessionUpdate struct {
	values map[string]interface{}
}

func NewSessionUpdate() *SessionUpdate {
	return &SessionUpdate{
		values: make(map[string]interface{}),
	}
}

func (s *SessionUpdate) Values() map[string]interface{} {
	return s.values
}

func (s *SessionUpdate) SetRefreshTokenHash(hash string) *SessionUpdate {
	s.values[sessionFieldRefreshTokenHash] = hash
	return s
}

func (s *SessionUpdate) SetRefreshExpiredAt(expired time.Time) *SessionUpdate {
	s.values[sessionFieldRefreshExpiredAt] = expired.Unix()
	return s
}

func (s *SessionUpdate) SetLastActivity(activity time.Time) *SessionUpdate {
	s.values[sessionFieldLastActivity] = activity.Unix()
	return s
}

func (s *SessionUpdate) SetRevoked(revoked bool) *SessionUpdate {
	s.values[sessionFieldRevoked] = revoked
	return s
}

func (s *SessionUpdate) SetIPAddress(ip string) *SessionUpdate {
	s.values[sessionFieldIPAddress] = ip
	return s
}

func (s *SessionUpdate) SetUserAgent(userAgent string) *SessionUpdate {
	s.values[sessionFieldUserAgent] = userAgent
	return s
}