package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
	apperror "github.com/jhonsferg/corelog/platform/apperror"
)

// MessageKind tells a user message from a system message.
type MessageKind string

const (
	MessageUser   MessageKind = "user"
	MessageSystem MessageKind = "system"
)

const (
	// MaxBodyRunes is the length limit of a message body, in characters.
	MaxBodyRunes = 4000
	// MaxIdempotencyKeyLen bounds the Idempotency-Key header.
	MaxIdempotencyKeyLen = 64
	// MaxMentionUsers bounds the explicit user mentions of one message.
	MaxMentionUsers = 20
	// MaxEmojiLen bounds the reaction key.
	MaxEmojiLen = 32
)

// Special is a group mention that notifies everyone in the conversation.
type Special string

const (
	SpecialChannel Special = "channel"
	SpecialHere    Special = "here"
)

// Mention is one target of a message mention: a user, or a special group.
type Mention struct {
	UserID  *uuid.UUID
	Special Special
}

// Message is one message of a conversation. Deleted messages keep their body in the row (retention, legal hold) but
// callers must not expose it: use Visible.
type Message struct {
	ID               uuid.UUID
	ConversationID   uuid.UUID
	Seq              int64
	AuthorID         uuid.UUID
	Kind             MessageKind
	Body             string
	ParentID         *uuid.UUID
	ThreadReplyCount int
	IdempotencyKey   string
	Version          int
	EditedAt         *time.Time
	DeletedAt        *time.Time
	DeletedBy        *uuid.UUID
	CreatedAt        time.Time
	Mentions         []Mention
}

// Deleted reports whether the message was removed by its author or a moderator.
func (m Message) Deleted() bool { return m.DeletedAt != nil }

// Visible returns the body a reader may see: empty for a deleted message.
func (m Message) Visible() string {
	if m.Deleted() {
		return ""
	}
	return m.Body
}

// IsReply reports whether the message belongs to a thread.
func (m Message) IsReply() bool { return m.ParentID != nil }

// NormalizeBody trims a message body and checks its length and characters. Line breaks and tabs are allowed.
func NormalizeBody(body string) (string, error) {
	b := strings.TrimSpace(body)
	if b == "" {
		return "", apperror.New(apperror.KindValidation, "El mensaje no puede estar vacío")
	}
	if len([]rune(b)) > MaxBodyRunes {
		return "", apperror.New(apperror.KindValidation, "El mensaje supera los 4000 caracteres")
	}
	if hasControl(b, true) {
		return "", apperror.New(apperror.KindValidation, "El mensaje contiene caracteres no permitidos")
	}
	return b, nil
}

// ValidateIdempotencyKey checks the Idempotency-Key header. An empty key means no idempotency and is valid.
func ValidateIdempotencyKey(key string) error {
	if key == "" {
		return nil
	}
	if len(key) > MaxIdempotencyKeyLen {
		return apperror.New(apperror.KindValidation, "La clave de idempotencia supera los 64 caracteres")
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7e {
			return apperror.New(apperror.KindValidation, "La clave de idempotencia solo admite caracteres ASCII visibles")
		}
	}
	return nil
}

// ValidateEmoji checks the reaction key: between one and MaxEmojiLen bytes, without spaces or control characters.
func ValidateEmoji(emoji string) error {
	if emoji == "" || len(emoji) > MaxEmojiLen || strings.ContainsAny(emoji, " \t\n\r") {
		return apperror.New(apperror.KindValidation, "La reacción no es válida")
	}
	return nil
}

// MentionRules validates the mentions of a new message against the kind of conversation. Special groups are allowed
// only in groups and channels, never in direct conversations.
func MentionRules(kind Kind, userIDs []uuid.UUID, special Special) ([]Mention, error) {
	if len(userIDs) > MaxMentionUsers {
		return nil, apperror.New(apperror.KindValidation, "Un mensaje admite como máximo 20 menciones de personas")
	}
	if special != "" && special != SpecialChannel && special != SpecialHere {
		return nil, apperror.New(apperror.KindValidation, "La mención especial no es válida")
	}
	if special != "" && kind == KindDM {
		return nil, apperror.New(apperror.KindValidation, "No se pueden usar menciones especiales en una conversación directa")
	}
	seen := make(map[uuid.UUID]bool, len(userIDs))
	out := make([]Mention, 0, len(userIDs)+1)
	for i := range userIDs {
		id := userIDs[i]
		if seen[id] {
			continue
		}
		seen[id] = true
		idCopy := id
		out = append(out, Mention{UserID: &idCopy})
	}
	if special != "" {
		out = append(out, Mention{Special: special})
	}
	return out, nil
}
