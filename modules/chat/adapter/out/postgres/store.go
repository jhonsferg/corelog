// Package postgres implements the chat store port on PostgreSQL. Every query that reads conversations, messages or
// reactions joins the membership of the reader or is scoped to the organization of the conversation.
package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/domain"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jmoiron/sqlx"
)

// pgUniqueViolation is the SQLSTATE of a unique key violation.
const pgUniqueViolation = "23505"

// Compile-time check that the adapter implements the port.
var _ port.Store = (*Store)(nil)

// Store is the PostgreSQL implementation of port.Store.
type Store struct {
	db *sqlx.DB
	tx *database.SQLTxManager
}

// New builds the store over the pooled handle of the monolith database.
func New(db *sqlx.DB) *Store {
	return &Store{db: db, tx: database.NewTxManager(db)}
}

// Transact runs fn in a transaction; nested calls reuse the outer transaction.
func (s *Store) Transact(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.tx.InTx(ctx, fn)
}

func (s *Store) ex(ctx context.Context) sqlx.ExtContext {
	return database.Executor(ctx, s.db)
}

// mapErr converts driver errors into the port errors the use cases match on.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return port.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return fmt.Errorf("%w: %s", port.ErrDuplicate, pgErr.ConstraintName)
	}
	return err
}

// uuidJSON encodes ids as a JSON array for the jsonb_array_elements_text(...)::uuid filters. It avoids depending on
// driver array support.
func uuidJSON(ids []uuid.UUID) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = id.String()
	}
	raw, _ := json.Marshal(s)
	return string(raw)
}

// OrgRole returns the role of an active user in an active organization.
func (s *Store) OrgRole(ctx context.Context, orgID, userID uuid.UUID) (domain.OrgRole, bool, error) {
	var role string
	err := sqlx.GetContext(ctx, s.ex(ctx), &role, `
		SELECT om.role
		FROM organization_members om
		JOIN organizations o ON o.id = om.organization_id AND o.deleted_at IS NULL
		JOIN users u ON u.id = om.user_id AND u.deactivated_at IS NULL
		WHERE om.organization_id = $1 AND om.user_id = $2`, orgID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return domain.OrgRole(role), true, nil
}

// Recipients returns the active members of a conversation who are still active members of its organization. Live
// events go only to these users.
func (s *Store) Recipients(ctx context.Context, conversationID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := sqlx.SelectContext(ctx, s.ex(ctx), &ids, `
		SELECT m.user_id
		FROM chat_conversation_members m
		JOIN chat_conversations c ON c.id = m.conversation_id
		JOIN organization_members om ON om.organization_id = c.organization_id AND om.user_id = m.user_id
		JOIN users u ON u.id = m.user_id AND u.deactivated_at IS NULL
		WHERE m.conversation_id = $1 AND m.left_at IS NULL`, conversationID)
	return ids, mapErr(err)
}
