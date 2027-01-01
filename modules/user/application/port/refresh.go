package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/user/domain"
)

// RefreshTokenRepository persists the refresh tokens of the login sessions.
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *domain.RefreshToken) error
	// FindByHash returns the token with the digest, or domain.ErrRefreshInvalid.
	FindByHash(ctx context.Context, hash string) (*domain.RefreshToken, error)
	// MarkUsed marks an unused token. It reports whether this call did it: of two concurrent rotations one wins.
	MarkUsed(ctx context.Context, id uuid.UUID, now time.Time) (bool, error)
}

// Rotation is a successful refresh: the next token and whose session it renews.
type Rotation struct {
	Token     string
	UserID    uuid.UUID
	SessionID uuid.UUID
}

// RefreshService issues and rotates refresh tokens.
type RefreshService interface {
	// Issue returns the first token of a session that was just opened.
	Issue(ctx context.Context, sessionID uuid.UUID, sessionExpiresAt time.Time) (string, error)
	// Rotate spends a token and returns its successor.
	Rotate(ctx context.Context, raw string) (Rotation, error)
	// Close revokes the session of a token in any state (current, spent or expired), for a sign-out. found is
	// false, with no error, when the token is unknown or its session was already closed.
	Close(ctx context.Context, raw string) (userID, sessionID uuid.UUID, found bool, err error)
}
