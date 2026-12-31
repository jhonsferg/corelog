package domain

import (
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/apperror"
)

// RefreshToken is a stored refresh token. SessionExpiresAt and UserID come from the session it belongs to.
type RefreshToken struct {
	ID               uuid.UUID
	SessionID        uuid.UUID
	UserID           uuid.UUID
	Hash             string
	CreatedAt        time.Time
	ExpiresAt        time.Time
	SessionExpiresAt time.Time
	UsedAt           *time.Time
}

var (
	// ErrRefreshInvalid covers every token that cannot be used, so the answer does not say why.
	ErrRefreshInvalid = apperror.WithCode(apperror.KindUnauthorized, "auth.refresh_invalid", "La sesión ha caducado; inicia sesión de nuevo")
	// ErrRefreshInProgress answers a token that another request has just rotated: the client retries with the
	// cookie that request received, so it must not be treated as the end of the session.
	ErrRefreshInProgress = apperror.WithCode(apperror.KindConflict, "auth.refresh_in_progress", "La sesión se está renovando; inténtalo de nuevo")
)
