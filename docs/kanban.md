# Kanban boards

Lightweight boards of an organization, for teams that do not need projects, issues or workflows. They are separate from the project boards. Code: `modules/kanban`. API: `/api/v1/kanban` (see `openapi.yaml`). The screens are at `/workspace/kanban` (`web/projects/features/kanban`).

## Data

```mermaid
erDiagram
    organizations ||--o{ kanban_boards : owns
    kanban_boards ||--o{ kanban_board_members : grants
    kanban_boards ||--o{ kanban_lists : has
    kanban_lists ||--o{ kanban_cards : holds
    kanban_boards ||--o{ kanban_labels : defines
    kanban_cards }o--o{ kanban_labels : carries
    kanban_cards }o--o{ users : assigned
    kanban_cards ||--o{ kanban_checklists : has
    kanban_checklists ||--o{ kanban_checklist_items : lists
    kanban_cards ||--o{ kanban_comments : discussed
    kanban_cards ||--o{ kanban_attachments : holds
    kanban_boards ||--o{ kanban_activity : records
    users ||--o{ kanban_board_members : receives
```

## Access

A board belongs to one organization and only answers while that organization is the active one (`X-Organization-ID`). Someone who cannot see a board gets 404.

```mermaid
flowchart TD
    A[Request] --> B{Member of the organization?}
    B -- no --> N[No access]
    B -- yes --> C{Board visibility}
    C -- private --> G[Role given on the board, if any]
    C -- org --> D{Organization role}
    D -- owner or admin --> O[Owner]
    D -- member --> V[Viewer, or the role given on the board if higher]
    D -- guest --> G
```

| Role | Can |
| --- | --- |
| viewer | read the board, its cards and its members |
| editor | add, change, move and archive lists, add, change, move, archive and delete cards, with their labels, people, dates, checklists and comments |
| owner | change, archive and delete the board and manage its members |

Only editors comment; authors edit their comments, and board owners may delete any. A person can be put in charge of a card only if they can see the board. Guests cannot create boards. The creator of a board owns it, and a board always keeps at least one explicit owner.

## Order and concurrency

Lists and cards are ordered by a text rank (`platform/rank`): a move writes only the moved item, and a list is spread again when its ranks grow too long. Every change locks the board row, so changes of one board run one at a time.

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Service
    participant DB as PostgreSQL
    C->>S: POST /kanban/cards/{id}/move
    S->>DB: begin, lock the board (FOR UPDATE)
    S->>DB: read role, target list and card ranks
    S->>DB: update list and rank of the card
    S->>DB: commit
    S-->>C: 200 card
```

Editing a board or a card sends its `version`; a stale one gets 409 `kanban.version_conflict`. Moves do not need it: the last one wins.

## Files, history, templates and export

- Editors attach files of up to 10 MB to a card, 50 at most. Anyone who can see the board downloads them, always as a file to save.
- The board keeps a history of what happened to its lists and cards; the last 100 entries are shown.
- A new board can start from one of five built-in layouts.
- Export produces a JSON document with lists, cards, labels and checklists. People, comments and files are not included.

## Notifications

- People newly put in charge of a card are notified, and so are a card's assignees when someone else comments on it.
- The notification links to `/kanban/<board>?card=<card>`, which opens the card.
- Due date reminders: every five minutes a periodic job (`kanban-due-reminders`, run by the scheduler, one leader across API instances) notifies each assignee of an open card whose due date is within the next 24 hours or already passed. Due dates count from the start of their day in UTC. The text is `Vence el <date> la tarjeta «<title>»`, and the link is the same as above.
- Each assignee is reminded once per due date: a changed due date allows a new reminder, and the same date is not reminded again. Completed and archived cards, and cards of archived boards, are skipped. An assignee who cannot see the board is skipped and not marked as reminded, so they are reminded if they get access before the card stops being due.
- The reminder is recorded in `kanban_card_reminders` before it is sent, in one atomic statement, so several instances never send the same one and a restart does not resend it. A failed delivery is logged and not retried.
