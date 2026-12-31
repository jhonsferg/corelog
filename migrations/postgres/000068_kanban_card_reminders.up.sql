-- Due date reminders: one row per assignee and card, holding the due date they were last reminded of.
-- A row whose due_date differs from the card's current due date is out of date, so a changed due date
-- allows a new reminder; the primary key makes the claim of a reminder atomic across API instances.
CREATE TABLE IF NOT EXISTS kanban_card_reminders (
    card_id     UUID NOT NULL REFERENCES kanban_cards (id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    due_date    DATE NOT NULL,
    notified_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (card_id, user_id)
);

-- The reminder job scans the cards that still have a due date to check.
CREATE INDEX IF NOT EXISTS idx_kanban_cards_due ON kanban_cards (due_date)
    WHERE due_date IS NOT NULL AND done = false AND archived_at IS NULL;
