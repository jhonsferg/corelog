// Package postgres stores the Kanban boards in PostgreSQL.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/kanban/application/port"
	"github.com/jhonsferg/corelog/modules/kanban/domain"
	"github.com/jhonsferg/corelog/platform/database"
)

// Repository implements port.Repository.
type Repository struct{ db *sqlx.DB }

var _ port.Repository = (*Repository)(nil)

// NewRepository builds the repository.
func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

func (r *Repository) q(ctx context.Context) sqlx.ExtContext { return database.Executor(ctx, r.db) }

func (r *Repository) exec(ctx context.Context, query string, args ...any) error {
	_, err := r.q(ctx).ExecContext(ctx, query, args...)
	return err
}

// one reads a single row, mapping "no rows" to notFound.
func (r *Repository) one(ctx context.Context, dest any, notFound error, query string, args ...any) error {
	err := sqlx.GetContext(ctx, r.q(ctx), dest, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound
	}
	return err
}

// OrgRole returns the role of the user in the organization, or "" when they are not a member.
func (r *Repository) OrgRole(ctx context.Context, organizationID, userID uuid.UUID) (string, error) {
	var role string
	err := r.one(ctx, &role, nil, `SELECT m.role FROM organization_members m
		JOIN organizations o ON o.id = m.organization_id WHERE m.organization_id = $1 AND m.user_id = $2`, organizationID, userID)
	return role, err
}

type boardRow struct {
	ID             uuid.UUID  `db:"id"`
	OrganizationID uuid.UUID  `db:"organization_id"`
	Name           string     `db:"name"`
	Description    string     `db:"description"`
	Visibility     string     `db:"visibility"`
	Background     string     `db:"background"`
	ArchivedAt     *time.Time `db:"archived_at"`
	Version        int        `db:"version"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
	Role           string     `db:"role"`
	TeamRole       string     `db:"team_role"`
}

func (b boardRow) board() domain.Board {
	return domain.Board{
		ID: b.ID, OrganizationID: b.OrganizationID, Name: b.Name, Description: b.Description,
		Visibility: domain.Visibility(b.Visibility), Background: b.Background, ArchivedAt: b.ArchivedAt,
		Version: b.Version, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
	}
}

const boardColumns = `b.id, b.organization_id, b.name, b.description, b.visibility, b.background, b.archived_at, b.version, b.created_at, b.updated_at`

// ListBoards returns the active or the archived boards of the organization with the strongest explicit role of the
// user on each: a direct grant or a grant of one of their teams.
func (r *Repository) ListBoards(ctx context.Context, organizationID, userID uuid.UUID, archived bool) ([]port.BoardWithGrant, error) {
	var rows []boardRow
	err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT `+boardColumns+`, COALESCE(m.role, '') AS role,
		COALESCE((SELECT bt.role FROM kanban_board_teams bt
			JOIN teams t ON t.id = bt.team_id AND t.deleted_at IS NULL AND t.organization_id = b.organization_id
			JOIN team_members tm ON tm.team_id = t.id AND tm.user_id = $2
			WHERE bt.board_id = b.id ORDER BY `+strongestTeamRole+` LIMIT 1), '') AS team_role
		FROM kanban_boards b LEFT JOIN kanban_board_members m ON m.board_id = b.id AND m.user_id = $2
		WHERE b.organization_id = $1 AND (b.archived_at IS NOT NULL) = $3 ORDER BY lower(b.name), b.id`,
		organizationID, userID, archived)
	if err != nil {
		return nil, err
	}
	boards := make([]port.BoardWithGrant, len(rows))
	for i, row := range rows {
		grant, _ := domain.ParseRole(row.Role)
		teamGrant, _ := domain.ParseRole(row.TeamRole)
		boards[i] = port.BoardWithGrant{Board: row.board(), Grant: max(grant, teamGrant)}
	}
	return boards, nil
}

// Board returns one board, locking its row when asked.
func (r *Repository) Board(ctx context.Context, id uuid.UUID, lock bool) (domain.Board, error) {
	query := `SELECT ` + boardColumns + ` FROM kanban_boards b WHERE b.id = $1`
	if lock {
		query += ` FOR UPDATE`
	}
	var row boardRow
	if err := r.one(ctx, &row, domain.ErrBoardNotFound, query, id); err != nil {
		return domain.Board{}, err
	}
	return row.board(), nil
}

// InsertBoard stores a board and its first owner. It must run in a transaction.
func (r *Repository) InsertBoard(ctx context.Context, b domain.Board, creator uuid.UUID) error {
	if err := r.exec(ctx, `INSERT INTO kanban_boards (id, organization_id, name, description, visibility, background, created_by, version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		b.ID, b.OrganizationID, b.Name, b.Description, b.Visibility, b.Background, creator, b.Version, b.CreatedAt, b.UpdatedAt); err != nil {
		return err
	}
	return r.SetMember(ctx, b.ID, creator, domain.RoleOwner)
}

// UpdateBoard saves the editable fields of a board.
func (r *Repository) UpdateBoard(ctx context.Context, b domain.Board) error {
	return r.exec(ctx, `UPDATE kanban_boards SET name = $2, description = $3, visibility = $4, background = $5,
		archived_at = $6, version = $7, updated_at = $8 WHERE id = $1`,
		b.ID, b.Name, b.Description, b.Visibility, b.Background, b.ArchivedAt, b.Version, b.UpdatedAt)
}

// DeleteBoard removes a board with its lists, cards and members.
func (r *Repository) DeleteBoard(ctx context.Context, id uuid.UUID) error {
	return r.exec(ctx, `DELETE FROM kanban_boards WHERE id = $1`, id)
}

// Grant returns the explicit role of the user on the board.
func (r *Repository) Grant(ctx context.Context, boardID, userID uuid.UUID) (domain.Role, error) {
	var name string
	if err := r.one(ctx, &name, nil, `SELECT role FROM kanban_board_members WHERE board_id = $1 AND user_id = $2`, boardID, userID); err != nil {
		return domain.RoleNone, err
	}
	role, _ := domain.ParseRole(name)
	return role, nil
}

// Members returns the users with a role on the board that are still in its organization.
func (r *Repository) Members(ctx context.Context, boardID uuid.UUID) ([]domain.Member, error) {
	var rows []struct {
		UserID uuid.UUID `db:"user_id"`
		Name   string    `db:"name"`
		Role   string    `db:"role"`
	}
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT m.user_id, u.display_name AS name, m.role
		FROM kanban_board_members m
		JOIN kanban_boards b ON b.id = m.board_id
		JOIN organization_members om ON om.organization_id = b.organization_id AND om.user_id = m.user_id
		JOIN users u ON u.id = m.user_id
		WHERE m.board_id = $1 ORDER BY lower(u.display_name), m.user_id`, boardID); err != nil {
		return nil, err
	}
	members := make([]domain.Member, len(rows))
	for i, row := range rows {
		role, _ := domain.ParseRole(row.Role)
		members[i] = domain.Member{UserID: row.UserID, Name: row.Name, Role: role}
	}
	return members, nil
}

// SetMember adds a member or changes their role.
func (r *Repository) SetMember(ctx context.Context, boardID, userID uuid.UUID, role domain.Role) error {
	return r.exec(ctx, `INSERT INTO kanban_board_members (board_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (board_id, user_id) DO UPDATE SET role = EXCLUDED.role`, boardID, userID, role.String())
}

// RemoveMember deletes the grant of a user.
func (r *Repository) RemoveMember(ctx context.Context, boardID, userID uuid.UUID) error {
	return r.exec(ctx, `DELETE FROM kanban_board_members WHERE board_id = $1 AND user_id = $2`, boardID, userID)
}

type listRow struct {
	ID         uuid.UUID  `db:"id"`
	BoardID    uuid.UUID  `db:"board_id"`
	Name       string     `db:"name"`
	Rank       string     `db:"rank"`
	ArchivedAt *time.Time `db:"archived_at"`
}

const listColumns = `id, board_id, name, rank, archived_at`

// Lists returns every list of the board in order.
func (r *Repository) Lists(ctx context.Context, boardID uuid.UUID) ([]domain.List, error) {
	var rows []listRow
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT `+listColumns+` FROM kanban_lists WHERE board_id = $1 ORDER BY rank`, boardID); err != nil {
		return nil, err
	}
	lists := make([]domain.List, len(rows))
	for i, row := range rows {
		lists[i] = domain.List(row)
	}
	return lists, nil
}

// List returns one list.
func (r *Repository) List(ctx context.Context, id uuid.UUID) (domain.List, error) {
	var row listRow
	err := r.one(ctx, &row, domain.ErrListNotFound, `SELECT `+listColumns+` FROM kanban_lists WHERE id = $1`, id)
	return domain.List(row), err
}

// InsertList stores a list.
func (r *Repository) InsertList(ctx context.Context, l domain.List) error {
	return r.exec(ctx, `INSERT INTO kanban_lists (id, board_id, name, rank) VALUES ($1, $2, $3, $4)`, l.ID, l.BoardID, l.Name, l.Rank)
}

// UpdateList saves the name and the archive mark of a list.
func (r *Repository) UpdateList(ctx context.Context, l domain.List) error {
	return r.exec(ctx, `UPDATE kanban_lists SET name = $2, archived_at = $3 WHERE id = $1`, l.ID, l.Name, l.ArchivedAt)
}

// SetListRank moves a list.
func (r *Repository) SetListRank(ctx context.Context, id uuid.UUID, rank string) error {
	return r.exec(ctx, `UPDATE kanban_lists SET rank = $2 WHERE id = $1`, id, rank)
}

type cardRow struct {
	ID          uuid.UUID  `db:"id"`
	BoardID     uuid.UUID  `db:"board_id"`
	ListID      uuid.UUID  `db:"list_id"`
	Rank        string     `db:"rank"`
	Title       string     `db:"title"`
	Description string     `db:"description"`
	ArchivedAt  *time.Time `db:"archived_at"`
	Version     int        `db:"version"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DueDate     *string    `db:"due_date"`
	Done        bool       `db:"done"`
	LabelIDs    string     `db:"label_ids"`
	AssigneeIDs string     `db:"assignee_ids"`
	Tasks       int        `db:"tasks"`
	TasksDone   int        `db:"tasks_done"`
	Comments    int        `db:"comment_count"`
	Files       int        `db:"file_count"`
}

func (c cardRow) card() (domain.Card, error) {
	labels, err := parseIDs(c.LabelIDs)
	if err != nil {
		return domain.Card{}, err
	}
	assignees, err := parseIDs(c.AssigneeIDs)
	return domain.Card{
		ID: c.ID, BoardID: c.BoardID, ListID: c.ListID, Rank: c.Rank, Title: c.Title, Description: c.Description,
		ArchivedAt: c.ArchivedAt, Version: c.Version, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		DueDate: c.DueDate, Done: c.Done, LabelIDs: labels, AssigneeIDs: assignees,
		Tasks: c.Tasks, TasksDone: c.TasksDone, CommentCount: c.Comments, Files: c.Files,
	}, err
}

// parseIDs reads the comma separated identifiers of an aggregated column.
func parseIDs(joined string) ([]uuid.UUID, error) {
	ids := []uuid.UUID{}
	if joined == "" {
		return ids, nil
	}
	for _, part := range strings.Split(joined, ",") {
		id, err := uuid.Parse(part)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

const cardColumns = `c.id, c.board_id, c.list_id, c.rank, c.title, c.description, c.archived_at, c.version, c.created_at, c.updated_at,
	to_char(c.due_date, 'YYYY-MM-DD') AS due_date, c.done,
	COALESCE((SELECT string_agg(cl.label_id::text, ',' ORDER BY cl.label_id) FROM kanban_card_labels cl WHERE cl.card_id = c.id), '') AS label_ids,
	COALESCE((SELECT string_agg(a.user_id::text, ',' ORDER BY a.user_id) FROM kanban_card_assignees a WHERE a.card_id = c.id), '') AS assignee_ids,
	(SELECT count(*) FROM kanban_checklists k JOIN kanban_checklist_items i ON i.checklist_id = k.id WHERE k.card_id = c.id) AS tasks,
	(SELECT count(*) FROM kanban_checklists k JOIN kanban_checklist_items i ON i.checklist_id = k.id WHERE k.card_id = c.id AND i.done) AS tasks_done,
	(SELECT count(*) FROM kanban_comments m WHERE m.card_id = c.id) AS comment_count,
	(SELECT count(*) FROM kanban_attachments f WHERE f.card_id = c.id) AS file_count`

// Cards returns every card of the board, in the order of their lists.
func (r *Repository) Cards(ctx context.Context, boardID uuid.UUID) ([]domain.Card, error) {
	var rows []cardRow
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT `+cardColumns+` FROM kanban_cards c WHERE c.board_id = $1 ORDER BY c.list_id, c.rank`, boardID); err != nil {
		return nil, err
	}
	cards := make([]domain.Card, len(rows))
	for i, row := range rows {
		card, err := row.card()
		if err != nil {
			return nil, err
		}
		cards[i] = card
	}
	return cards, nil
}

// Card returns one card.
func (r *Repository) Card(ctx context.Context, id uuid.UUID) (domain.Card, error) {
	var row cardRow
	err := r.one(ctx, &row, domain.ErrCardNotFound, `SELECT `+cardColumns+` FROM kanban_cards c WHERE c.id = $1`, id)
	if err != nil {
		return domain.Card{}, err
	}
	return row.card()
}

// CardPositions returns the order of the cards of a list, archived ones included.
func (r *Repository) CardPositions(ctx context.Context, listID uuid.UUID) ([]port.Position, error) {
	var positions []port.Position
	err := sqlx.SelectContext(ctx, r.q(ctx), &positions, `SELECT id, rank FROM kanban_cards WHERE list_id = $1 ORDER BY rank`, listID)
	return positions, err
}

// SetCardRank changes the order key of a card.
func (r *Repository) SetCardRank(ctx context.Context, id uuid.UUID, rank string) error {
	return r.exec(ctx, `UPDATE kanban_cards SET rank = $2 WHERE id = $1`, id, rank)
}

// InsertCard stores a card.
func (r *Repository) InsertCard(ctx context.Context, c domain.Card, creator uuid.UUID) error {
	return r.exec(ctx, `INSERT INTO kanban_cards (id, board_id, list_id, rank, title, description, created_by, version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		c.ID, c.BoardID, c.ListID, c.Rank, c.Title, c.Description, creator, c.Version, c.CreatedAt, c.UpdatedAt)
}

// UpdateCard saves the editable fields and the position of a card.
func (r *Repository) UpdateCard(ctx context.Context, c domain.Card) error {
	return r.exec(ctx, `UPDATE kanban_cards SET list_id = $2, rank = $3, title = $4, description = $5, archived_at = $6,
		version = $7, updated_at = $8 WHERE id = $1`,
		c.ID, c.ListID, c.Rank, c.Title, c.Description, c.ArchivedAt, c.Version, c.UpdatedAt)
}

// DeleteCard removes a card.
func (r *Repository) DeleteCard(ctx context.Context, id uuid.UUID) error {
	return r.exec(ctx, `DELETE FROM kanban_cards WHERE id = $1`, id)
}
