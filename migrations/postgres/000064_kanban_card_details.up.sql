ALTER TABLE kanban_cards ADD COLUMN IF NOT EXISTS due_date DATE NULL;
ALTER TABLE kanban_cards ADD COLUMN IF NOT EXISTS done BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE IF NOT EXISTS kanban_labels (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id UUID NOT NULL REFERENCES kanban_boards (id) ON DELETE CASCADE,
    name     VARCHAR(40) NOT NULL DEFAULT '',
    color    VARCHAR(20) NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_kanban_labels_board ON kanban_labels (board_id);

CREATE TABLE IF NOT EXISTS kanban_card_labels (
    card_id  UUID NOT NULL REFERENCES kanban_cards (id) ON DELETE CASCADE,
    label_id UUID NOT NULL REFERENCES kanban_labels (id) ON DELETE CASCADE,
    PRIMARY KEY (card_id, label_id)
);

CREATE TABLE IF NOT EXISTS kanban_card_assignees (
    card_id UUID NOT NULL REFERENCES kanban_cards (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    PRIMARY KEY (card_id, user_id)
);

CREATE TABLE IF NOT EXISTS kanban_checklists (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id  UUID NOT NULL REFERENCES kanban_cards (id) ON DELETE CASCADE,
    title    VARCHAR(120) NOT NULL,
    position BIGINT GENERATED ALWAYS AS IDENTITY
);
CREATE INDEX IF NOT EXISTS idx_kanban_checklists_card ON kanban_checklists (card_id);

CREATE TABLE IF NOT EXISTS kanban_checklist_items (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    checklist_id UUID NOT NULL REFERENCES kanban_checklists (id) ON DELETE CASCADE,
    text         VARCHAR(500) NOT NULL,
    done         BOOLEAN NOT NULL DEFAULT false,
    position     BIGINT GENERATED ALWAYS AS IDENTITY
);
CREATE INDEX IF NOT EXISTS idx_kanban_checklist_items_list ON kanban_checklist_items (checklist_id);

CREATE TABLE IF NOT EXISTS kanban_comments (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id    UUID NOT NULL REFERENCES kanban_cards (id) ON DELETE CASCADE,
    author_id  UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    body       VARCHAR(2000) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    position   BIGINT GENERATED ALWAYS AS IDENTITY
);
CREATE INDEX IF NOT EXISTS idx_kanban_comments_card ON kanban_comments (card_id);
