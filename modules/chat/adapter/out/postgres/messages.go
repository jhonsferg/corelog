package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/domain"
)

// messageRow maps chat_messages joined with the author name.
type messageRow struct {
	ID               uuid.UUID  `db:"id"`
	ConversationID   uuid.UUID  `db:"conversation_id"`
	Seq              int64      `db:"seq"`
	AuthorID         uuid.UUID  `db:"author_id"`
	Kind             string     `db:"kind"`
	Body             string     `db:"body"`
	ParentID         *uuid.UUID `db:"parent_id"`
	ThreadReplyCount int        `db:"thread_reply_count"`
	IdempotencyKey   *string    `db:"idempotency_key"`
	Version          int        `db:"version"`
	EditedAt         *time.Time `db:"edited_at"`
	DeletedAt        *time.Time `db:"deleted_at"`
	DeletedBy        *uuid.UUID `db:"deleted_by"`
	CreatedAt        time.Time  `db:"created_at"`
	AuthorName       string     `db:"author_name"`
}

const messageColumns = `msg.id, msg.conversation_id, msg.seq, msg.author_id, msg.kind, msg.body, msg.parent_id,
	msg.thread_reply_count, msg.idempotency_key, msg.version, msg.edited_at, msg.deleted_at, msg.deleted_by,
	msg.created_at, COALESCE(NULLIF(au.display_name, ''), au.name) AS author_name`

const messageFrom = `FROM chat_messages msg JOIN users au ON au.id = msg.author_id`

func (r messageRow) toRow(mentions []domain.Mention) port.MessageRow {
	m := domain.Message{
		ID: r.ID, ConversationID: r.ConversationID, Seq: r.Seq, AuthorID: r.AuthorID, Kind: domain.MessageKind(r.Kind),
		Body: r.Body, ParentID: r.ParentID, ThreadReplyCount: r.ThreadReplyCount, Version: r.Version,
		EditedAt: r.EditedAt, DeletedAt: r.DeletedAt, DeletedBy: r.DeletedBy, CreatedAt: r.CreatedAt, Mentions: mentions,
	}
	if r.IdempotencyKey != nil {
		m.IdempotencyKey = *r.IdempotencyKey
	}
	return port.MessageRow{Message: m, AuthorName: r.AuthorName}
}

// loadMentions reads the mentions of several messages in one query.
func (s *Store) loadMentions(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]domain.Mention, error) {
	out := make(map[uuid.UUID][]domain.Mention, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		MessageID uuid.UUID  `db:"message_id"`
		UserID    *uuid.UUID `db:"user_id"`
		Special   *string    `db:"special"`
	}
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT mm.message_id, mm.user_id, mm.special FROM chat_message_mentions mm
		WHERE mm.message_id IN (SELECT jsonb_array_elements_text($1::jsonb)::uuid)
		ORDER BY mm.message_id, mm.user_id NULLS LAST, mm.special`, uuidJSON(ids))
	if err != nil {
		return nil, mapErr(err)
	}
	for _, r := range rows {
		mn := domain.Mention{UserID: r.UserID}
		if r.Special != nil {
			mn.Special = domain.Special(*r.Special)
		}
		out[r.MessageID] = append(out[r.MessageID], mn)
	}
	return out, nil
}

// rowsWithMentions attaches the mentions to message rows.
func (s *Store) rowsWithMentions(ctx context.Context, rows []messageRow) ([]port.MessageRow, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	mentions, err := s.loadMentions(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]port.MessageRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.toRow(mentions[r.ID]))
	}
	return out, nil
}

// FindByIdempotency returns the message sent with the key by the author in the conversation, or nil.
func (s *Store) FindByIdempotency(ctx context.Context, conversationID, authorID uuid.UUID, key string) (*port.MessageRow, error) {
	var rows []messageRow
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT `+messageColumns+` `+messageFrom+`
		WHERE msg.conversation_id = $1 AND msg.author_id = $2 AND msg.idempotency_key = $3`,
		conversationID, authorID, key)
	if err != nil {
		return nil, mapErr(err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	out, err := s.rowsWithMentions(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &out[0], nil
}

// NextSeq advances the conversation counter and returns the new value. The caller holds the conversation row lock.
func (s *Store) NextSeq(ctx context.Context, conversationID uuid.UUID) (int64, error) {
	var seq int64
	err := sqlx.GetContext(ctx, s.ex(ctx), &seq, `
		UPDATE chat_conversations SET last_message_seq = last_message_seq + 1
		WHERE id = $1 RETURNING last_message_seq`, conversationID)
	return seq, mapErr(err)
}

// InsertMessage stores a message, its mentions and, for a reply, the counter of its thread root.
func (s *Store) InsertMessage(ctx context.Context, m domain.Message) error {
	var idem *string
	if m.IdempotencyKey != "" {
		k := m.IdempotencyKey
		idem = &k
	}
	_, err := s.ex(ctx).ExecContext(ctx, `
		INSERT INTO chat_messages (id, conversation_id, seq, author_id, kind, body, parent_id, idempotency_key,
			version, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		m.ID, m.ConversationID, m.Seq, m.AuthorID, string(m.Kind), m.Body, m.ParentID, idem, m.Version, m.CreatedAt)
	if err := mapErr(err); err != nil {
		return err
	}
	for _, mn := range m.Mentions {
		var special *string
		if mn.Special != "" {
			v := string(mn.Special)
			special = &v
		}
		_, err := s.ex(ctx).ExecContext(ctx, `
			INSERT INTO chat_message_mentions (message_id, conversation_id, seq, user_id, special)
			VALUES ($1, $2, $3, $4, $5)`, m.ID, m.ConversationID, m.Seq, mn.UserID, special)
		if err := mapErr(err); err != nil {
			return err
		}
	}
	if m.ParentID != nil {
		_, err := s.ex(ctx).ExecContext(ctx, `
			UPDATE chat_messages SET thread_reply_count = thread_reply_count + 1
			WHERE conversation_id = $1 AND id = $2`, m.ConversationID, *m.ParentID)
		return mapErr(err)
	}
	return nil
}

// MessageRow loads one message of a conversation with its author and mentions.
func (s *Store) MessageRow(ctx context.Context, conversationID, messageID uuid.UUID) (*port.MessageRow, error) {
	var r messageRow
	err := sqlx.GetContext(ctx, s.ex(ctx), &r, `
		SELECT `+messageColumns+` `+messageFrom+`
		WHERE msg.conversation_id = $1 AND msg.id = $2`, conversationID, messageID)
	if err != nil {
		return nil, mapErr(err)
	}
	out, err := s.rowsWithMentions(ctx, []messageRow{r})
	if err != nil {
		return nil, err
	}
	return &out[0], nil
}

// ListMessages pages messages by seq. With AfterSeq the rows are the first ones after it, ascending. Otherwise the rows
// are the newest ones (before BeforeSeq when set), returned ascending.
func (s *Store) ListMessages(ctx context.Context, conversationID uuid.UUID, q port.MessageQuery) ([]port.MessageRow, error) {
	var rows []messageRow
	var err error
	switch {
	case q.AfterSeq != nil:
		err = sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
			SELECT `+messageColumns+` `+messageFrom+`
			WHERE msg.conversation_id = $1 AND msg.seq > $2
			ORDER BY msg.seq ASC LIMIT $3`, conversationID, *q.AfterSeq, q.Limit)
	case q.BeforeSeq != nil:
		err = sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
			SELECT `+messageColumns+` `+messageFrom+`
			WHERE msg.conversation_id = $1 AND msg.seq < $2
			ORDER BY msg.seq DESC LIMIT $3`, conversationID, *q.BeforeSeq, q.Limit)
	default:
		err = sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
			SELECT `+messageColumns+` `+messageFrom+`
			WHERE msg.conversation_id = $1
			ORDER BY msg.seq DESC LIMIT $2`, conversationID, q.Limit)
	}
	if err != nil {
		return nil, mapErr(err)
	}
	if q.AfterSeq == nil {
		reverse(rows)
	}
	return s.rowsWithMentions(ctx, rows)
}

// ListReplies returns the replies of a thread after afterSeq, ascending.
func (s *Store) ListReplies(ctx context.Context, conversationID, rootID uuid.UUID, afterSeq int64, limit int) ([]port.MessageRow, error) {
	var rows []messageRow
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT `+messageColumns+` `+messageFrom+`
		WHERE msg.conversation_id = $1 AND msg.parent_id = $2 AND msg.seq > $3
		ORDER BY msg.seq ASC LIMIT $4`, conversationID, rootID, afterSeq, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return s.rowsWithMentions(ctx, rows)
}

// UpdateMessageBody stores an edit. The version and edited_at are the ones of the domain message.
func (s *Store) UpdateMessageBody(ctx context.Context, m domain.Message) error {
	res, err := s.ex(ctx).ExecContext(ctx, `
		UPDATE chat_messages SET body = $3, edited_at = $4, version = $5
		WHERE conversation_id = $1 AND id = $2 AND deleted_at IS NULL`,
		m.ConversationID, m.ID, m.Body, m.EditedAt, m.Version)
	if err := mapErr(err); err != nil {
		return err
	}
	return requireOne(res)
}

// MarkMessageDeleted soft-deletes a message.
func (s *Store) MarkMessageDeleted(ctx context.Context, m domain.Message) error {
	res, err := s.ex(ctx).ExecContext(ctx, `
		UPDATE chat_messages SET deleted_at = $3, deleted_by = $4, version = $5
		WHERE conversation_id = $1 AND id = $2 AND deleted_at IS NULL`,
		m.ConversationID, m.ID, m.DeletedAt, m.DeletedBy, m.Version)
	if err := mapErr(err); err != nil {
		return err
	}
	return requireOne(res)
}

// Reactions aggregates the reactions of the messages; Me is true for the reactions of userID.
func (s *Store) Reactions(ctx context.Context, messageIDs []uuid.UUID, me uuid.UUID) (map[uuid.UUID][]port.ReactionCount, error) {
	var rows []struct {
		MessageID uuid.UUID `db:"message_id"`
		Emoji     string    `db:"emoji"`
		Cnt       int       `db:"cnt"`
		Me        bool      `db:"me"`
	}
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT r.message_id, r.emoji, COUNT(*)::int AS cnt, BOOL_OR(r.user_id = $2) AS me
		FROM chat_message_reactions r
		WHERE r.message_id IN (SELECT jsonb_array_elements_text($1::jsonb)::uuid)
		GROUP BY r.message_id, r.emoji
		ORDER BY r.message_id, MIN(r.created_at), r.emoji`, uuidJSON(messageIDs), me)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make(map[uuid.UUID][]port.ReactionCount, len(messageIDs))
	for _, r := range rows {
		out[r.MessageID] = append(out[r.MessageID], port.ReactionCount{Emoji: r.Emoji, Count: r.Cnt, Me: r.Me})
	}
	return out, nil
}

// AddReaction adds the reaction; the boolean is false when it already existed.
func (s *Store) AddReaction(ctx context.Context, messageID, userID uuid.UUID, emoji string) (bool, error) {
	res, err := s.ex(ctx).ExecContext(ctx, `
		INSERT INTO chat_message_reactions (message_id, user_id, emoji) VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, messageID, userID, emoji)
	if err := mapErr(err); err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// RemoveReaction removes the reaction; the boolean is false when it did not exist.
func (s *Store) RemoveReaction(ctx context.Context, messageID, userID uuid.UUID, emoji string) (bool, error) {
	res, err := s.ex(ctx).ExecContext(ctx, `
		DELETE FROM chat_message_reactions WHERE message_id = $1 AND user_id = $2 AND emoji = $3`,
		messageID, userID, emoji)
	if err := mapErr(err); err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// UnreadMentions returns the unread mentions of the user in conversations where the user is an active member.
func (s *Store) UnreadMentions(ctx context.Context, userID uuid.UUID, limit int) ([]port.MentionRow, error) {
	var rows []struct {
		ConversationID   uuid.UUID `db:"conversation_id"`
		ConversationName string    `db:"conversation_name"`
		MessageID        uuid.UUID `db:"message_id"`
		Seq              int64     `db:"seq"`
		AuthorName       string    `db:"author_name"`
		CreatedAt        time.Time `db:"created_at"`
	}
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT c.id AS conversation_id, c.name AS conversation_name, msg.id AS message_id, msg.seq,
			COALESCE(NULLIF(au.display_name, ''), au.name) AS author_name, msg.created_at
		FROM chat_messages msg
		JOIN chat_conversation_members m ON m.conversation_id = msg.conversation_id AND m.user_id = $1 AND m.left_at IS NULL
		JOIN chat_conversations c ON c.id = msg.conversation_id
		JOIN organization_members om ON om.organization_id = c.organization_id AND om.user_id = $1
		JOIN users au ON au.id = msg.author_id
		WHERE msg.deleted_at IS NULL AND EXISTS (SELECT 1 FROM chat_message_mentions mm WHERE mm.message_id = msg.id
			AND (mm.user_id = $1 OR mm.special IS NOT NULL) AND mm.seq > m.last_read_seq)
		ORDER BY msg.created_at DESC, msg.id
		LIMIT $2`, userID, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]port.MentionRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, port.MentionRow{
			ConversationID: r.ConversationID, ConversationName: r.ConversationName, MessageID: r.MessageID,
			Seq: r.Seq, AuthorName: r.AuthorName, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// SetLastRead moves the read marker forward, never past the newest message, and returns the stored marker.
func (s *Store) SetLastRead(ctx context.Context, conversationID, userID uuid.UUID, seq int64) (int64, error) {
	var last int64
	err := sqlx.GetContext(ctx, s.ex(ctx), &last, `
		UPDATE chat_conversation_members m
		SET last_read_seq = GREATEST(m.last_read_seq, LEAST($3::bigint, c.last_message_seq))
		FROM chat_conversations c
		WHERE c.id = m.conversation_id AND m.conversation_id = $1 AND m.user_id = $2 AND m.left_at IS NULL
		RETURNING m.last_read_seq`, conversationID, userID, seq)
	return last, mapErr(err)
}

// requireOne fails when a write touched no row: the row was missing or changed by another request.
func requireOne(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return port.ErrNotFound
	}
	return nil
}

func reverse[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
