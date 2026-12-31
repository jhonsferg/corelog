package domain

import (
	"time"

	"github.com/google/uuid"
)

// End reasons of a session, as stored in meeting_sessions.end_reason.
const (
	EndByHost  = "ended_by_host"
	EndEmpty   = "empty"
	EndExpired = "expired"
)

// Session is one continuous period of a room with at least one participant.
type Session struct {
	ID               uuid.UUID
	RoomID           uuid.UUID
	StartedAt        time.Time
	EndedAt          *time.Time
	StartedBy        *uuid.UUID
	EndReason        string
	PeakParticipants int
}

// Open reports whether the session has no end instant.
func (s Session) Open() bool { return s.EndedAt == nil }

// Participant is one connection of a person to a session. The ID is the media identity of the connection.
type Participant struct {
	ID         uuid.UUID
	SessionID  uuid.UUID
	UserID     *uuid.UUID
	GuestName  string
	Role       Role
	JoinedAt   *time.Time
	LeftAt     *time.Time
	AdmittedBy *uuid.UUID
}

// Present reports whether the participant has not left.
func (p Participant) Present() bool { return p.LeftAt == nil }

// IsOwnedBy reports whether the participant belongs to user.
func (p Participant) IsOwnedBy(user uuid.UUID) bool {
	return p.UserID != nil && *p.UserID == user
}
