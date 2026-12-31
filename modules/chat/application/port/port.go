// Package port declares what the chat use cases need from the outside world. Adapters implement these interfaces; the
// use cases never see SQL or HTTP types.
package port

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jhonsferg/corelog/platform/apperror"

	"github.com/jhonsferg/corelog/modules/chat/domain"
)

// ErrNotFound is returned by Store lookups that match no row in the actor's organization.
var ErrNotFound = apperror.New(apperror.KindNotFound, "No encontrado")

// ErrDuplicate is returned by inserts that violate a unique key of the chat schema (a second direct conversation for
// the same pair, a channel name taken, an idempotency key reused by the same author).
var ErrDuplicate = apperror.New(apperror.KindConflict, "Ya existe")

// UserRef is the public identity of a user as the chat shows it.
type UserRef struct {
	ID   uuid.UUID
	Name string
}

// ConversationView is a conversation with the state of the actor in it.
type ConversationView struct {
	Conversation domain.Conversation
	Membership   domain.Membership
	UnreadCount  int64
	MentionCount int64
}

// MemberView is an active member with the name shown in the conversation.
type MemberView struct {
	Membership domain.Membership
	Name       string
}

// MessageRow is a message with the name of its author.
type MessageRow struct {
	Message    domain.Message
	AuthorName string
}

// ReactionCount aggregates the reactions of one emoji on one message.
type ReactionCount struct {
	Emoji string
	Count int
	Me    bool
}

// MessageQuery pages messages by seq. Exactly one of BeforeSeq and AfterSeq may be set; neither means the newest.
type MessageQuery struct {
	BeforeSeq *int64
	AfterSeq  *int64
	Limit     int
}

// MentionRow is one unread mention for the mentions inbox.
type MentionRow struct {
	ConversationID   uuid.UUID
	ConversationName string
	MessageID        uuid.UUID
	Seq              int64
	AuthorName       string
	CreatedAt        time.Time
}

// Store is the persistence port. Methods that write run inside the transaction of Transact when the context carries
// one; the adapter reads the transaction from the context.
type Store interface {
	// Transact runs fn in one database transaction; a nested call reuses the outer one.
	Transact(ctx context.Context, fn func(ctx context.Context) error) error

	// Directory: read-only lookups of the monolith tables (users, organizations, teams, projects).
	OrgRole(ctx context.Context, orgID, userID uuid.UUID) (domain.OrgRole, bool, error)
	ActiveUsers(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]UserRef, error)
	TeamMember(ctx context.Context, orgID, teamID, userID uuid.UUID) (bool, error)
	ProjectMember(ctx context.Context, orgID, projectID, userID uuid.UUID) (bool, error)

	// Conversations.
	InsertConversation(ctx context.Context, c domain.Conversation) error
	InsertMemberships(ctx context.Context, ms []domain.Membership) error
	LockConversation(ctx context.Context, orgID, id uuid.UUID) (domain.Conversation, error)
	ConversationByID(ctx context.Context, id uuid.UUID) (domain.Conversation, error)
	FindDirect(ctx context.Context, orgID uuid.UUID, dmKey string) (domain.Conversation, bool, error)
	Membership(ctx context.Context, conversationID, userID uuid.UUID) (*domain.Membership, error)
	ActiveMembers(ctx context.Context, conversationID uuid.UUID) ([]MemberView, error)
	ActiveAmong(ctx context.Context, conversationID uuid.UUID, userIDs []uuid.UUID) ([]uuid.UUID, error)
	// Recipients returns the users that receive the live events of a conversation: its active members who are still
	// active members of the conversation organization.
	Recipients(ctx context.Context, conversationID uuid.UUID) ([]uuid.UUID, error)
	UpdateConversationText(ctx context.Context, conversationID uuid.UUID, name, topic *string, at time.Time) error
	SetArchived(ctx context.Context, conversationID uuid.UUID, at time.Time) error
	UpsertMembership(ctx context.Context, m domain.Membership) error
	MarkLeft(ctx context.Context, conversationID, userID uuid.UUID, at time.Time) error
	SetRole(ctx context.Context, conversationID, userID uuid.UUID, role domain.Role) error
	UpdatePreferences(ctx context.Context, conversationID, userID uuid.UUID, level *domain.NotifyLevel, muted *time.Time, clearMuted bool) error
	ListConversations(ctx context.Context, orgID *uuid.UUID, userID uuid.UUID, afterID *uuid.UUID, limit int) ([]ConversationView, error)
	ListPublicChannels(ctx context.Context, orgID uuid.UUID, query string, limit int) ([]domain.Conversation, error)

	// Messages.
	FindByIdempotency(ctx context.Context, conversationID, authorID uuid.UUID, key string) (*MessageRow, error)
	NextSeq(ctx context.Context, conversationID uuid.UUID) (int64, error)
	InsertMessage(ctx context.Context, m domain.Message) error
	MessageRow(ctx context.Context, conversationID, messageID uuid.UUID) (*MessageRow, error)
	ListMessages(ctx context.Context, conversationID uuid.UUID, q MessageQuery) ([]MessageRow, error)
	ListReplies(ctx context.Context, conversationID, rootID uuid.UUID, afterSeq int64, limit int) ([]MessageRow, error)
	UpdateMessageBody(ctx context.Context, m domain.Message) error
	MarkMessageDeleted(ctx context.Context, m domain.Message) error
	Reactions(ctx context.Context, messageIDs []uuid.UUID, me uuid.UUID) (map[uuid.UUID][]ReactionCount, error)
	AddReaction(ctx context.Context, messageID, userID uuid.UUID, emoji string) (bool, error)
	RemoveReaction(ctx context.Context, messageID, userID uuid.UUID, emoji string) (bool, error)
	UnreadMentions(ctx context.Context, userID uuid.UUID, limit int) ([]MentionRow, error)
	SetLastRead(ctx context.Context, conversationID, userID uuid.UUID, seq int64) (int64, error)
}

// Broadcaster delivers one live event to the open streams of the given users. The payload carries identifiers only;
// clients load the detail through the REST routes. Implementations must not block.
type Broadcaster interface {
	Broadcast(userIDs []uuid.UUID, eventType string, payload map[string]any)
}

// Clock returns the current time. Use cases take it so tests control time.
type Clock func() time.Time

// NewID returns a new identifier. Tests replace it with a deterministic generator.
type NewID func() uuid.UUID
