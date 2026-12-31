-- Kanban roles: a commenter can read a board, comment on its cards and edit its own comments.
-- The role check of the direct grants admits it; owners are never granted to a team.
ALTER TABLE kanban_board_members DROP CONSTRAINT IF EXISTS kanban_board_members_role_check;
ALTER TABLE kanban_board_members ADD CONSTRAINT kanban_board_members_role_check
    CHECK (role IN ('owner', 'editor', 'commenter', 'viewer'));

-- Team grants: every member of the team gets the role on the board. The team belongs to the organization
-- of the board; a team that is deleted (soft) or removed (hard) stops granting access.
CREATE TABLE IF NOT EXISTS kanban_board_teams (
    board_id UUID NOT NULL REFERENCES kanban_boards (id) ON DELETE CASCADE,
    team_id  UUID NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    role     VARCHAR(10) NOT NULL CHECK (role IN ('editor', 'commenter', 'viewer')),
    PRIMARY KEY (board_id, team_id)
);
CREATE INDEX IF NOT EXISTS idx_kanban_board_teams_team ON kanban_board_teams (team_id);
