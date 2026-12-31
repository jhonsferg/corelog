package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jhonsferg/corelog/platform/apperror"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/domain"
)

// SendInput is the body of a message send.
type SendInput struct {
	Body           string
	ParentID       *uuid.UUID
	UserIDs        []uuid.UUID
	Special        domain.Special
	IdempotencyKey string
}

// MessageView is a message with its reactions, as the API shows it.
type MessageView struct {
	Row       port.MessageRow
	Reactions []port.ReactionCount
}

// SendResult is the outcome of a send. Replayed is true when an earlier request with the same idempotency key already
// created the message.
type SendResult struct {
	Message  MessageView
	Replayed bool
}

// Send appends a message to a conversation. The seq is assigned in the same transaction, after the conversation row is
// locked, so the order is total and gap-free. A request with a previously used idempotency key returns the stored
// message.
func (s *Service) Send(ctx context.Context, in domain.Actor, conversationID uuid.UUID, req SendInput) (SendResult, error) {
	body, err := domain.NormalizeBody(req.Body)
	if err != nil {
		return SendResult{}, err
	}
	if err := domain.ValidateIdempotencyKey(req.IdempotencyKey); err != nil {
		return SendResult{}, err
	}
	a := in
	c, m, err := s.loadConversation(ctx, &a, conversationID)
	if err != nil {
		return SendResult{}, err
	}
	if err := domain.CanPost(c, m); err != nil {
		return SendResult{}, err
	}
	mentions, err := s.mentionsFor(ctx, c, m, req)
	if err != nil {
		return SendResult{}, err
	}
	if err := s.checkParent(ctx, c.ID, req.ParentID); err != nil {
		return SendResult{}, err
	}

	var result SendResult
	var evs []event
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		locked, err := s.store.LockConversation(ctx, a.OrgID, c.ID)
		if err != nil {
			return err
		}
		if err := domain.CanPost(locked, m); err != nil {
			return err
		}
		if req.IdempotencyKey != "" {
			if prev, err := s.store.FindByIdempotency(ctx, c.ID, a.UserID, req.IdempotencyKey); err != nil {
				return err
			} else if prev != nil {
				if !sameSend(prev.Message, body, req.ParentID) {
					return apperror.New(apperror.KindConflict, "La clave de idempotencia ya se usó con otro contenido")
				}
				result = SendResult{Message: MessageView{Row: *prev}, Replayed: true}
				return nil
			}
		}
		seq, err := s.store.NextSeq(ctx, c.ID)
		if err != nil {
			return err
		}
		msg := domain.Message{
			ID: s.newID(), ConversationID: c.ID, Seq: seq, AuthorID: a.UserID, Kind: domain.MessageUser,
			Body: body, ParentID: req.ParentID, IdempotencyKey: req.IdempotencyKey, Version: 1,
			CreatedAt: s.now(), Mentions: mentions,
		}
		if err := s.store.InsertMessage(ctx, msg); err != nil {
			return err
		}
		evs = append(evs, event{conversationID: c.ID, typ: EventMessageCreated, payload: map[string]any{
			"conversation_id": c.ID.String(), "message_id": msg.ID.String(), "seq": seq,
			"author_id": a.UserID.String(), "parent_id": optionalID(req.ParentID),
		}})
		for _, mn := range mentions {
			evs = append(evs, event{conversationID: c.ID, typ: EventMentionCreated, payload: mentionPayload(c.ID, msg.ID, seq, mn)})
		}
		row, err := s.store.MessageRow(ctx, c.ID, msg.ID)
		if err != nil {
			return err
		}
		result = SendResult{Message: MessageView{Row: *row}}
		return nil
	})
	if err != nil {
		if errors.Is(err, port.ErrDuplicate) && req.IdempotencyKey != "" {
			return s.replayAfterRace(ctx, a, c.ID, req.IdempotencyKey, body, req.ParentID)
		}
		return SendResult{}, internal(err)
	}
	if !result.Replayed {
		s.fanout(ctx, evs)
	}
	return result, nil
}

// replayAfterRace returns the message stored by a concurrent request with the same key.
func (s *Service) replayAfterRace(ctx context.Context, a domain.Actor, conversationID uuid.UUID, key, body string, parent *uuid.UUID) (SendResult, error) {
	prev, err := s.store.FindByIdempotency(ctx, conversationID, a.UserID, key)
	if err != nil || prev == nil {
		return SendResult{}, internal(errors.Join(err, errors.New("idempotent message not found")))
	}
	if !sameSend(prev.Message, body, parent) {
		return SendResult{}, apperror.New(apperror.KindConflict, "La clave de idempotencia ya se usó con otro contenido")
	}
	return SendResult{Message: MessageView{Row: *prev}, Replayed: true}, nil
}

// mentionsFor validates the mentions of a send: people must be active members of the conversation, specials only in
// groups and channels.
func (s *Service) mentionsFor(ctx context.Context, c domain.Conversation, m *domain.Membership, req SendInput) ([]domain.Mention, error) {
	mentions, err := domain.MentionRules(c.Kind, req.UserIDs, req.Special)
	if err != nil {
		return nil, err
	}
	if err := domain.CanSpecialMention(c, m, req.Special); err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for _, mn := range mentions {
		if mn.UserID != nil {
			ids = append(ids, *mn.UserID)
		}
	}
	if len(ids) == 0 {
		return mentions, nil
	}
	active, err := s.store.ActiveAmong(ctx, c.ID, ids)
	if err != nil {
		return nil, internal(err)
	}
	if len(active) != len(ids) {
		return nil, apperror.New(apperror.KindValidation, "Solo se puede mencionar a miembros de la conversación")
	}
	return mentions, nil
}

// checkParent verifies that a reply targets a live root message of the same conversation with no parent itself.
func (s *Service) checkParent(ctx context.Context, conversationID uuid.UUID, parent *uuid.UUID) error {
	if parent == nil {
		return nil
	}
	root, err := s.store.MessageRow(ctx, conversationID, *parent)
	if errors.Is(err, port.ErrNotFound) {
		return notFound("Mensaje original no encontrado")
	}
	if err != nil {
		return internal(err)
	}
	if root.Message.IsReply() {
		return apperror.New(apperror.KindValidation, "No se puede responder a una respuesta: responda al mensaje original")
	}
	if root.Message.Deleted() {
		return apperror.New(apperror.KindConflict, "El mensaje original está eliminado")
	}
	return nil
}

// Messages lists the messages of a conversation the actor belongs to, by seq.
func (s *Service) Messages(ctx context.Context, in domain.Actor, conversationID uuid.UUID, q port.MessageQuery) ([]MessageView, error) {
	a := in
	_, m, err := s.loadConversation(ctx, &a, conversationID)
	if err != nil {
		return nil, err
	}
	if !domain.CanRead(m) {
		return nil, notFound("Conversación no encontrada")
	}
	if q.BeforeSeq != nil && q.AfterSeq != nil {
		return nil, apperror.New(apperror.KindValidation, "Indique before_seq o after_seq, no ambos")
	}
	q.Limit = clampLimit(q.Limit, defaultListLimit, maxListLimit)
	rows, err := s.store.ListMessages(ctx, conversationID, q)
	if err != nil {
		return nil, internal(err)
	}
	return s.withReactions(ctx, a, rows)
}

// Replies lists the replies of a thread, by seq.
func (s *Service) Replies(ctx context.Context, in domain.Actor, conversationID, rootID uuid.UUID, afterSeq int64, limit int) ([]MessageView, error) {
	a := in
	_, m, err := s.loadConversation(ctx, &a, conversationID)
	if err != nil {
		return nil, err
	}
	if !domain.CanRead(m) {
		return nil, notFound("Conversación no encontrada")
	}
	if _, err := s.messageOf(ctx, conversationID, rootID); err != nil {
		return nil, err
	}
	rows, err := s.store.ListReplies(ctx, conversationID, rootID, afterSeq, clampLimit(limit, defaultListLimit, maxListLimit))
	if err != nil {
		return nil, internal(err)
	}
	return s.withReactions(ctx, a, rows)
}

// Edit changes the body of a message. Only the author may edit, and only a message that is not deleted.
func (s *Service) Edit(ctx context.Context, in domain.Actor, conversationID, messageID uuid.UUID, body string) (MessageView, error) {
	text, err := domain.NormalizeBody(body)
	if err != nil {
		return MessageView{}, err
	}
	a := in
	c, m, err := s.loadConversation(ctx, &a, conversationID)
	if err != nil {
		return MessageView{}, err
	}
	if !domain.CanRead(m) {
		return MessageView{}, notFound("Conversación no encontrada")
	}
	row, err := s.messageOf(ctx, conversationID, messageID)
	if err != nil {
		return MessageView{}, err
	}
	if err := domain.CanEditMessage(row.Message, a, m); err != nil {
		return MessageView{}, err
	}
	if c.Archived() {
		return MessageView{}, apperror.New(apperror.KindConflict, "La conversación está archivada")
	}
	if row.Message.Body == text {
		return s.viewOf(ctx, a, row)
	}
	msg := row.Message
	msg.Body = text
	now := s.now()
	msg.EditedAt = &now
	msg.Version++
	evs := []event{{conversationID: conversationID, typ: EventMessageEdited, payload: map[string]any{
		"conversation_id": conversationID.String(), "message_id": msg.ID.String(), "seq": msg.Seq, "version": msg.Version,
	}}}
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		return s.store.UpdateMessageBody(ctx, msg)
	})
	if err != nil {
		return MessageView{}, internal(err)
	}
	s.fanout(ctx, evs)
	fresh, err := s.messageOf(ctx, conversationID, messageID)
	if err != nil {
		return MessageView{}, err
	}
	return s.viewOf(ctx, a, fresh)
}

// Delete removes a message (soft delete). The author may delete; the owner of a group or channel may moderate.
func (s *Service) Delete(ctx context.Context, in domain.Actor, conversationID, messageID uuid.UUID) error {
	a := in
	c, m, err := s.loadConversation(ctx, &a, conversationID)
	if err != nil {
		return err
	}
	if !domain.CanRead(m) {
		return notFound("Conversación no encontrada")
	}
	row, err := s.messageOf(ctx, conversationID, messageID)
	if err != nil {
		return err
	}
	if err := domain.CanDeleteMessage(c, row.Message, a, m); err != nil {
		return err
	}
	msg := row.Message
	now := s.now()
	msg.DeletedAt = &now
	deletedBy := a.UserID
	msg.DeletedBy = &deletedBy
	msg.Version++
	evs := []event{{conversationID: conversationID, typ: EventMessageDeleted, payload: map[string]any{
		"conversation_id": conversationID.String(), "message_id": msg.ID.String(), "seq": msg.Seq, "version": msg.Version,
	}}}
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		return s.store.MarkMessageDeleted(ctx, msg)
	})
	if err != nil {
		return internal(err)
	}
	s.fanout(ctx, evs)
	return nil
}

// React adds (add true) or removes (add false) a reaction of the actor on a live message.
func (s *Service) React(ctx context.Context, in domain.Actor, conversationID, messageID uuid.UUID, emoji string, add bool) error {
	if err := domain.ValidateEmoji(emoji); err != nil {
		return err
	}
	a := in
	c, m, err := s.loadConversation(ctx, &a, conversationID)
	if err != nil {
		return err
	}
	if err := domain.CanReact(c, m); err != nil {
		return err
	}
	row, err := s.messageOf(ctx, conversationID, messageID)
	if err != nil {
		return err
	}
	if row.Message.Deleted() {
		return notFound("Mensaje no encontrado")
	}
	var evs []event
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		var changed bool
		var err error
		if add {
			changed, err = s.store.AddReaction(ctx, messageID, a.UserID, emoji)
		} else {
			changed, err = s.store.RemoveReaction(ctx, messageID, a.UserID, emoji)
		}
		if err != nil || !changed {
			return err
		}
		evs = append(evs, event{conversationID: conversationID, typ: EventReactionChanged, payload: map[string]any{
			"conversation_id": conversationID.String(), "message_id": messageID.String(),
			"emoji": emoji, "user_id": a.UserID.String(), "added": add,
		}})
		return nil
	})
	if err != nil {
		return internal(err)
	}
	s.fanout(ctx, evs)
	return nil
}

// MarkRead moves the read marker of the actor to seq. The marker never moves back and never passes the newest message.
// The marker is personal: it produces no live event.
func (s *Service) MarkRead(ctx context.Context, in domain.Actor, conversationID uuid.UUID, seq int64) (int64, error) {
	if seq < 0 {
		return 0, apperror.New(apperror.KindValidation, "El marcador de lectura no puede ser negativo")
	}
	a := in
	_, m, err := s.loadConversation(ctx, &a, conversationID)
	if err != nil {
		return 0, err
	}
	if err := domain.CanMarkRead(m); err != nil {
		return 0, err
	}
	var last int64
	err = s.store.Transact(ctx, func(ctx context.Context) error {
		var err error
		last, err = s.store.SetLastRead(ctx, conversationID, a.UserID, seq)
		return err
	})
	if err != nil {
		return 0, internal(err)
	}
	return last, nil
}

// Mentions returns the unread mentions of the actor across every organization where it is an active member, newest
// first. No organization is needed: the membership of each conversation decides what is listed.
func (s *Service) Mentions(ctx context.Context, in domain.Actor, limit int) ([]port.MentionRow, error) {
	rows, err := s.store.UnreadMentions(ctx, in.UserID, clampLimit(limit, defaultListLimit, maxMentionsList))
	if err != nil {
		return nil, internal(err)
	}
	return rows, nil
}

func (s *Service) messageOf(ctx context.Context, conversationID, messageID uuid.UUID) (*port.MessageRow, error) {
	row, err := s.store.MessageRow(ctx, conversationID, messageID)
	if errors.Is(err, port.ErrNotFound) {
		return nil, notFound("Mensaje no encontrado")
	}
	if err != nil {
		return nil, internal(err)
	}
	return row, nil
}

func (s *Service) viewOf(ctx context.Context, a domain.Actor, row *port.MessageRow) (MessageView, error) {
	views, err := s.withReactions(ctx, a, []port.MessageRow{*row})
	if err != nil {
		return MessageView{}, err
	}
	return views[0], nil
}

// withReactions attaches the reaction counts of the rows in one query.
func (s *Service) withReactions(ctx context.Context, a domain.Actor, rows []port.MessageRow) ([]MessageView, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.Message.ID)
	}
	reactions := map[uuid.UUID][]port.ReactionCount{}
	if len(ids) > 0 {
		var err error
		reactions, err = s.store.Reactions(ctx, ids, a.UserID)
		if err != nil {
			return nil, internal(err)
		}
	}
	out := make([]MessageView, 0, len(rows))
	for _, r := range rows {
		out = append(out, MessageView{Row: r, Reactions: reactions[r.Message.ID]})
	}
	return out, nil
}

// sameSend reports whether a stored message is the same request: same body and same thread.
func sameSend(m domain.Message, body string, parent *uuid.UUID) bool {
	if m.Body != body {
		return false
	}
	if (m.ParentID == nil) != (parent == nil) {
		return false
	}
	return m.ParentID == nil || *m.ParentID == *parent
}

// mentionPayload describes one mention for the live stream. It carries the target, never the body.
func mentionPayload(conversationID, messageID uuid.UUID, seq int64, mn domain.Mention) map[string]any {
	p := map[string]any{
		"conversation_id": conversationID.String(), "message_id": messageID.String(), "seq": seq,
	}
	if mn.UserID != nil {
		p["user_id"] = mn.UserID.String()
	} else {
		p["special"] = string(mn.Special)
	}
	return p
}
