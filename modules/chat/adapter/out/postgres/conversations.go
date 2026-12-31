package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/domain"
)

// conversationRow maps chat_conversations.
type conversationRow struct {
	ID             uuid.UUID  `db:"id"`
	OrganizationID uuid.UUID  `db:"organization_id"`
	Kind           string     `db:"kind"`
	Name           string     `db:"name"`
	Topic          string     `db:"topic"`
	Visibility     string     `db:"visibility"`
	TeamID         *uuid.UUID `db:"team_id"`
	ProjectID      *uuid.UUID `db:"project_id"`
	DMKey          *string    `db:"dm_key"`
	LastMessageSeq int64      `db:"last_message_seq"`
	CreatedBy      uuid.UUID  `db:"created_by"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
	ArchivedAt     *time.Time `db:"archived_at"`
}

func (r conversationRow) domain() domain.Conversation {
	c := domain.Conversation{
		ID: r.ID, OrganizationID: r.OrganizationID, Kind: domain.Kind(r.Kind), Name: r.Name, Topic: r.Topic,
		Visibility: domain.Visibility(r.Visibility), TeamID: r.TeamID, ProjectID: r.ProjectID,
		LastMessageSeq: r.LastMessageSeq, CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		ArchivedAt: r.ArchivedAt,
	}
	if r.DMKey != nil {
		c.DMKey = *r.DMKey
	}
	return c
}

// membershipRow maps chat_conversation_members.
type membershipRow struct {
	ConversationID uuid.UUID  `db:"conversation_id"`
	UserID         uuid.UUID  `db:"user_id"`
	Role           string     `db:"role"`
	Source         string     `db:"source"`
	NotifyLevel    string     `db:"notify_level"`
	MutedUntil     *time.Time `db:"muted_until"`
	LastReadSeq    int64      `db:"last_read_seq"`
	JoinedAt       time.Time  `db:"joined_at"`
	LeftAt         *time.Time `db:"left_at"`
}

func (r membershipRow) domain() domain.Membership {
	return domain.Membership{
		ConversationID: r.ConversationID, UserID: r.UserID, Role: domain.Role(r.Role),
		Source: domain.MembershipSource(r.Source), NotifyLevel: domain.NotifyLevel(r.NotifyLevel),
		MutedUntil: r.MutedUntil, LastReadSeq: r.LastReadSeq, JoinedAt: r.JoinedAt, LeftAt: r.LeftAt,
	}
}

const conversationColumns = `c.id, c.organization_id, c.kind, c.name, c.topic, c.visibility, c.team_id, c.project_id,
	c.dm_key, c.last_message_seq, c.created_by, c.created_at, c.updated_at, c.archived_at`

const membershipColumns = `m.conversation_id, m.user_id, m.role, m.source, m.notify_level, m.muted_until,
	m.last_read_seq, m.joined_at, m.left_at`

// ActiveUsers returns the active users among ids that belong to the organization, with the name shown in the chat.
func (s *Store) ActiveUsers(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]port.UserRef, error) {
	out := make(map[uuid.UUID]port.UserRef, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		ID   uuid.UUID `db:"id"`
		Name string    `db:"name"`
	}
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT u.id, COALESCE(NULLIF(u.display_name, ''), u.name) AS name
		FROM users u
		JOIN organization_members om ON om.user_id = u.id AND om.organization_id = $1
		WHERE u.id IN (SELECT jsonb_array_elements_text($2::jsonb)::uuid) AND u.deactivated_at IS NULL`,
		orgID, uuidJSON(ids))
	if err != nil {
		return nil, mapErr(err)
	}
	for _, r := range rows {
		out[r.ID] = port.UserRef{ID: r.ID, Name: r.Name}
	}
	return out, nil
}

// TeamMember reports whether the user belongs to an active team of the organization.
func (s *Store) TeamMember(ctx context.Context, orgID, teamID, userID uuid.UUID) (bool, error) {
	var ok bool
	err := sqlx.GetContext(ctx, s.ex(ctx), &ok, `
		SELECT EXISTS (
			SELECT 1 FROM teams t
			JOIN team_members tm ON tm.team_id = t.id AND tm.user_id = $3
			WHERE t.id = $2 AND t.organization_id = $1 AND t.deleted_at IS NULL)`, orgID, teamID, userID)
	return ok, mapErr(err)
}

// ProjectMember reports whether the user may see a live project of the organization: a direct member, or a member of a
// team with a role on the project.
func (s *Store) ProjectMember(ctx context.Context, orgID, projectID, userID uuid.UUID) (bool, error) {
	var ok bool
	err := sqlx.GetContext(ctx, s.ex(ctx), &ok, `
		SELECT EXISTS (
			SELECT 1 FROM projects p
			WHERE p.id = $2 AND p.organization_id = $1 AND p.deleted_at IS NULL AND p.archived_at IS NULL
			AND (
				EXISTS (SELECT 1 FROM project_members pm WHERE pm.project_id = p.id AND pm.user_id = $3)
				OR EXISTS (SELECT 1 FROM project_team_roles ptr
					JOIN team_members tm ON tm.team_id = ptr.team_id AND tm.user_id = $3
					WHERE ptr.project_id = p.id)
			))`, orgID, projectID, userID)
	return ok, mapErr(err)
}

// InsertConversation inserts a conversation row.
func (s *Store) InsertConversation(ctx context.Context, c domain.Conversation) error {
	var dmKey *string
	if c.DMKey != "" {
		k := c.DMKey
		dmKey = &k
	}
	_, err := s.ex(ctx).ExecContext(ctx, `
		INSERT INTO chat_conversations (id, organization_id, kind, name, topic, visibility, team_id, project_id,
			dm_key, last_message_seq, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 0, $10, $11, $11)`,
		c.ID, c.OrganizationID, string(c.Kind), c.Name, c.Topic, string(c.Visibility), c.TeamID, c.ProjectID,
		dmKey, c.CreatedBy, c.CreatedAt)
	return mapErr(err)
}

// InsertMemberships inserts the membership rows of a new conversation.
func (s *Store) InsertMemberships(ctx context.Context, ms []domain.Membership) error {
	for _, m := range ms {
		_, err := s.ex(ctx).ExecContext(ctx, `
			INSERT INTO chat_conversation_members (conversation_id, user_id, role, source, notify_level, last_read_seq, joined_at)
			VALUES ($1, $2, $3, $4, $5, 0, $6)`,
			m.ConversationID, m.UserID, string(m.Role), string(m.Source), string(m.NotifyLevel), m.JoinedAt)
		if err := mapErr(err); err != nil {
			return err
		}
	}
	return nil
}

// ConversationByID loads a conversation by id, whatever its organization. Callers decide access from the membership
// and the organization membership of the actor; they never trust an organization sent by the client.
func (s *Store) ConversationByID(ctx context.Context, id uuid.UUID) (domain.Conversation, error) {
	var r conversationRow
	err := sqlx.GetContext(ctx, s.ex(ctx), &r, `
		SELECT `+conversationColumns+` FROM chat_conversations c
		WHERE c.id = $1`, id)
	if err != nil {
		return domain.Conversation{}, mapErr(err)
	}
	return r.domain(), nil
}

// LockConversation loads a conversation of the organization and locks its row until the transaction ends.
func (s *Store) LockConversation(ctx context.Context, orgID, id uuid.UUID) (domain.Conversation, error) {
	var r conversationRow
	err := sqlx.GetContext(ctx, s.ex(ctx), &r, `
		SELECT `+conversationColumns+` FROM chat_conversations c
		WHERE c.id = $1 AND c.organization_id = $2 FOR UPDATE`, id, orgID)
	if err != nil {
		return domain.Conversation{}, mapErr(err)
	}
	return r.domain(), nil
}

// FindDirect returns the direct conversation of an organization for a key.
func (s *Store) FindDirect(ctx context.Context, orgID uuid.UUID, dmKey string) (domain.Conversation, bool, error) {
	var r conversationRow
	err := sqlx.GetContext(ctx, s.ex(ctx), &r, `
		SELECT `+conversationColumns+` FROM chat_conversations c
		WHERE c.organization_id = $1 AND c.kind = 'dm' AND c.dm_key = $2`, orgID, dmKey)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Conversation{}, false, nil
	}
	if err != nil {
		return domain.Conversation{}, false, err
	}
	return r.domain(), true, nil
}

// Membership returns the membership row of a user in a conversation, or nil when there is none.
func (s *Store) Membership(ctx context.Context, conversationID, userID uuid.UUID) (*domain.Membership, error) {
	var r membershipRow
	err := sqlx.GetContext(ctx, s.ex(ctx), &r, `
		SELECT `+membershipColumns+` FROM chat_conversation_members m
		WHERE m.conversation_id = $1 AND m.user_id = $2`, conversationID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := r.domain()
	return &d, nil
}

// ActiveMembers lists the active members of a conversation with their names.
func (s *Store) ActiveMembers(ctx context.Context, conversationID uuid.UUID) ([]port.MemberView, error) {
	var rows []struct {
		membershipRow
		Name string `db:"name"`
	}
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT `+membershipColumns+`, COALESCE(NULLIF(u.display_name, ''), u.name) AS name
		FROM chat_conversation_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.conversation_id = $1 AND m.left_at IS NULL
		ORDER BY m.joined_at, m.user_id`, conversationID)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]port.MemberView, 0, len(rows))
	for _, r := range rows {
		out = append(out, port.MemberView{Membership: r.domain(), Name: r.Name})
	}
	return out, nil
}

// ActiveAmong returns which of ids are active members of the conversation.
func (s *Store) ActiveAmong(ctx context.Context, conversationID uuid.UUID, userIDs []uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := sqlx.SelectContext(ctx, s.ex(ctx), &ids, `
		SELECT m.user_id FROM chat_conversation_members m
		WHERE m.conversation_id = $1 AND m.left_at IS NULL
		AND m.user_id IN (SELECT jsonb_array_elements_text($2::jsonb)::uuid)`, conversationID, uuidJSON(userIDs))
	return ids, mapErr(err)
}

// UpdateConversationText changes the name and/or topic. Nil fields are kept.
func (s *Store) UpdateConversationText(ctx context.Context, conversationID uuid.UUID, name, topic *string, at time.Time) error {
	_, err := s.ex(ctx).ExecContext(ctx, `
		UPDATE chat_conversations
		SET name = COALESCE($2, name), topic = COALESCE($3, topic), updated_at = $4
		WHERE id = $1`, conversationID, name, topic, at)
	return mapErr(err)
}

// SetArchived archives a conversation once.
func (s *Store) SetArchived(ctx context.Context, conversationID uuid.UUID, at time.Time) error {
	_, err := s.ex(ctx).ExecContext(ctx, `
		UPDATE chat_conversations SET archived_at = $2, updated_at = $2
		WHERE id = $1 AND archived_at IS NULL`, conversationID, at)
	return mapErr(err)
}

// UpsertMembership adds a membership or reactivates a left one.
func (s *Store) UpsertMembership(ctx context.Context, m domain.Membership) error {
	_, err := s.ex(ctx).ExecContext(ctx, `
		INSERT INTO chat_conversation_members (conversation_id, user_id, role, source, notify_level, last_read_seq, joined_at, left_at)
		VALUES ($1, $2, $3, $4, $5, 0, $6, NULL)
		ON CONFLICT (conversation_id, user_id) DO UPDATE
		SET role = EXCLUDED.role, source = EXCLUDED.source, joined_at = EXCLUDED.joined_at, left_at = NULL`,
		m.ConversationID, m.UserID, string(m.Role), string(m.Source), string(m.NotifyLevel), m.JoinedAt)
	return mapErr(err)
}

// MarkLeft ends an active membership.
func (s *Store) MarkLeft(ctx context.Context, conversationID, userID uuid.UUID, at time.Time) error {
	_, err := s.ex(ctx).ExecContext(ctx, `
		UPDATE chat_conversation_members SET left_at = $3
		WHERE conversation_id = $1 AND user_id = $2 AND left_at IS NULL`, conversationID, userID, at)
	return mapErr(err)
}

// SetRole changes the role of an active member.
func (s *Store) SetRole(ctx context.Context, conversationID, userID uuid.UUID, role domain.Role) error {
	_, err := s.ex(ctx).ExecContext(ctx, `
		UPDATE chat_conversation_members SET role = $3
		WHERE conversation_id = $1 AND user_id = $2 AND left_at IS NULL`, conversationID, userID, string(role))
	return mapErr(err)
}

// UpdatePreferences changes the notification level and the mute of a membership. ClearMute removes the mute.
func (s *Store) UpdatePreferences(ctx context.Context, conversationID, userID uuid.UUID, level *domain.NotifyLevel, muted *time.Time, clearMuted bool) error {
	var lvl *string
	if level != nil {
		v := string(*level)
		lvl = &v
	}
	_, err := s.ex(ctx).ExecContext(ctx, `
		UPDATE chat_conversation_members
		SET notify_level = COALESCE($3, notify_level),
			muted_until = CASE WHEN $5 THEN NULL WHEN $4::timestamptz IS NOT NULL THEN $4 ELSE muted_until END
		WHERE conversation_id = $1 AND user_id = $2 AND left_at IS NULL`,
		conversationID, userID, lvl, muted, clearMuted)
	return mapErr(err)
}

// ListConversations returns the active conversations of the user with the unread and mention counts, ordered by id.
// A nil orgID lists every organization where the user is an active member. afterID is the cursor.
func (s *Store) ListConversations(ctx context.Context, orgID *uuid.UUID, userID uuid.UUID, afterID *uuid.UUID, limit int) ([]port.ConversationView, error) {
	var rows []struct {
		conversationRow
		membershipRow
		UnreadCount  int64 `db:"unread_count"`
		MentionCount int64 `db:"mention_count"`
	}
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT `+conversationColumns+`, `+membershipColumns+`,
			GREATEST(c.last_message_seq - m.last_read_seq, 0) AS unread_count,
			(SELECT COUNT(DISTINCT mm.message_id) FROM chat_message_mentions mm
				JOIN chat_messages msg ON msg.id = mm.message_id AND msg.deleted_at IS NULL
				WHERE mm.conversation_id = c.id AND mm.seq > m.last_read_seq
				AND (mm.user_id = m.user_id OR mm.special IS NOT NULL)) AS mention_count
		FROM chat_conversation_members m
		JOIN chat_conversations c ON c.id = m.conversation_id
		JOIN organization_members om ON om.organization_id = c.organization_id AND om.user_id = m.user_id
		WHERE m.user_id = $2 AND m.left_at IS NULL
		AND ($1::uuid IS NULL OR c.organization_id = $1::uuid)
		AND ($3::uuid IS NULL OR c.id > $3::uuid)
		ORDER BY c.id
		LIMIT $4`, orgID, userID, afterID, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]port.ConversationView, 0, len(rows))
	for _, r := range rows {
		out = append(out, port.ConversationView{
			Conversation: r.conversationRow.domain(), Membership: r.membershipRow.domain(),
			UnreadCount: r.UnreadCount, MentionCount: r.MentionCount,
		})
	}
	return out, nil
}

// ListPublicChannels returns the public, active channels of the organization whose name contains query.
func (s *Store) ListPublicChannels(ctx context.Context, orgID uuid.UUID, query string, limit int) ([]domain.Conversation, error) {
	var rows []conversationRow
	err := sqlx.SelectContext(ctx, s.ex(ctx), &rows, `
		SELECT `+conversationColumns+` FROM chat_conversations c
		WHERE c.organization_id = $1 AND c.kind = 'channel' AND c.visibility = 'public' AND c.archived_at IS NULL
		AND ($2 = '' OR strpos(lower(c.name), lower($2)) > 0)
		ORDER BY c.name, c.id
		LIMIT $3`, orgID, query, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Conversation, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.domain())
	}
	return out, nil
}
