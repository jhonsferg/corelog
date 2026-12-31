CREATE TABLE IF NOT EXISTS kanban_attachments (
    id           UUID PRIMARY KEY,
    card_id      UUID NOT NULL REFERENCES kanban_cards (id) ON DELETE CASCADE,
    file_name    VARCHAR(255) NOT NULL,
    content_type VARCHAR(255) NOT NULL,
    size_bytes   BIGINT NOT NULL CHECK (size_bytes > 0),
    storage_key  VARCHAR(32) NOT NULL UNIQUE,
    uploaded_by  UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL,
    position     BIGINT GENERATED ALWAYS AS IDENTITY
);
CREATE INDEX IF NOT EXISTS idx_kanban_attachments_card ON kanban_attachments (card_id);

-- What happened on a board. The card column survives the card, so that its deletion stays in the history.
CREATE TABLE IF NOT EXISTS kanban_activity (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id   UUID NOT NULL REFERENCES kanban_boards (id) ON DELETE CASCADE,
    card_id    UUID NULL,
    actor_id   UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    action     VARCHAR(40) NOT NULL,
    detail     VARCHAR(300) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    position   BIGINT GENERATED ALWAYS AS IDENTITY
);
CREATE INDEX IF NOT EXISTS idx_kanban_activity_board ON kanban_activity (board_id, position DESC);
CREATE INDEX IF NOT EXISTS idx_kanban_activity_card ON kanban_activity (card_id, position DESC);
