package domain

import (
	"time"

	"github.com/google/uuid"
)

// Session is a login session. Its id travels in the jti claim of the token and allows revoking it.
type Session struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	UserAgent  string
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
}

// IsActive says whether the session is still valid at the given instant.
func (s *Session) IsActive(now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.ExpiresAt)
}
