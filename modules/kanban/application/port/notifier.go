package port

import (
	"context"

	"github.com/google/uuid"
)

// Notifier delivers an in-app notification to a user. The notification module provides it.
type Notifier interface {
	Notify(ctx context.Context, userID uuid.UUID, kind, message, link string) error
}
