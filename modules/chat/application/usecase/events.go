package usecase

import (
	"context"

	"github.com/google/uuid"
)

// Event type names of the live stream. They are additive by contract: clients ignore the types they do not know.
const (
	EventConversationCreated  = "chat.conversation.created"
	EventConversationUpdated  = "chat.conversation.updated"
	EventConversationArchived = "chat.conversation.archived"
	EventMemberAdded          = "chat.member.added"
	EventMemberRemoved        = "chat.member.removed"
	EventMessageCreated       = "chat.message.created"
	EventMessageEdited        = "chat.message.edited"
	EventMessageDeleted       = "chat.message.deleted"
	EventMentionCreated       = "chat.mention.created"
	EventReactionChanged      = "chat.reaction.changed"
)

// event is one live event collected inside a write. It is fanned out only after the transaction commits, so a rolled
// back write never reaches a stream.
type event struct {
	conversationID uuid.UUID
	typ            string
	payload        map[string]any
	// extra lists users who receive the event although they are no longer members, such as a removed member.
	extra []uuid.UUID
}

// fanout delivers the collected events to the current recipients of each conversation: active members who are still
// members of the organization. A delivery failure is logged and not returned, because the write already committed.
func (s *Service) fanout(ctx context.Context, evs []event) {
	if s.broadcaster == nil {
		return
	}
	for _, e := range evs {
		ids, err := s.store.Recipients(ctx, e.conversationID)
		if err != nil {
			s.log.Warn("chat: recipients lookup failed", "event", e.typ, "error", err)
			continue
		}
		s.broadcaster.Broadcast(uniqueExcept(append(ids, e.extra...), uuid.Nil), e.typ, e.payload)
	}
}

// membersAdded collects one member event per user.
func membersAdded(conversationID uuid.UUID, ids []uuid.UUID) []event {
	out := make([]event, 0, len(ids))
	for _, uid := range ids {
		out = append(out, event{conversationID: conversationID, typ: EventMemberAdded, payload: map[string]any{
			"conversation_id": conversationID.String(), "user_id": uid.String(),
		}})
	}
	return out
}
