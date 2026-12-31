package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

// strongestTeamRole orders the team roles of a board so that the strongest comes first.
const strongestTeamRole = `CASE bt.role WHEN 'editor' THEN 3 WHEN 'commenter' THEN 2 ELSE 1 END DESC`

// TeamOrganization returns the organization of a team. A deleted or unknown team is domain.ErrTeamNotFound.
func (r *Repository) TeamOrganization(ctx context.Context, teamID uuid.UUID) (uuid.UUID, error) {
	var org uuid.UUID
	err := r.one(ctx, &org, domain.ErrTeamNotFound, `SELECT organization_id FROM teams WHERE id = $1 AND deleted_at IS NULL`, teamID)
	return org, err
}

// TeamGrant returns the strongest role that a team of the user gives on the board.
func (r *Repository) TeamGrant(ctx context.Context, boardID, userID uuid.UUID) (domain.Role, error) {
	var name string
	err := r.one(ctx, &name, nil, `SELECT bt.role FROM kanban_board_teams bt
		JOIN kanban_boards b ON b.id = bt.board_id
		JOIN teams t ON t.id = bt.team_id AND t.deleted_at IS NULL AND t.organization_id = b.organization_id
		JOIN team_members tm ON tm.team_id = t.id AND tm.user_id = $2
		WHERE bt.board_id = $1 ORDER BY `+strongestTeamRole+` LIMIT 1`, boardID, userID)
	role, _ := domain.ParseRole(name)
	return role, err
}

// TeamGrants returns the teams with a role on the board, with their number of active members.
func (r *Repository) TeamGrants(ctx context.Context, boardID uuid.UUID) ([]domain.TeamGrant, error) {
	var rows []struct {
		TeamID      uuid.UUID `db:"team_id"`
		Name        string    `db:"name"`
		Role        string    `db:"role"`
		MemberCount int       `db:"member_count"`
	}
	if err := sqlx.SelectContext(ctx, r.q(ctx), &rows, `SELECT bt.team_id, t.name, bt.role,
		(SELECT COUNT(*) FROM team_members tm JOIN users u ON u.id = tm.user_id AND u.deactivated_at IS NULL WHERE tm.team_id = t.id) AS member_count
		FROM kanban_board_teams bt
		JOIN kanban_boards b ON b.id = bt.board_id
		JOIN teams t ON t.id = bt.team_id AND t.deleted_at IS NULL AND t.organization_id = b.organization_id
		WHERE bt.board_id = $1 ORDER BY lower(t.name), bt.team_id`, boardID); err != nil {
		return nil, err
	}
	grants := make([]domain.TeamGrant, len(rows))
	for i, row := range rows {
		role, _ := domain.ParseRole(row.Role)
		grants[i] = domain.TeamGrant{TeamID: row.TeamID, Name: row.Name, Role: role, MemberCount: row.MemberCount}
	}
	return grants, nil
}

// SetTeamGrant gives a team a role on the board, or changes it.
func (r *Repository) SetTeamGrant(ctx context.Context, boardID, teamID uuid.UUID, role domain.Role) error {
	return r.exec(ctx, `INSERT INTO kanban_board_teams (board_id, team_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (board_id, team_id) DO UPDATE SET role = EXCLUDED.role`, boardID, teamID, role.String())
}

// RemoveTeamGrant takes the role of a team away from the board.
func (r *Repository) RemoveTeamGrant(ctx context.Context, boardID, teamID uuid.UUID) error {
	res, err := r.q(ctx).ExecContext(ctx, `DELETE FROM kanban_board_teams WHERE board_id = $1 AND team_id = $2`, boardID, teamID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return domain.ErrTeamGrantNotFound
	}
	return nil
}
