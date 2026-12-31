package domain

import (
	"github.com/google/uuid"
	apperror "github.com/jhonsferg/corelog/platform/apperror"
)

// OrgRole is the role of a user inside the organization (organization_members.role of the monolith).
type OrgRole string

const (
	OrgOwner  OrgRole = "owner"
	OrgAdmin  OrgRole = "admin"
	OrgMember OrgRole = "member"
	OrgGuest  OrgRole = "guest"
)

// Actor is the authenticated user of a request, scoped to the organization the request runs in.
type Actor struct {
	UserID uuid.UUID
	OrgID  uuid.UUID
	Org    OrgRole
}

// Guest reports whether the actor is an external guest of the organization.
func (a Actor) Guest() bool { return a.Org == OrgGuest }

// OrgManager reports whether the actor administers the organization. It grants structural actions only (archiving a
// channel). It never grants access to the content of a conversation the actor does not belong to.
func (a Actor) OrgManager() bool { return a.Org == OrgOwner || a.Org == OrgAdmin }

// The functions below implement the authorization matrix of docs/design.md section 9. They receive the conversation
// and the membership of the actor (nil when the actor is not a member). Callers load them scoped to the actor's
// organization and turn a denial on an unreadable conversation into 404.

// CanRead reports whether the actor may read the messages of the conversation.
func CanRead(m *Membership) bool { return m != nil && m.Active() }

// CanPost reports whether the actor may send a message to the conversation.
func CanPost(c Conversation, m *Membership) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	if c.Archived() {
		return apperror.New(apperror.KindConflict, "La conversación está archivada y no admite mensajes nuevos")
	}
	return nil
}

// CanEditMessage reports whether the actor may edit the message: only its author, and only while it is not deleted.
func CanEditMessage(msg Message, actor Actor, m *Membership) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Mensaje no encontrado")
	}
	if msg.AuthorID != actor.UserID || msg.Kind != MessageUser {
		return apperror.New(apperror.KindForbidden, "Solo el autor puede editar el mensaje")
	}
	if msg.Deleted() {
		return apperror.New(apperror.KindConflict, "El mensaje está eliminado y no se puede editar")
	}
	return nil
}

// CanDeleteMessage reports whether the actor may delete the message: the author always; the owner of a group or a
// channel may also remove messages of others there. Direct conversations have no moderator.
func CanDeleteMessage(c Conversation, msg Message, actor Actor, m *Membership) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Mensaje no encontrado")
	}
	if msg.Deleted() {
		return apperror.New(apperror.KindConflict, "El mensaje ya está eliminado")
	}
	if msg.AuthorID == actor.UserID {
		return nil
	}
	if c.Kind != KindDM && m.Role == RoleOwner {
		return nil
	}
	return apperror.New(apperror.KindForbidden, "No tiene permiso para eliminar este mensaje")
}

// CanReact reports whether the actor may react to messages of the conversation.
func CanReact(c Conversation, m *Membership) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	if c.Archived() {
		return apperror.New(apperror.KindConflict, "La conversación está archivada")
	}
	return nil
}

// CanCreate reports whether an actor of the given organization role may create a conversation of the kind. Guests
// create nothing: they are added to conversations by members.
func CanCreate(kind Kind, actor Actor) error {
	if actor.Guest() {
		return apperror.New(apperror.KindForbidden, "Los invitados no pueden crear conversaciones")
	}
	if kind != KindDM && kind != KindGroup && kind != KindChannel {
		return apperror.New(apperror.KindValidation, "El tipo de conversación no es válido")
	}
	return nil
}

// CanJoinPublic reports whether the actor may join a public channel directly. Guests may not.
func CanJoinPublic(c Conversation, actor Actor) error {
	if c.Kind != KindChannel || c.Visibility != VisibilityPublic {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	if actor.Guest() {
		return apperror.New(apperror.KindForbidden, "Los invitados no pueden unirse a canales públicos")
	}
	if c.Archived() {
		return apperror.New(apperror.KindConflict, "El canal está archivado")
	}
	return nil
}

// CanAddMembers reports whether the actor may add users to the conversation. Direct conversations are fixed. In a
// group any member adds people; in a channel only the owner does. Guests add nobody.
func CanAddMembers(c Conversation, m *Membership, actor Actor) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	if actor.Guest() {
		return apperror.New(apperror.KindForbidden, "Los invitados no pueden añadir miembros")
	}
	if c.Kind == KindDM {
		return apperror.New(apperror.KindConflict, "Una conversación directa tiene siempre dos personas")
	}
	if c.Archived() {
		return apperror.New(apperror.KindConflict, "La conversación está archivada")
	}
	if c.Kind == KindChannel && m.Role != RoleOwner {
		return apperror.New(apperror.KindForbidden, "Solo los propietarios del canal pueden añadir miembros")
	}
	return nil
}

// CanRemoveMember reports whether the actor may remove another member. Only the owner removes people; members leave
// on their own (see CanLeave).
func CanRemoveMember(c Conversation, m *Membership, target uuid.UUID, actor Actor) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	if c.Kind == KindDM {
		return apperror.New(apperror.KindConflict, "No se puede quitar a nadie de una conversación directa")
	}
	if target == actor.UserID {
		return nil
	}
	if m.Role != RoleOwner {
		return apperror.New(apperror.KindForbidden, "Solo los propietarios pueden quitar miembros")
	}
	return nil
}

// CanLeave reports whether the actor may leave the conversation. Direct conversations cannot be left.
func CanLeave(c Conversation, m *Membership) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	if c.Kind == KindDM {
		return apperror.New(apperror.KindConflict, "No se puede salir de una conversación directa")
	}
	return nil
}

// CanRename reports whether the actor may change the name or topic of the conversation: channel owners only.
func CanRename(c Conversation, m *Membership) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	if c.Kind != KindChannel {
		return apperror.New(apperror.KindConflict, "Solo los canales tienen nombre editable")
	}
	if m.Role != RoleOwner {
		return apperror.New(apperror.KindForbidden, "Solo los propietarios del canal pueden editarlo")
	}
	if c.Archived() {
		return apperror.New(apperror.KindConflict, "El canal está archivado")
	}
	return nil
}

// CanArchive reports whether the actor may archive a channel. The owner of the channel may; so may an owner or an
// administrator of the organization, who handles structure but never reads the content. Groups and direct
// conversations are never archived this way.
func CanArchive(c Conversation, m *Membership, actor Actor) error {
	if c.Kind != KindChannel {
		return apperror.New(apperror.KindConflict, "Solo se pueden archivar canales")
	}
	if c.Archived() {
		return apperror.New(apperror.KindConflict, "El canal ya está archivado")
	}
	if CanRead(m) && m.Role == RoleOwner {
		return nil
	}
	if actor.OrgManager() {
		return nil
	}
	if !CanRead(m) && c.Visibility == VisibilityPrivate {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	return apperror.New(apperror.KindForbidden, "No tiene permiso para archivar este canal")
}

// CanMarkRead reports whether the actor may move the read marker of the conversation.
func CanMarkRead(m *Membership) error {
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	return nil
}

// CanSpecialMention reports whether the actor may use @channel or @here. Any active member may, in groups and
// channels; the rules of MentionRules already exclude direct conversations.
func CanSpecialMention(c Conversation, m *Membership, special Special) error {
	if special == "" {
		return nil
	}
	if !CanRead(m) {
		return apperror.New(apperror.KindNotFound, "Conversación no encontrada")
	}
	if c.Kind == KindDM {
		return apperror.New(apperror.KindValidation, "No se pueden usar menciones especiales en una conversación directa")
	}
	return nil
}

// SuccessorOnLeave returns the member who becomes owner when the only owner leaves a group or channel: the oldest
// remaining active member (by join time, then by id). It returns nil when no owner must be replaced.
func SuccessorOnLeave(members []Membership, leaving uuid.UUID) *uuid.UUID {
	var best *Membership
	hasOtherOwner := false
	for i := range members {
		mm := members[i]
		if !mm.Active() || mm.UserID == leaving {
			continue
		}
		if mm.Role == RoleOwner {
			hasOtherOwner = true
		}
		if best == nil || mm.JoinedAt.Before(best.JoinedAt) ||
			(mm.JoinedAt.Equal(best.JoinedAt) && mm.UserID.String() < best.UserID.String()) {
			best = &members[i]
		}
	}
	if hasOtherOwner || best == nil {
		return nil
	}
	id := best.UserID
	return &id
}
