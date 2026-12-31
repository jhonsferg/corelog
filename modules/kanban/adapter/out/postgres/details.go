package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

type labelRow struct {
	ID      uuid.UUID `db:"id"`
	BoardID uuid.UUID `db:"board_id"`
	Name    string    `db:"name"`
	Color   string    `db:"color"`
}

// Labels returns the labels of a board.
func (r *Repository) Labels(ctx context.Context, boardID uuid.UUID) ([]domain.Label, error) {
	var rows []labelRow
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT id, board_id, name, color FROM kanban_labels
		WHERE board_id = $1 ORDER BY lower(name), color, id`, boardID); err != nil {
		return nil, err
	}
	labels := make([]domain.Label, len(rows))
	for i, row := range rows {
		labels[i] = domain.Label(row)
	}
	return labels, nil
}

// Label returns one label.
func (r *Repository) Label(ctx context.Context, id uuid.UUID) (domain.Label, error) {
	var row labelRow
	err := r.one(ctx, &row, domain.ErrLabelNotFound, `SELECT id, board_id, name, color FROM kanban_labels WHERE id = $1`, id)
	return domain.Label(row), err
}

// InsertLabel stores a label.
func (r *Repository) InsertLabel(ctx context.Context, l domain.Label) error {
	return r.exec(ctx, `INSERT INTO kanban_labels (id, board_id, name, color) VALUES ($1, $2, $3, $4)`, l.ID, l.BoardID, l.Name, l.Color)
}

// UpdateLabel saves the name and colour of a label.
func (r *Repository) UpdateLabel(ctx context.Context, l domain.Label) error {
	return r.exec(ctx, `UPDATE kanban_labels SET name = $2, color = $3 WHERE id = $1`, l.ID, l.Name, l.Color)
}

// DeleteLabel removes a label.
func (r *Repository) DeleteLabel(ctx context.Context, id uuid.UUID) error {
	return r.exec(ctx, `DELETE FROM kanban_labels WHERE id = $1`, id)
}

// SetCardLabels replaces the labels of a card. It must run in a transaction.
func (r *Repository) SetCardLabels(ctx context.Context, cardID uuid.UUID, labelIDs []uuid.UUID) error {
	if err := r.exec(ctx, `DELETE FROM kanban_card_labels WHERE card_id = $1`, cardID); err != nil {
		return err
	}
	for _, id := range labelIDs {
		if err := r.exec(ctx, `INSERT INTO kanban_card_labels (card_id, label_id) VALUES ($1, $2)`, cardID, id); err != nil {
			return err
		}
	}
	return nil
}

// SetCardAssignees replaces the people of a card. It must run in a transaction.
func (r *Repository) SetCardAssignees(ctx context.Context, cardID uuid.UUID, userIDs []uuid.UUID) error {
	if err := r.exec(ctx, `DELETE FROM kanban_card_assignees WHERE card_id = $1`, cardID); err != nil {
		return err
	}
	for _, id := range userIDs {
		if err := r.exec(ctx, `INSERT INTO kanban_card_assignees (card_id, user_id) VALUES ($1, $2)`, cardID, id); err != nil {
			return err
		}
	}
	return nil
}

// SetCardDue saves the due date and the done mark.
func (r *Repository) SetCardDue(ctx context.Context, cardID uuid.UUID, due *string, done bool) error {
	return r.exec(ctx, `UPDATE kanban_cards SET due_date = $2::date, done = $3 WHERE id = $1`, cardID, due, done)
}

type itemRow struct {
	ID          uuid.UUID `db:"id"`
	ChecklistID uuid.UUID `db:"checklist_id"`
	Text        string    `db:"text"`
	Done        bool      `db:"done"`
}

type checklistRow struct {
	ID     uuid.UUID `db:"id"`
	CardID uuid.UUID `db:"card_id"`
	Title  string    `db:"title"`
}

// checklists reads the checklists that match the condition on "k", with their tasks.
func (r *Repository) checklists(ctx context.Context, condition string, id uuid.UUID) ([]domain.Checklist, error) {
	var rows []checklistRow
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT k.id, k.card_id, k.title FROM kanban_checklists k
		WHERE `+condition+` ORDER BY k.position`, id); err != nil {
		return nil, err
	}
	var items []itemRow
	if err := sqlx.SelectContext(ctx, r.q(ctx), &items, `SELECT i.id, i.checklist_id, i.text, i.done
		FROM kanban_checklist_items i JOIN kanban_checklists k ON k.id = i.checklist_id
		WHERE `+condition+` ORDER BY i.position`, id); err != nil {
		return nil, err
	}
	out := make([]domain.Checklist, len(rows))
	index := make(map[uuid.UUID]int, len(rows))
	for i, row := range rows {
		out[i] = domain.Checklist{ID: row.ID, CardID: row.CardID, Title: row.Title, Items: []domain.ChecklistItem{}}
		index[row.ID] = i
	}
	for _, item := range items {
		if i, ok := index[item.ChecklistID]; ok {
			out[i].Items = append(out[i].Items, domain.ChecklistItem(item))
		}
	}
	return out, nil
}

// Checklists returns the checklists of a card.
func (r *Repository) Checklists(ctx context.Context, cardID uuid.UUID) ([]domain.Checklist, error) {
	return r.checklists(ctx, `k.card_id = $1`, cardID)
}

// Checklist returns one checklist with its tasks.
func (r *Repository) Checklist(ctx context.Context, id uuid.UUID) (domain.Checklist, error) {
	found, err := r.checklists(ctx, `k.id = $1`, id)
	if err != nil {
		return domain.Checklist{}, err
	}
	if len(found) == 0 {
		return domain.Checklist{}, domain.ErrChecklistNotFound
	}
	return found[0], nil
}

// InsertChecklist stores an empty checklist.
func (r *Repository) InsertChecklist(ctx context.Context, c domain.Checklist) error {
	return r.exec(ctx, `INSERT INTO kanban_checklists (id, card_id, title) VALUES ($1, $2, $3)`, c.ID, c.CardID, c.Title)
}

// DeleteChecklist removes a checklist.
func (r *Repository) DeleteChecklist(ctx context.Context, id uuid.UUID) error {
	return r.exec(ctx, `DELETE FROM kanban_checklists WHERE id = $1`, id)
}

// Item returns one task.
func (r *Repository) Item(ctx context.Context, id uuid.UUID) (domain.ChecklistItem, error) {
	var row itemRow
	err := r.one(ctx, &row, domain.ErrItemNotFound, `SELECT id, checklist_id, text, done FROM kanban_checklist_items WHERE id = $1`, id)
	return domain.ChecklistItem(row), err
}

// InsertItem stores a task.
func (r *Repository) InsertItem(ctx context.Context, i domain.ChecklistItem) error {
	return r.exec(ctx, `INSERT INTO kanban_checklist_items (id, checklist_id, text, done) VALUES ($1, $2, $3, $4)`, i.ID, i.ChecklistID, i.Text, i.Done)
}

// UpdateItem saves the text and the done mark of a task.
func (r *Repository) UpdateItem(ctx context.Context, i domain.ChecklistItem) error {
	return r.exec(ctx, `UPDATE kanban_checklist_items SET text = $2, done = $3 WHERE id = $1`, i.ID, i.Text, i.Done)
}

// DeleteItem removes a task.
func (r *Repository) DeleteItem(ctx context.Context, id uuid.UUID) error {
	return r.exec(ctx, `DELETE FROM kanban_checklist_items WHERE id = $1`, id)
}

type commentRow struct {
	ID         uuid.UUID  `db:"id"`
	CardID     uuid.UUID  `db:"card_id"`
	AuthorID   *uuid.UUID `db:"author_id"`
	AuthorName string     `db:"author_name"`
	Body       string     `db:"body"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
}

const commentSelect = `SELECT m.id, m.card_id, m.author_id, COALESCE(u.display_name, '') AS author_name, m.body, m.created_at, m.updated_at
	FROM kanban_comments m LEFT JOIN users u ON u.id = m.author_id`

// Comments returns the comments of a card, oldest first.
func (r *Repository) Comments(ctx context.Context, cardID uuid.UUID) ([]domain.Comment, error) {
	var rows []commentRow
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, commentSelect+` WHERE m.card_id = $1 ORDER BY m.position`, cardID); err != nil {
		return nil, err
	}
	comments := make([]domain.Comment, len(rows))
	for i, row := range rows {
		comments[i] = domain.Comment(row)
	}
	return comments, nil
}

// Comment returns one comment.
func (r *Repository) Comment(ctx context.Context, id uuid.UUID) (domain.Comment, error) {
	var row commentRow
	err := r.one(ctx, &row, domain.ErrCommentNotFound, commentSelect+` WHERE m.id = $1`, id)
	return domain.Comment(row), err
}

// InsertComment stores a comment.
func (r *Repository) InsertComment(ctx context.Context, c domain.Comment) error {
	return r.exec(ctx, `INSERT INTO kanban_comments (id, card_id, author_id, body, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		c.ID, c.CardID, c.AuthorID, c.Body, c.CreatedAt, c.UpdatedAt)
}

// UpdateComment saves the text of a comment.
func (r *Repository) UpdateComment(ctx context.Context, c domain.Comment) error {
	return r.exec(ctx, `UPDATE kanban_comments SET body = $2, updated_at = $3 WHERE id = $1`, c.ID, c.Body, c.UpdatedAt)
}

// DeleteComment removes a comment.
func (r *Repository) DeleteComment(ctx context.Context, id uuid.UUID) error {
	return r.exec(ctx, `DELETE FROM kanban_comments WHERE id = $1`, id)
}
