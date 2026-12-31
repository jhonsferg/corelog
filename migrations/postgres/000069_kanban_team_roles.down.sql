DROP INDEX IF EXISTS idx_kanban_board_teams_team;
DROP TABLE IF EXISTS kanban_board_teams;

-- Commenters become viewers, the closest role the previous version knows.
UPDATE kanban_board_members SET role = 'viewer' WHERE role = 'commenter';
ALTER TABLE kanban_board_members DROP CONSTRAINT IF EXISTS kanban_board_members_role_check;
ALTER TABLE kanban_board_members ADD CONSTRAINT kanban_board_members_role_check
    CHECK (role IN ('owner', 'editor', 'viewer'));
