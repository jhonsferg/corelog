DROP TABLE IF EXISTS kanban_comments;
DROP TABLE IF EXISTS kanban_checklist_items;
DROP TABLE IF EXISTS kanban_checklists;
DROP TABLE IF EXISTS kanban_card_assignees;
DROP TABLE IF EXISTS kanban_card_labels;
DROP TABLE IF EXISTS kanban_labels;
ALTER TABLE kanban_cards DROP COLUMN IF EXISTS done;
ALTER TABLE kanban_cards DROP COLUMN IF EXISTS due_date;
