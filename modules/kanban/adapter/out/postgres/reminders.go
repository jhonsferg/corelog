package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/kanban/application/port"
)

// DueReminders returns the assignees of open cards due before deadline who were not reminded of the current due date.
func (r *Repository) DueReminders(ctx context.Context, deadline time.Time, limit int) ([]port.DueReminder, error) {
	var rows []struct {
		CardID  uuid.UUID `db:"card_id"`
		BoardID uuid.UUID `db:"board_id"`
		UserID  uuid.UUID `db:"user_id"`
		Title   string    `db:"title"`
	}
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT c.id AS card_id, c.board_id, a.user_id, c.title
		FROM kanban_cards c
		JOIN kanban_boards b ON b.id = c.board_id AND b.archived_at IS NULL
		JOIN kanban_card_assignees a ON a.card_id = c.id
		WHERE c.due_date IS NOT NULL AND c.done = false AND c.archived_at IS NULL
		AND (c.due_date::timestamp AT TIME ZONE 'UTC') <= $1::timestamptz
		AND NOT EXISTS (SELECT 1 FROM kanban_card_reminders k
			WHERE k.card_id = c.id AND k.user_id = a.user_id AND k.due_date = c.due_date)
		ORDER BY c.due_date, c.id, a.user_id LIMIT $2`, deadline, limit); err != nil {
		return nil, err
	}
	out := make([]port.DueReminder, len(rows))
	for i, row := range rows {
		out[i] = port.DueReminder{CardID: row.CardID, BoardID: row.BoardID, UserID: row.UserID, Title: row.Title}
	}
	return out, nil
}

// ClaimReminder records the reminder in one statement. The insert or the update of the row locks it, so two
// instances claiming the same assignee cannot both get a due date back.
func (r *Repository) ClaimReminder(ctx context.Context, cardID, userID uuid.UUID, deadline, at time.Time) (string, bool, error) {
	var due string
	err := r.q(ctx).QueryRowxContext(ctx, `INSERT INTO kanban_card_reminders (card_id, user_id, due_date, notified_at)
		SELECT c.id, $2::uuid, c.due_date, $3::timestamptz
		FROM kanban_cards c
		JOIN kanban_boards b ON b.id = c.board_id AND b.archived_at IS NULL
		JOIN kanban_card_assignees a ON a.card_id = c.id AND a.user_id = $2::uuid
		WHERE c.id = $1::uuid AND c.due_date IS NOT NULL AND c.done = false AND c.archived_at IS NULL
		AND (c.due_date::timestamp AT TIME ZONE 'UTC') <= $4::timestamptz
		ON CONFLICT (card_id, user_id) DO UPDATE SET due_date = EXCLUDED.due_date, notified_at = EXCLUDED.notified_at
		WHERE kanban_card_reminders.due_date <> EXCLUDED.due_date
		RETURNING to_char(due_date, 'YYYY-MM-DD')`, cardID, userID, at, deadline).Scan(&due)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return due, true, nil
}
