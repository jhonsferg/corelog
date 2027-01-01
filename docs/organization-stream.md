# Organization live changes

`GET /api/v1/organizations/{org}/stream` is a Server-Sent Events channel that tells the members of an organization
that a project or a kanban board changed, so the open screen can load the change again. It carries identifiers
only. It never carries the content of a change, so the client reads the data through the REST routes as usual.

The code lives in `platform/orgstream` (the stream, the consumer and the access ports), `platform/sse` (the hub
and the bus shared with the notification stream), `modules/kanban/application/usecase` (the board change event)
and `cmd/internal/app/org_stream_wiring.go` (the adapters and the runtime).

## Data flow

```mermaid
flowchart LR
    subgraph Writes["Write paths, same transaction as the change"]
        IssueWrite["Issue services"] --> Outbox[("domain_events")]
        KanbanWrite["Kanban writeAt"] --> Outbox
    end
    Outbox --> Dispatcher["Runtime org-changes<br/>one active dispatcher (advisory lock, cursor)"]
    Dispatcher -->|"allowlisted types, ids only"| Notify[("PostgreSQL NOTIFY kind g")]
    Notify --> InstanceA["API instance A<br/>LISTEN, then hub"]
    Notify --> InstanceB["API instance B<br/>LISTEN, then hub"]
    InstanceA --> StreamA["Each subscriber:<br/>member? may browse project? may view board?"]
    InstanceB --> StreamB["Each subscriber:<br/>member? may browse project? may view board?"]
```

The dispatcher reads the outbox in order and keeps a cursor per consumer, so a restart resumes where it stopped. Only
one process dispatches at a time. A slow subscriber never blocks the publisher: the hub drops a subscriber whose
buffer (32 signals) is full, and that subscriber reconnects.

## Connection lifecycle

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API
    participant D as Access (org, permissions, kanban)
    participant H as Hub
    C->>A: GET /organizations/{org}/stream (Bearer session)
    A->>D: IsMember(user, org)
    alt not a member, or missing
        A-->>C: 404 organization not found
    else member
        A-->>C: 200 text/event-stream, retry 3000
        A->>H: SubscribeOrg(user, org, session)
        loop every signal of the org
            H-->>A: change signal
            A->>D: CanBrowseProject / CanViewBoard (cached per window)
            A-->>C: event change (only if visible)
        end
        loop every 60 s
            A->>D: IsMember, session still open?
            alt revoked
                A-->>C: event org access_revoked or session_revoked
                A-->>C: closes
            end
        end
    end
```

## Events

| Event | Data | Meaning |
|---|---|---|
| `change` | `type`, `project_id` and/or `board_id`, `entity_type`, `entity_id`, `actor_id`, `at` | A change the caller may see. Reload the affected resource. |
| `org` | `type`: `stream_replaced`, `access_revoked`, `session_revoked` | The channel changed state. `access_revoked` and `session_revoked` must not be reconnected. |

Allowed change types (`platform/orgstream/change.go`): `issue.created`, `issue.updated`, `issue.transitioned`,
`issue.deleted`, `issue.restored`, `issue.link_added`, `issue.link_removed` and `kanban.board_changed`. Comments and
worklogs are not sent: a comment can have a restricted visibility, and the event would reveal that it exists.

## Security

- **Membership.** Only members of the organization subscribe. A non-member gets the same 404 as a missing
  organization. API tokens are refused with 403, the same as the notification stream.
- **Per-event permission.** A change is forwarded only when the caller may browse every project it names
  (`browse_project`) and view every board it names (kanban visibility and grants). A change that names neither is
  never forwarded. The check fails closed: an error drops the change.
- **Removed members.** Membership, the session and the permission decisions are checked again every 60 seconds.
  A removed member stops receiving changes at the next check, and the stream ends with `access_revoked`. The
  window is at most 60 seconds.
- **Per-user limit.** A user holds up to 3 organization channels across all organizations. The oldest one is
  closed with `stream_replaced`. These channels are counted apart from the 5 notification channels.
- **Identifiers only.** No title, summary, comment or field value is read from the outbox payload or sent.

## Limits

- **Several API replicas.** The hub is in memory in each process. A change reaches the channels of other replicas
  only through PostgreSQL `LISTEN`/`NOTIFY` on the session connection. While an instance's listener is down, it
  delivers to its own channels only, so clients connected to it can miss changes until they reload. The stream
  holds no replay, so a reconnection does not recover the missed events. Clients must reload the screen after a
  reconnection.
- **Dispatcher placement.** The `org-changes` runtime must run in a worker or in the `all` role. With `ROLE=http`
  alone, no change is dispatched. The runtime is a single active consumer per database, with a lag of about one
  second.
- **Proxies.** A reverse proxy in front of the API must not buffer the stream. The notification stream has an exact
  location in `web/nginx/default.conf.template` and in `docs/deployment.md`; the organization stream needs the same
  settings (`proxy_buffering off`, long read timeout) on every proxy it goes through. This change does not alter
  the web configuration.
- **Delivery.** Best effort. A slow channel is dropped. The outbox is at least once, so the client can receive a
  repeated change, which is only a repeated reload.
- **Message size.** A change is about 300 bytes of JSON. PostgreSQL `NOTIFY` accepts 8000 bytes, and the consumer
  drops any change above 1024 bytes.

## Kanban events

Kanban publishes `kanban.board_changed` from its write path (`writeAt`), in the transaction of the change, with the
board id in the payload. Read-only calls publish nothing. A failure to write the outbox row rolls the change back,
the same rule as the issue events.

## Web client

`web/projects/core/src/lib/services/organization-stream.ts` opens the stream with the same fetch, bearer header and
backoff as the notification stream. One connection per organization is shared by every subscriber, and it closes
when the last one leaves, when another organization is watched, or on logout. `access_revoked`, `session_revoked`
and `stream_replaced` end the connection for good. After a reconnection the client emits a `resync` signal, because
the stream keeps no replay. `connectLiveReload` turns the signals into a reload of a screen: the reload is debounced
(500 ms), never overlaps another read, and waits while the user drags or a write or read is in flight. The kanban
board reloads on `kanban.board_changed` for its board; the project board reloads on `issue.*` changes of its project
and on `kanban.board_changed` for its board; the sprints page reloads on `issue.*` changes of its project. Those reloads are silent: the data on screen stays until the new data arrives.
