-- Kanban boards: lightweight boards of an organization, separate from the project boards.
CREATE TABLE IF NOT EXISTS kanban_boards (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name            VARCHAR(120) NOT NULL CHECK (char_length(btrim(name)) > 0),
    description     TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 2000),
    visibility      VARCHAR(10) NOT NULL CHECK (visibility IN ('private', 'org')),
    background      VARCHAR(20) NOT NULL DEFAULT 'blue',
    created_by      UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    archived_at     TIMESTAMPTZ NULL,
    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_kanban_boards_org ON kanban_boards (organization_id);

CREATE TABLE IF NOT EXISTS kanban_board_members (
    board_id UUID NOT NULL REFERENCES kanban_boards (id) ON DELETE CASCADE,
    user_id  UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role     VARCHAR(10) NOT NULL CHECK (role IN ('owner', 'editor', 'viewer')),
    PRIMARY KEY (board_id, user_id)
);

CREATE TABLE IF NOT EXISTS kanban_lists (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id    UUID NOT NULL REFERENCES kanban_boards (id) ON DELETE CASCADE,
    name        VARCHAR(120) NOT NULL CHECK (char_length(btrim(name)) > 0),
    rank        TEXT COLLATE "C" NOT NULL,
    archived_at TIMESTAMPTZ NULL,
    CONSTRAINT kanban_lists_board_rank_key UNIQUE (board_id, rank) DEFERRABLE INITIALLY DEFERRED
);

CREATE TABLE IF NOT EXISTS kanban_cards (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id    UUID NOT NULL REFERENCES kanban_boards (id) ON DELETE CASCADE,
    list_id     UUID NOT NULL REFERENCES kanban_lists (id) ON DELETE CASCADE,
    rank        TEXT COLLATE "C" NOT NULL,
    title       VARCHAR(200) NOT NULL CHECK (char_length(btrim(title)) > 0),
    description TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 10000),
    created_by  UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    archived_at TIMESTAMPTZ NULL,
    version     INT NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    CONSTRAINT kanban_cards_list_rank_key UNIQUE (list_id, rank) DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX IF NOT EXISTS idx_kanban_cards_board ON kanban_cards (board_id);
