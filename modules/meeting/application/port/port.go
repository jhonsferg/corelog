// Package port declares the boundaries of the meeting use cases: the inbound Service used by the HTTP adapter and the
// outbound ports implemented by the PostgreSQL and media adapters.
package port

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

// ErrSlugTaken is returned by CreateRoom when the slug already exists. The use case draws another slug.
var ErrSlugTaken = errors.New("meeting: slug taken")

// RoomListLimit is the largest number of rooms one listing answers.
const RoomListLimit = 100

// ErrBusy is returned when a concurrent change of the same room made the operation unsafe to repeat. The client
// retries. The domain error catalogue turns it into a conflict.
var ErrBusy = errors.New("meeting: room is changing, retry")

// ParticipantRow is a participant with the name shown to the others (the account name, or the guest name).
type ParticipantRow struct {
	domain.Participant
	Name string
}

// LobbyRequestRow is a lobby request with the name shown to the host (the account name, or the guest name).
type LobbyRequestRow struct {
	domain.LobbyRequest
	Name string
}

// Repository stores rooms, sessions, participants, invitations and lobby requests. Methods join the transaction
// bound to the context, if any. Methods that look up a row return domain.ErrNotFound when it does not exist.
type Repository interface {
	// LinksInOrganization reports whether the project and the calendar event, when given, belong to the organization.
	LinksInOrganization(ctx context.Context, orgID uuid.UUID, projectID, eventID *uuid.UUID) (bool, error)
	// CreateRoom inserts a room; ErrSlugTaken when its slug exists.
	CreateRoom(ctx context.Context, r *domain.Room) error
	// RoomBySlug returns the room with the slug (case-insensitive).
	RoomBySlug(ctx context.Context, slug string) (*domain.Room, error)
	// RoomByID returns the room with the id.
	RoomByID(ctx context.Context, id uuid.UUID) (*domain.Room, error)
	// ListRooms returns the rooms of an organization that have not ended and are not expired at now, newest first,
	// at most limit of them.
	ListRooms(ctx context.Context, orgID uuid.UUID, now time.Time, limit int) ([]domain.Room, error)
	// SaveRoom writes the mutable fields of the room: lock, passcode counters, end instant.
	SaveRoom(ctx context.Context, r *domain.Room) error
	// IsMember reports whether user belongs to the organization and the organization is not deleted.
	IsMember(ctx context.Context, organizationID, userID uuid.UUID) (bool, error)
	// UserName returns the display name of an account.
	UserName(ctx context.Context, userID uuid.UUID) (string, error)
	// InvitationRole returns the role of an invitation row of a user, and false when there is none.
	InvitationRole(ctx context.Context, roomID, userID uuid.UUID) (domain.Role, bool, error)
	// UpsertUserInvitation sets the role of a user in a room, creating the invitation row when needed.
	UpsertUserInvitation(ctx context.Context, roomID, userID uuid.UUID, role domain.Role) error

	// OpenSession returns the open session of a room, or nil when none is open.
	OpenSession(ctx context.Context, roomID uuid.UUID) (*domain.Session, error)
	// CreateSession inserts a session. ErrBusy when another session of the room is open.
	CreateSession(ctx context.Context, s domain.Session) error
	// CloseSession sets the end instant and reason of a session.
	CloseSession(ctx context.Context, sessionID uuid.UUID, at time.Time, reason string) error
	// SetPeak stores the largest number of simultaneous participants seen in the session.
	SetPeak(ctx context.Context, sessionID uuid.UUID, count int) error

	// CreateParticipant inserts a participant.
	CreateParticipant(ctx context.Context, p domain.Participant) error
	// ParticipantInRoom returns a participant of a room, or domain.ErrNotFound.
	ParticipantInRoom(ctx context.Context, roomID, participantID uuid.UUID) (domain.Participant, error)
	// SetParticipantRole stores a new role.
	SetParticipantRole(ctx context.Context, participantID uuid.UUID, role domain.Role) error
	// MarkJoined sets joined_at when it is empty. It ignores unknown ids.
	MarkJoined(ctx context.Context, participantID uuid.UUID, at time.Time) error
	// MarkLeft sets left_at when it is empty. It ignores unknown ids.
	MarkLeft(ctx context.Context, participantID uuid.UUID, at time.Time) error
	// ActiveParticipants lists the participants of a session that have not left, oldest first, with names.
	ActiveParticipants(ctx context.Context, sessionID uuid.UUID) ([]ParticipantRow, error)
	// LeaveAll sets left_at of every participant of the session that has not left.
	LeaveAll(ctx context.Context, sessionID uuid.UUID, at time.Time) error

	// CreateLobbyRequest inserts a lobby request.
	CreateLobbyRequest(ctx context.Context, req domain.LobbyRequest) error
	// LobbyByTicketHash returns the request whose ticket hash matches.
	LobbyByTicketHash(ctx context.Context, ticketHash string) (*domain.LobbyRequest, error)
	// LobbyInRoom returns a request of a room by id.
	LobbyInRoom(ctx context.Context, roomID, requestID uuid.UUID) (*domain.LobbyRequest, error)
	// SaveLobbyRequest writes status, decision and consumption fields.
	SaveLobbyRequest(ctx context.Context, req *domain.LobbyRequest) error
	// ConsumeLobbyRequest sets consumed_at when the request is admitted and not yet consumed. It reports false when
	// the ticket was already used, which makes two joins with one ticket mutually exclusive.
	ConsumeLobbyRequest(ctx context.Context, requestID uuid.UUID, at time.Time) (bool, error)
	// PendingLobby lists the pending requests of a room, oldest first, with the name shown to the host.
	PendingLobby(ctx context.Context, roomID uuid.UUID) ([]LobbyRequestRow, error)
}

// Transactions runs a unit of work in one database transaction.
type Transactions interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Events publishes domain events in the transaction bound to the context. The event is stored with the data change
// it describes, so both commit or roll back together.
type Events interface {
	Publish(ctx context.Context, e Event) error
}

// Event is one domain event as the use cases describe it. Payloads carry identifiers and states, never personal data
// beyond the ids.
type Event struct {
	Type       string
	EntityType string
	EntityID   *uuid.UUID
	ActorID    *uuid.UUID
	OrgID      *uuid.UUID
	Payload    map[string]any
}

// Clock supplies the current instant. It is injected so that the tests control the time.
type Clock interface {
	Now() time.Time
}

// MediaProvider is the media server port. Implementations never leak their SDK types. Identities are the ids of the
// participants; room names are the ids of the rooms.
type MediaProvider interface {
	// SignalURL returns the address the clients connect to.
	SignalURL() string
	// EnsureRoom creates the media room when it does not exist. It is idempotent.
	EnsureRoom(ctx context.Context, room string, maxParticipants int) error
	// IssueToken signs a join token for identity with the grant, valid for ttl.
	IssueToken(ctx context.Context, t TokenRequest) (string, error)
	// UpdateGrant replaces the permissions of a connected participant.
	UpdateGrant(ctx context.Context, room, identity string, grant domain.MediaGrant) error
	// RemoveParticipant disconnects a participant.
	RemoveParticipant(ctx context.Context, room, identity string) error
	// MuteTrack mutes or unmutes the published track of a source.
	MuteTrack(ctx context.Context, room, identity string, source domain.TrackSource, muted bool) error
	// ListConnected returns the identities currently connected to a room.
	ListConnected(ctx context.Context, room string) ([]string, error)
	// DeleteRoom ends the media room and disconnects everyone in it.
	DeleteRoom(ctx context.Context, room string) error
	// ParseWebhook verifies the signature of a webhook body and returns the event it carries.
	ParseWebhook(body []byte, authorization string) (MediaEvent, error)
}

// TokenRequest describes one join token.
type TokenRequest struct {
	Room     string
	Identity string
	Name     string
	Grant    domain.MediaGrant
	TTL      time.Duration
}

// Media event kinds the use cases act on. Other kinds are reported as MediaEventOther.
const (
	MediaRoomStarted       = "room_started"
	MediaRoomFinished      = "room_finished"
	MediaParticipantJoined = "participant_joined"
	MediaParticipantLeft   = "participant_left"
	MediaEventOther        = "other"
)

// MediaEvent is a verified webhook event. At is the instant the media server reports.
type MediaEvent struct {
	ID       string
	Kind     string
	Room     string
	Identity string
	At       time.Time
}

// CreateRoomInput is a request to create a room.
type CreateRoomInput struct {
	OrganizationID  uuid.UUID
	Kind            domain.Kind
	Title           string
	StartsAt        *time.Time
	EndsAt          *time.Time
	LobbyPolicy     domain.LobbyPolicy
	GuestPolicy     domain.GuestPolicy
	Passcode        string
	Locked          bool
	MaxParticipants int
	ProjectID       *uuid.UUID
	CalendarEventID *uuid.UUID
}

// RoomView is a room as the authenticated API returns it.
type RoomView struct {
	Room    domain.Room
	Status  domain.Status
	JoinURL string
}

// Preflight is the public view of a room: the only data a link visitor sees before joining.
type Preflight struct {
	Title            string
	Kind             domain.Kind
	Status           domain.Status
	RequiresLogin    bool
	RequiresPasscode bool
	AcceptsGuests    bool
	LobbyRequired    bool
}

// JoinResult is the outcome of a join. When Pending is true the person waits: Ticket and RequestID identify the lobby
// request, and no token is issued. Otherwise Token, SignalURL and ParticipantID are set.
type JoinResult struct {
	Pending       bool
	RequestID     uuid.UUID
	Ticket        string
	Token         string
	SignalURL     string
	ParticipantID uuid.UUID
	ExpiresAt     time.Time
}

// KnockInput is the request of a link visitor to enter a room.
type KnockInput struct {
	Name     string
	Passcode string
}

// KnockResult is the lobby request created by a knock. The ticket is shown once and never stored in clear.
type KnockResult struct {
	RequestID uuid.UUID
	Ticket    string
	Status    domain.LobbyStatus
}

// LobbyView is the state of a lobby request seen by its holder.
type LobbyView struct {
	Status domain.LobbyStatus
}

// ParticipantView is a participant as moderators see it.
type ParticipantView struct {
	ID        uuid.UUID
	Name      string
	Role      domain.Role
	IsGuest   bool
	JoinedAt  *time.Time
	Connected bool
}

// MuteRequest asks to mute the published track of one source. The service accepts only the known sources.
type MuteRequest struct {
	Source domain.TrackSource
}

// Service is the inbound port of the meeting use cases. Actor is the account of the authenticated caller; guest
// methods take no actor.
type Service interface {
	CreateRoom(ctx context.Context, actor uuid.UUID, in CreateRoomInput) (RoomView, error)
	ListRooms(ctx context.Context, actor, orgID uuid.UUID) ([]RoomView, error)
	Preflight(ctx context.Context, slug string) (Preflight, error)
	Join(ctx context.Context, actor uuid.UUID, slug string) (JoinResult, error)
	Knock(ctx context.Context, slug string, in KnockInput) (KnockResult, error)
	LobbyStatus(ctx context.Context, slug, ticket string) (LobbyView, error)
	CancelLobby(ctx context.Context, slug, ticket string) error
	LobbyJoin(ctx context.Context, slug, ticket string) (JoinResult, error)
	Decide(ctx context.Context, actor uuid.UUID, slug string, requestID uuid.UUID, admit bool) error
	LobbyRequests(ctx context.Context, actor uuid.UUID, slug string) ([]LobbyRequestRow, error)
	Participants(ctx context.Context, actor uuid.UUID, slug string) ([]ParticipantView, error)
	ChangeRole(ctx context.Context, actor uuid.UUID, slug string, participantID uuid.UUID, role domain.Role) error
	Mute(ctx context.Context, actor uuid.UUID, slug string, participantID uuid.UUID, req MuteRequest) error
	Remove(ctx context.Context, actor uuid.UUID, slug string, participantID uuid.UUID) error
	SetLocked(ctx context.Context, actor uuid.UUID, slug string, locked bool) error
	End(ctx context.Context, actor uuid.UUID, slug string) error
	HandleWebhook(ctx context.Context, body []byte, authorization string) error
}
