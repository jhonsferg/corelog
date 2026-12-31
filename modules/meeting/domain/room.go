package domain

import (
	"time"

	"github.com/google/uuid"
)

// Kind is the type of a room.
type Kind string

const (
	KindInstant    Kind = "instant"
	KindScheduled  Kind = "scheduled"
	KindPersistent Kind = "persistent"
)

// Valid reports whether k is a known room kind.
func (k Kind) Valid() bool {
	switch k {
	case KindInstant, KindScheduled, KindPersistent:
		return true
	}
	return false
}

// LobbyPolicy decides which people wait in the lobby before they join.
type LobbyPolicy string

const (
	// LobbyEveryoneWaits makes every person except host and cohost wait.
	LobbyEveryoneWaits LobbyPolicy = "everyone_waits"
	// LobbyOrgSkips lets organization members join directly and makes guests wait. It is the default.
	LobbyOrgSkips LobbyPolicy = "org_skips"
	// LobbyOpen lets everyone join directly. The creator must choose it explicitly.
	LobbyOpen LobbyPolicy = "open"
)

// Valid reports whether p is a known lobby policy.
func (p LobbyPolicy) Valid() bool {
	switch p {
	case LobbyEveryoneWaits, LobbyOrgSkips, LobbyOpen:
		return true
	}
	return false
}

// GuestPolicy decides who may ask to enter a room.
type GuestPolicy string

const (
	// GuestNone admits only signed-in members.
	GuestNone GuestPolicy = "none"
	// GuestLink admits anyone with the link through the lobby.
	GuestLink GuestPolicy = "link"
	// GuestInvitedOnly admits only people with an invitation row.
	GuestInvitedOnly GuestPolicy = "invited_only"
)

// Valid reports whether g is a known guest policy.
func (g GuestPolicy) Valid() bool {
	switch g {
	case GuestNone, GuestLink, GuestInvitedOnly:
		return true
	}
	return false
}

// Status is the public state of a room, as the preflight reports it.
type Status string

const (
	StatusOpen    Status = "open"
	StatusLocked  Status = "locked"
	StatusEnded   Status = "ended"
	StatusExpired Status = "expired"
)

// ScheduledEarlyEntry is how long before its start a scheduled room accepts participants.
const ScheduledEarlyEntry = 15 * time.Minute

// Room is the durable identity of a meeting. The media server room is named after its ID.
type Room struct {
	ID                  uuid.UUID
	OrganizationID      uuid.UUID
	Slug                string
	Kind                Kind
	Title               string
	OwnerID             uuid.UUID
	CalendarEventID     *uuid.UUID
	ProjectID           *uuid.UUID
	LobbyPolicy         LobbyPolicy
	GuestPolicy         GuestPolicy
	PasscodeHash        string
	PasscodeFailures    int
	PasscodeLockedUntil *time.Time
	Locked              bool
	MaxParticipants     int
	StartsAt            *time.Time
	ExpiresAt           *time.Time
	EndedAt             *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// HasPasscode reports whether the room requires a passcode.
func (r *Room) HasPasscode() bool { return r.PasscodeHash != "" }

// Ended reports whether the meeting has been ended explicitly.
func (r *Room) Ended() bool { return r.EndedAt != nil }

// Expired reports whether the room is past its expiry instant at now.
func (r *Room) Expired(now time.Time) bool {
	return r.ExpiresAt != nil && !now.Before(*r.ExpiresAt)
}

// StatusAt returns the public status at now. Ended wins over expired, expired over locked.
func (r *Room) StatusAt(now time.Time) Status {
	switch {
	case r.Ended():
		return StatusEnded
	case r.Expired(now):
		return StatusExpired
	case r.Locked:
		return StatusLocked
	}
	return StatusOpen
}

// CheckEntry reports why a person with role cannot enter the room at now, or nil when the room is open to them.
// It does not evaluate the passcode or the lobby: those are separate steps of the join.
func (r *Room) CheckEntry(now time.Time, role Role) error {
	if r.Ended() {
		return ErrEnded
	}
	if r.Expired(now) {
		return ErrExpired
	}
	if r.Kind == KindScheduled && r.StartsAt != nil && now.Before(r.StartsAt.Add(-ScheduledEarlyEntry)) {
		return ErrNotStarted
	}
	if r.Locked && !role.CanModerate() {
		return ErrLocked
	}
	return nil
}

// PasscodeBlocked reports whether passcode attempts are suspended at now.
func (r *Room) PasscodeBlocked(now time.Time) bool {
	return r.PasscodeLockedUntil != nil && now.Before(*r.PasscodeLockedUntil)
}

// RecordPasscodeFailure counts a wrong passcode. After MaxPasscodeFailures the attempts are suspended for
// PasscodeLockDuration and the counter restarts.
func (r *Room) RecordPasscodeFailure(now time.Time) {
	r.PasscodeFailures++
	if r.PasscodeFailures >= MaxPasscodeFailures {
		until := now.Add(PasscodeLockDuration)
		r.PasscodeLockedUntil = &until
		r.PasscodeFailures = 0
	}
}

// ResetPasscodeFailures clears the counter after a correct passcode.
func (r *Room) ResetPasscodeFailures() {
	r.PasscodeFailures = 0
	r.PasscodeLockedUntil = nil
}

// NeedsLobby reports whether a person with role must wait in the lobby under policy.
func NeedsLobby(policy LobbyPolicy, role Role) bool {
	if role.CanModerate() {
		return false
	}
	switch policy {
	case LobbyOpen:
		return false
	case LobbyOrgSkips:
		return role == RoleGuest
	default:
		return true
	}
}

// CanGuestKnock reports whether a person who is not signed in may ask to enter. The error names the reason.
func (r *Room) CanGuestKnock() error {
	switch r.GuestPolicy {
	case GuestNone:
		return ErrLoginRequired
	case GuestInvitedOnly:
		return ErrInvitationRequired
	}
	return nil
}
