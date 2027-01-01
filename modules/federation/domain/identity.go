package domain

import (
	"time"

	"github.com/google/uuid"
)

// Identity links a provider account to a user. Its key is the provider and the subject, never the email.
type Identity struct {
	UserID   uuid.UUID
	Provider Provider
	Subject  string
	Email    string
	LinkedAt time.Time
}
