package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

type attachmentRow struct {
	ID          uuid.UUID  `db:"id"`
	CardID      uuid.UUID  `db:"card_id"`
	FileName    string     `db:"file_name"`
	ContentType string     `db:"content_type"`
	Size        int64      `db:"size_bytes"`
	StorageKey  string     `db:"storage_key"`
	UploadedBy  *uuid.UUID `db:"uploaded_by"`
	CreatedAt   time.Time  `db:"created_at"`
}

const attachmentColumns = `id, card_id, file_name, content_type, size_bytes, storage_key, uploaded_by, created_at`

// Attachments returns the files of a card, oldest first.
func (r *Repository) Attachments(ctx context.Context, cardID uuid.UUID) ([]domain.Attachment, error) {
	var rows []attachmentRow
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT `+attachmentColumns+` FROM kanban_attachments
		WHERE card_id = $1 ORDER BY position`, cardID); err != nil {
		return nil, err
	}
	out := make([]domain.Attachment, len(rows))
	for i, row := range rows {
		out[i] = domain.Attachment(row)
	}
	return out, nil
}

// Attachment returns one file.
func (r *Repository) Attachment(ctx context.Context, id uuid.UUID) (domain.Attachment, error) {
	var row attachmentRow
	err := r.one(ctx, &row, domain.ErrAttachmentNotFound, `SELECT `+attachmentColumns+` FROM kanban_attachments WHERE id = $1`, id)
	return domain.Attachment(row), err
}

// InsertAttachment stores the row of a file.
func (r *Repository) InsertAttachment(ctx context.Context, a domain.Attachment) error {
	return r.exec(ctx, `INSERT INTO kanban_attachments (`+attachmentColumns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		a.ID, a.CardID, a.FileName, a.ContentType, a.Size, a.StorageKey, a.UploadedBy, a.CreatedAt)
}

// DeleteAttachment removes the row of a file.
func (r *Repository) DeleteAttachment(ctx context.Context, id uuid.UUID) error {
	return r.exec(ctx, `DELETE FROM kanban_attachments WHERE id = $1`, id)
}

// StorageKeys returns the keys of the files of a board or of one of its cards.
func (r *Repository) StorageKeys(ctx context.Context, boardID uuid.UUID, cardID *uuid.UUID) ([]string, error) {
	var keys []string
	err := sqlx.SelectContext(ctx, r.q(ctx), &keys, `SELECT f.storage_key FROM kanban_attachments f
		JOIN kanban_cards c ON c.id = f.card_id WHERE c.board_id = $1 AND ($2::uuid IS NULL OR c.id = $2)`, boardID, cardID)
	return keys, err
}

// Record adds an entry to the history.
func (r *Repository) Record(ctx context.Context, a domain.Activity) error {
	return r.exec(ctx, `INSERT INTO kanban_activity (id, board_id, card_id, actor_id, action, detail, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, a.ID, a.BoardID, a.CardID, a.ActorID, a.Action, a.Detail, a.CreatedAt)
}

// Activity returns the latest entries, newest first.
func (r *Repository) Activity(ctx context.Context, boardID uuid.UUID, cardID *uuid.UUID, limit int) ([]domain.Activity, error) {
	var rows []struct {
		ID        uuid.UUID  `db:"id"`
		BoardID   uuid.UUID  `db:"board_id"`
		CardID    *uuid.UUID `db:"card_id"`
		ActorID   *uuid.UUID `db:"actor_id"`
		ActorName string     `db:"actor_name"`
		Action    string     `db:"action"`
		Detail    string     `db:"detail"`
		CreatedAt time.Time  `db:"created_at"`
	}
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT a.id, a.board_id, a.card_id, a.actor_id, COALESCE(u.display_name, '') AS actor_name,
		a.action, a.detail, a.created_at FROM kanban_activity a LEFT JOIN users u ON u.id = a.actor_id
		WHERE a.board_id = $1 AND ($2::uuid IS NULL OR a.card_id = $2) ORDER BY a.position DESC LIMIT $3`, boardID, cardID, limit); err != nil {
		return nil, err
	}
	out := make([]domain.Activity, len(rows))
	for i, row := range rows {
		out[i] = domain.Activity(row)
	}
	return out, nil
}
