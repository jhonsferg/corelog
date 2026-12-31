// Package domain holds the business rules of the chat service: conversations, memberships, messages and the
// authorization matrix. It has no infrastructure imports, so every rule is tested without a database.
package domain

import (
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	apperror "github.com/jhonsferg/corelog/platform/apperror"
)

// Kind is the type of a conversation.
type Kind string

const (
	// KindDM is a direct conversation between two users.
	KindDM Kind = "dm"
	// KindGroup is a private conversation of two or more users, with an optional name.
	KindGroup Kind = "group"
	// KindChannel is a named conversation, public or private, optionally linked to a team or a project.
	KindChannel Kind = "channel"
)

// Visibility states who may join a channel. Only channels can be public.
type Visibility string

const (
	// VisibilityPublic lets any organization member join the channel and list it in the directory.
	VisibilityPublic Visibility = "public"
	// VisibilityPrivate restricts the channel to its members.
	VisibilityPrivate Visibility = "private"
)

// Role is the role of a member inside one conversation.
type Role string

const (
	// RoleOwner manages the conversation: name, topic, members (channels) and archiving.
	RoleOwner Role = "owner"
	// RoleMember reads and writes the conversation.
	RoleMember Role = "member"
)

// NotifyLevel is the notification preference of one member.
type NotifyLevel string

const (
	NotifyAll      NotifyLevel = "all"
	NotifyMentions NotifyLevel = "mentions"
	NotifyNone     NotifyLevel = "none"
)

// MembershipSource tells whether a membership was added by hand or follows a team or project.
type MembershipSource string

const (
	SourceManual MembershipSource = "manual"
	SourceSync   MembershipSource = "sync"
)

// MaxGroupMembersOnCreate bounds the members of a group created in one request, the creator included.
const MaxGroupMembersOnCreate = 50

const (
	maxChannelNameRunes = 120
	maxGroupNameRunes   = 120
	maxTopicRunes       = 500
)

// Conversation is one conversation of an organization.
type Conversation struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Kind           Kind
	Name           string
	Topic          string
	Visibility     Visibility
	TeamID         *uuid.UUID
	ProjectID      *uuid.UUID
	DMKey          string
	LastMessageSeq int64
	CreatedBy      uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ArchivedAt     *time.Time
}

// Archived reports whether the conversation accepts no new messages and no membership changes.
func (c Conversation) Archived() bool { return c.ArchivedAt != nil }

// Membership is the row that ties a user to a conversation. A left membership stays in the table with LeftAt set.
type Membership struct {
	ConversationID uuid.UUID
	UserID         uuid.UUID
	Role           Role
	Source         MembershipSource
	NotifyLevel    NotifyLevel
	MutedUntil     *time.Time
	LastReadSeq    int64
	JoinedAt       time.Time
	LeftAt         *time.Time
}

// Active reports whether the user is currently a member.
func (m Membership) Active() bool { return m.LeftAt == nil }

// Muted reports whether notifications of the conversation are silenced at now.
func (m Membership) Muted(now time.Time) bool {
	return m.MutedUntil != nil && m.MutedUntil.After(now)
}

// DMKey returns the key of the direct conversation between two users: the sorted ids joined with a colon. It is
// unique per organization, so the same pair always resolves to the same conversation.
func DMKey(a, b uuid.UUID) (string, error) {
	if a == b {
		return "", apperror.New(apperror.KindValidation, "No puede abrir una conversación directa consigo mismo")
	}
	lo, hi := a.String(), b.String()
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + ":" + hi, nil
}

// NormalizeChannelName trims the name and checks its length and characters. Channel names are required.
func NormalizeChannelName(name string) (string, error) {
	n, err := normalizeName(name, maxChannelNameRunes)
	if err != nil {
		return "", err
	}
	if n == "" {
		return "", apperror.New(apperror.KindValidation, "El nombre del canal es obligatorio")
	}
	return n, nil
}

// NormalizeGroupName trims the optional name of a group.
func NormalizeGroupName(name string) (string, error) {
	return normalizeName(name, maxGroupNameRunes)
}

// NormalizeTopic trims the topic of a channel.
func NormalizeTopic(topic string) (string, error) {
	t := strings.TrimSpace(topic)
	if len([]rune(t)) > maxTopicRunes {
		return "", apperror.New(apperror.KindValidation, "El tema no puede superar 500 caracteres")
	}
	if hasControl(t, false) {
		return "", apperror.New(apperror.KindValidation, "El tema contiene caracteres no permitidos")
	}
	return t, nil
}

// ParseVisibility accepts the two visibility values and defaults to private when empty.
func ParseVisibility(v string) (Visibility, error) {
	switch Visibility(v) {
	case "":
		return VisibilityPrivate, nil
	case VisibilityPublic, VisibilityPrivate:
		return Visibility(v), nil
	default:
		return "", apperror.New(apperror.KindValidation, "La visibilidad debe ser pública o privada")
	}
}

func normalizeName(name string, max int) (string, error) {
	n := strings.TrimSpace(name)
	if len([]rune(n)) > max {
		return "", apperror.New(apperror.KindValidation, "El nombre supera el máximo de caracteres permitido")
	}
	if hasControl(n, false) {
		return "", apperror.New(apperror.KindValidation, "El nombre contiene caracteres no permitidos")
	}
	return n, nil
}

// hasControl reports whether s has a control character. Line breaks and tabs are allowed only when multiline is set.
func hasControl(s string, multiline bool) bool {
	for _, r := range s {
		if r == '\n' || r == '\t' {
			if multiline {
				continue
			}
			return true
		}
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}
