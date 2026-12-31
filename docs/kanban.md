# Kanban boards

Lightweight boards of an organization, for teams that do not need projects, issues or workflows. They are separate from the project boards. Code: `modules/kanban`. API: `/api/v1/kanban` (see `openapi.yaml`). The screens are at `/workspace/kanban` (`web/projects/features/kanban`).

## Data

```mermaid
erDiagram
    organizations ||--o{ kanban_boards : owns
    kanban_boards ||--o{ kanban_board_members : grants
    kanban_boards ||--o{ kanban_board_teams : grants
    teams ||--o{ kanban_board_teams : receives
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

A person's role on a board is the strongest of three:

1. the role given to them directly on the board;
2. the role given to each team they belong to. Only teams of the board's organization count, only while the person is still a member of that organization, and never a deleted team. Team grants also apply to private boards;
3. on an organization board, the organization default: owners and admins manage it, members read it, and guests get only what is granted to them.

```mermaid
flowchart TD
    A[Request] --> B{Member of the organization?}
    B -- no --> N[No access]
    B -- yes --> T[Strongest of: direct role, roles of their teams]
    T --> C{Board visibility}
    C -- private --> P[That role, if any]
    C -- org --> D{Organization role}
    D -- owner or admin --> O[Owner]
    D -- member --> V[Viewer, or the role above if higher]
    D -- guest --> P
```

| Role | Can |
| --- | --- |
| viewer | read the board, its cards, its members and its teams |
| commenter | everything a viewer does, and comment on cards; edit or delete its own comments, and nothing else |
| editor | everything a commenter does, and add, change, move and archive lists, add, change, move, archive and delete cards, with their labels, people, dates and checklists |
| owner | change, archive and delete the board, and manage its members and its team grants |

Commenters see the comment box and no editing controls on the card, apart from their own comments. Board owners may delete any comment. A person can be put in charge of a card only if they can see the board, including through a team. Guests cannot create boards. The creator of a board owns it, and a board always keeps at least one explicit owner.

### Team grants

An owner gives a team the role of viewer, commenter or editor on a board, with `PUT /kanban/boards/{id}/teams/{team_id}`, and takes it away with `DELETE` on the same path. `GET /kanban/boards/{id}/teams` lists them with the number of active members. A team is never an owner. Organization guests can never be owner, neither directly nor by a team, and granting it is rejected. A team of another organization, or a deleted one, is reported as not found, the same as a team that does not exist, so the answer does not reveal that the team exists.

```mermaid
sequenceDiagram
    participant O as Owner
    participant S as Service
    participant DB as PostgreSQL
    O->>S: PUT /kanban/boards/{id}/teams/{team_id} {role: commenter}
    S->>DB: begin, lock the board (FOR UPDATE), check the owner role
    S->>DB: read the organization of the team (not deleted)
    alt team of another organization or deleted
        S-->>O: 404 kanban.team_not_found
    else same organization
        S->>DB: upsert the team grant in kanban_board_teams
        S-->>O: 204
    end
```

Once granted, every member of the team gets the role on the board from then on; joining or leaving the team, or the organization, changes it with no other step.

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

## Views

A board has three views, chosen with the switcher above the filter: **Tablero** (the lists, with drag and drop), **Tabla** and **Calendario**. The choice is kept in the `view` query parameter (`?view=table` or `?view=calendar`); the board has none, so its URL is unchanged.

- **Tabla** has one row per card: title, list, people in charge (a count, since the board carries only their ids), labels, due date and checklist progress. Columns sort; a click on a row, or on its title, opens the card.
- **Calendario** shows a month of cards by due date, with previous and next month and "Hoy". Cards without a due date are counted below the grid.

Both views apply the board filter and leave out archived lists and cards, as the board does. They only read: dates and other changes are made in the card panel. Calendar days are plain yyyy-MM-dd dates, so no time zone moves a card to another day.

## Notifications

- People newly put in charge of a card are notified, and so are a card's assignees when someone else comments on it. Who can see the board is decided as in [Access](#access), so a team member who sees the board through a team is notified like anyone else, and an assignee who loses the access, directly or through their team, is skipped.
- The notification links to `/kanban/<board>?card=<card>`, which opens the card.
- Due date reminders: every five minutes a periodic job (`kanban-due-reminders`, run by the scheduler, one leader across API instances) notifies each assignee of an open card whose due date is within the next 24 hours or already passed. Due dates count from the start of their day in UTC. The text is `Vence el <date> la tarjeta «<title>»`, and the link is the same as above.
- Each assignee is reminded once per due date: a changed due date allows a new reminder, and the same date is not reminded again. Completed and archived cards, and cards of archived boards, are skipped. An assignee who cannot see the board is skipped and not marked as reminded, so they are reminded if they get access before the card stops being due.
- The reminder is recorded in `kanban_card_reminders` before it is sent, in one atomic statement, so several instances never send the same one and a restart does not resend it. A failed delivery is logged and not retried.
