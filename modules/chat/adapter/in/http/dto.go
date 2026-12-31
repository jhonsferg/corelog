package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/application/usecase"
	"github.com/jhonsferg/corelog/modules/chat/domain"
)

// timeLayout is the format of every timestamp of the wire: RFC 3339 with nanoseconds, in UTC.
const timeLayout = time.RFC3339Nano

func formatTime(t time.Time) string { return t.UTC().Format(timeLayout) }

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := formatTime(*t)
	return &s
}

func uuidPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

type membershipDTO struct {
	Role        string  `json:"role"`
	NotifyLevel string  `json:"notify_level"`
	MutedUntil  *string `json:"muted_until"`
	LastReadSeq int64   `json:"last_read_seq"`
	JoinedAt    string  `json:"joined_at"`
}

// conversationDTO is the detail of a conversation seen by one member.
type conversationDTO struct {
	ID             string        `json:"id"`
	OrganizationID string        `json:"organization_id"`
	Kind           string        `json:"kind"`
	Name           string        `json:"name"`
	Topic          string        `json:"topic"`
	Visibility     string        `json:"visibility"`
	TeamID         *string       `json:"team_id"`
	ProjectID      *string       `json:"project_id"`
	LastSeq        int64         `json:"last_seq"`
	UnreadCount    int64         `json:"unread_count"`
	ArchivedAt     *string       `json:"archived_at"`
	CreatedAt      string        `json:"created_at"`
	UpdatedAt      string        `json:"updated_at"`
	Membership     membershipDTO `json:"membership"`
}

// conversationListItemDTO adds the mention count, which only the list computes.
type conversationListItemDTO struct {
	conversationDTO
	MentionCount int64 `json:"mention_count"`
}

type publicChannelDTO struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	Name           string `json:"name"`
	Topic          string `json:"topic"`
	CreatedAt      string `json:"created_at"`
}

type memberDTO struct {
	UserID   string `json:"user_id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	JoinedAt string `json:"joined_at"`
}

type mentionInboxDTO struct {
	ConversationID   string `json:"conversation_id"`
	ConversationName string `json:"conversation_name"`
	MessageID        string `json:"message_id"`
	Seq              int64  `json:"seq"`
	AuthorName       string `json:"author_name"`
	CreatedAt        string `json:"created_at"`
}

type authorDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type mentionDTO struct {
	UserID  *string `json:"user_id"`
	Special *string `json:"special"`
}

type reactionDTO struct {
	Emoji string `json:"emoji"`
	Count int    `json:"count"`
	Me    bool   `json:"me"`
}

// messageDTO is a message. Body is null and Deleted true once the message is removed.
type messageDTO struct {
	ID               string        `json:"id"`
	ConversationID   string        `json:"conversation_id"`
	Seq              int64         `json:"seq"`
	Author           authorDTO     `json:"author"`
	Kind             string        `json:"kind"`
	Body             *string       `json:"body"`
	Deleted          bool          `json:"deleted"`
	ParentID         *string       `json:"parent_id"`
	ThreadReplyCount int           `json:"thread_reply_count"`
	Version          int           `json:"version"`
	EditedAt         *string       `json:"edited_at"`
	CreatedAt        string        `json:"created_at"`
	Mentions         []mentionDTO  `json:"mentions"`
	Reactions        []reactionDTO `json:"reactions"`
}

func toMembershipDTO(m domain.Membership) membershipDTO {
	return membershipDTO{
		Role: string(m.Role), NotifyLevel: string(m.NotifyLevel), MutedUntil: formatTimePtr(m.MutedUntil),
		LastReadSeq: m.LastReadSeq, JoinedAt: formatTime(m.JoinedAt),
	}
}

func toConversationDTO(v port.ConversationView) conversationDTO {
	c := v.Conversation
	return conversationDTO{
		ID: c.ID.String(), OrganizationID: c.OrganizationID.String(), Kind: string(c.Kind), Name: c.Name,
		Topic: c.Topic, Visibility: string(c.Visibility), TeamID: uuidPtr(c.TeamID), ProjectID: uuidPtr(c.ProjectID),
		LastSeq: c.LastMessageSeq, UnreadCount: v.UnreadCount, ArchivedAt: formatTimePtr(c.ArchivedAt),
		CreatedAt: formatTime(c.CreatedAt), UpdatedAt: formatTime(c.UpdatedAt), Membership: toMembershipDTO(v.Membership),
	}
}

func toListItemDTO(v port.ConversationView) conversationListItemDTO {
	return conversationListItemDTO{conversationDTO: toConversationDTO(v), MentionCount: v.MentionCount}
}

func toPublicChannelDTO(c domain.Conversation) publicChannelDTO {
	return publicChannelDTO{
		ID: c.ID.String(), OrganizationID: c.OrganizationID.String(), Name: c.Name, Topic: c.Topic,
		CreatedAt: formatTime(c.CreatedAt),
	}
}

func toMemberDTOs(ms []port.MemberView) []memberDTO {
	out := make([]memberDTO, 0, len(ms))
	for _, m := range ms {
		out = append(out, memberDTO{
			UserID: m.Membership.UserID.String(), Name: m.Name, Role: string(m.Membership.Role),
			JoinedAt: formatTime(m.Membership.JoinedAt),
		})
	}
	return out
}

func toMentionDTOs(rows []port.MentionRow) []mentionInboxDTO {
	out := make([]mentionInboxDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, mentionInboxDTO{
			ConversationID: r.ConversationID.String(), ConversationName: r.ConversationName,
			MessageID: r.MessageID.String(), Seq: r.Seq, AuthorName: r.AuthorName, CreatedAt: formatTime(r.CreatedAt),
		})
	}
	return out
}

// toMessageDTO renders a message view. The body of a deleted message is never returned.
func toMessageDTO(v usecase.MessageView) messageDTO {
	m := v.Row.Message
	var body *string
	if !m.Deleted() {
		b := m.Body
		body = &b
	}
	mentions := make([]mentionDTO, 0, len(m.Mentions))
	for _, mn := range m.Mentions {
		if mn.UserID != nil {
			mentions = append(mentions, mentionDTO{UserID: uuidPtr(mn.UserID)})
			continue
		}
		sp := string(mn.Special)
		mentions = append(mentions, mentionDTO{Special: &sp})
	}
	reactions := make([]reactionDTO, 0, len(v.Reactions))
	for _, r := range v.Reactions {
		reactions = append(reactions, reactionDTO{Emoji: r.Emoji, Count: r.Count, Me: r.Me})
	}
	return messageDTO{
		ID: m.ID.String(), ConversationID: m.ConversationID.String(), Seq: m.Seq,
		Author: authorDTO{ID: m.AuthorID.String(), Name: v.Row.AuthorName}, Kind: string(m.Kind), Body: body,
		Deleted: m.Deleted(), ParentID: uuidPtr(m.ParentID), ThreadReplyCount: m.ThreadReplyCount,
		Version: m.Version, EditedAt: formatTimePtr(m.EditedAt), CreatedAt: formatTime(m.CreatedAt),
		Mentions: mentions, Reactions: reactions,
	}
}

func toMessageDTOs(views []usecase.MessageView) []messageDTO {
	out := make([]messageDTO, 0, len(views))
	for _, v := range views {
		out = append(out, toMessageDTO(v))
	}
	return out
}
