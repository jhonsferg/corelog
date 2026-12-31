package domain

import (
	"time"

	"github.com/google/uuid"
)

// LobbyStatus is the state of a request to enter a room.
type LobbyStatus string

const (
	LobbyPending   LobbyStatus = "pending"
	LobbyAdmitted  LobbyStatus = "admitted"
	LobbyDenied    LobbyStatus = "denied"
	LobbyExpired   LobbyStatus = "expired"
	LobbyCancelled LobbyStatus = "cancelled"
)

const (
	// LobbyTTL is how long a request waits for a decision.
	LobbyTTL = 10 * time.Minute
	// AdmitWindow is how long an admitted person has to use the ticket to join.
	AdmitWindow = 5 * time.Minute
)

// LobbyRequest is one request to enter a room while the host decides. The ticket hash is the only credential the
// waiting person holds; it is consumed by the join that follows an admission.
//
// Transitions:
//
//	pending --admit--> admitted --consume--> (ConsumedAt set)
//	pending --deny---> denied
//	pending --cancel-> cancelled
//	pending --time---> expired (derived: EffectiveStatus reports it, the repository stores it on the next write)
type LobbyRequest struct {
	ID          uuid.UUID
	RoomID      uuid.UUID
	UserID      *uuid.UUID
	GuestName   string
	TicketHash  string
	Status      LobbyStatus
	RequestedAt time.Time
	ExpiresAt   time.Time
	DecidedAt   *time.Time
	DecidedBy   *uuid.UUID
	ConsumedAt  *time.Time
}

// NewLobbyRequest builds a pending request that expires LobbyTTL after now.
func NewLobbyRequest(roomID uuid.UUID, userID *uuid.UUID, guestName, ticketHash string, now time.Time) LobbyRequest {
	return LobbyRequest{
		ID:          uuid.New(),
		RoomID:      roomID,
		UserID:      userID,
		GuestName:   guestName,
		TicketHash:  ticketHash,
		Status:      LobbyPending,
		RequestedAt: now,
		ExpiresAt:   now.Add(LobbyTTL),
	}
}

// EffectiveStatus returns the status at now: a pending request past its deadline is expired, and an admitted one past
// its window is expired too.
func (l LobbyRequest) EffectiveStatus(now time.Time) LobbyStatus {
	switch l.Status {
	case LobbyPending:
		if !now.Before(l.ExpiresAt) {
			return LobbyExpired
		}
	case LobbyAdmitted:
		if l.ConsumedAt == nil && l.DecidedAt != nil && now.After(l.DecidedAt.Add(AdmitWindow)) {
			return LobbyExpired
		}
	}
	return l.Status
}

// Admit moves a pending request to admitted by decider.
func (l *LobbyRequest) Admit(decider uuid.UUID, now time.Time) error {
	if err := l.requirePending(now); err != nil {
		return err
	}
	l.Status = LobbyAdmitted
	l.DecidedAt = &now
	l.DecidedBy = &decider
	return nil
}

// Deny moves a pending request to denied by decider.
func (l *LobbyRequest) Deny(decider uuid.UUID, now time.Time) error {
	if err := l.requirePending(now); err != nil {
		return err
	}
	l.Status = LobbyDenied
	l.DecidedAt = &now
	l.DecidedBy = &decider
	return nil
}

// Cancel moves a pending request to cancelled. The waiting person leaves the lobby.
func (l *LobbyRequest) Cancel(now time.Time) error {
	if err := l.requirePending(now); err != nil {
		return err
	}
	l.Status = LobbyCancelled
	return nil
}

// Consume marks an admitted request as used. It fails when the request is not admitted, was already used, or its
// admit window has closed. The repository repeats the check in the same statement, so two joins with one ticket
// cannot both succeed.
func (l *LobbyRequest) Consume(now time.Time) error {
	switch l.EffectiveStatus(now) {
	case LobbyAdmitted:
	case LobbyExpired:
		return ErrLobbyExpired
	case LobbyDenied:
		return ErrLobbyDenied
	default:
		return ErrTicketInvalid
	}
	if l.ConsumedAt != nil {
		return ErrTicketInvalid
	}
	l.ConsumedAt = &now
	return nil
}

func (l *LobbyRequest) requirePending(now time.Time) error {
	switch l.EffectiveStatus(now) {
	case LobbyPending:
		return nil
	case LobbyExpired:
		l.Status = LobbyExpired
		return ErrLobbyExpired
	}
	return ErrLobbyState
}
