# CoreLog MCP server

`cmd/mcp` is a [Model Context Protocol](https://modelcontextprotocol.io) server that lets coding agents read CoreLog
issues and work on them: claim an issue, log time, comment, link, run workflow transitions and leave handoff notes.
It speaks MCP over stdio (JSON-RPC 2.0, one message per line) and calls CoreLog's public HTTP API (`/api/v1`) with a
personal access token. Everything it does runs with the permissions of the token's owner.

## Tools

Read tools need a token with read scope or higher. Write tools need write scope.

| Tool | Endpoint | Scope | What it does |
| --- | --- | --- | --- |
| `list_projects` | `GET /projects` | read | Active projects of an organization the user can see. Needs `organization_id`; optional `q`, `page`, `page_size`. |
| `search_issues` | `GET /issues/search` | read | CoreQL query in `jql` (for example `assignee = currentUser()`), optional `order`, `project_id`, paging. |
| `get_issue` | `GET /issues/{id}` | read | One issue by UUID or key (`CORE-12`), with the user's permissions and available transitions. |
| `list_boards` | `GET /projects/{id}/boards` | read | Boards of a project, main board first. Needs `project_id` (UUID). |
| `list_sprints` | `GET /sprints?project_id=` | read | Planned, active and closed sprints of a project. Needs `project_id` (UUID). |
| `list_transitions` | `GET /issues/{id}/transitions` | read | Workflow transitions the user can run on the issue now, with the fields each one requires. |
| `create_issue` | `POST /issues` | write | Creates an issue from `summary` and `description`; optional `project_id`, `issue_type_id`, `priority_id`, `assignee_id`, `parent_id` (UUID version 4), `due_date`. |
| `claim_issue` | `POST /issues/{id}/claim` | write | Claims the issue for the token's user, with no body. See [Claiming work](#claiming-work). |
| `add_comment` | `POST /issues/{id}/comments` | write | Public comment, or a reply with `parent_id`. |
| `handoff_note` | `POST /issues/{id}/comments` | write | Public comment whose text starts with `Handoff:`, for the next person or agent. |
| `log_work` | `POST /issues/{issue}/worklogs` | write | Time entry on an issue: exactly one of `time_spent` or `time_spent_seconds`; optional `started_at`, `description`, `remaining`. Needs the issue UUID. |
| `link_issues` | `POST /issues/{id}/links` | write | Link to another issue by UUID or key. `kind` is `blocks`, `relates`, `duplicates`, `clones`, `causes` or `implements`. |
| `run_transition` | `POST /issues/{id}/transitions` | write | Runs a transition from `list_transitions`. Sends the `fields`, `comment`, `resolution_id`, `assignee_id` and `expected_status_id` the transition asks for. |

Tool results are the JSON bodies returned by CoreLog (`data`, and `meta` or `warnings` where the API sends them).
Failures come back as tool errors with CoreLog's code and message, so the agent can correct its input.

Every tool rejects unknown argument fields, so a misspelled name is reported instead of ignored. UUID arguments are
checked before the call. Text limits follow `openapi.yaml` where it sets one; `parent_id` in `create_issue` must be a
UUID version 4, as the API requires (`add_comment` accepts any UUID for its `parent_id`, as the API does).

### Finding your work

Ask the agent for your work with `search_issues` and `jql` set to `assignee = currentUser()`. `currentUser()` is the
user who owns the token, so the result is the issues assigned to you in projects you can see. Add `project_id` to
narrow it to one project, and `order` such as `updated DESC` to show the most recent first. `list_sprints` and
`list_boards` show the plan of a project once you have its UUID from `list_projects`.

### Claiming work

Several agents can share a project, so the flow below keeps them from working on the same issue:

1. **Claim.** `claim_issue` marks the issue as yours. If another user or agent already holds it, the tool fails with
   a message that says so. Do not retry that issue; pick another one (for example with `search_issues`) and claim it.
2. **Work.** Read the issue with `get_issue`, record time with `log_work` (this endpoint needs the issue UUID, so get
   it from `get_issue` first), comment with `add_comment` and link related issues with `link_issues`.
3. **Hand off or comment.** When you stop before the issue is done, leave a `handoff_note` with the state, what is
   finished and what is left. Use `add_comment` for progress that is not a handoff.
4. **Transition.** Call `list_transitions` to see the moves allowed now and what each one requires. Then call
   `run_transition` with the `transition_id`, the required `fields`, `comment` or `assignee_id`, and the
   `expected_status_id` you read. If the issue changed meanwhile, the call fails with a conflict; read the issue again
   before you decide whether the transition still applies.

### What the token cannot do through this server

- **Internal comments**: `add_comment` and `handoff_note` only create public comments.
- **Other operations**: editing or deleting issues or comments, changing or deleting time entries, creating, moving or
  closing sprints and board cards, moving or converting issues, releases, notifications, imports and exports, and
  administration are not exposed. Reading boards and sprints is exposed; changing them is not.
- **Token and account management**: the API refuses tokens on `/auth`, `/me/api-tokens`, `/me/password`,
  `/me/sessions`, `/me/deactivate`, `/me/phone` and `/me/consents`. Create and revoke tokens in the web profile.
- **Admin scope**: the server never asks for it, and CoreLog only grants it to platform administrators.
- **Mentions**: the text of a comment may contain `@[Name](user:UUID)`, but the server does not look up users for you.
- **Key ambiguity**: when an issue key exists in several organizations, pass `organization_id` or use the UUID.

Permissions still apply on top of the scope: a user who cannot see a project gets `404`, and one who cannot create
issues there gets `403`.

**The token itself is broader than these tools.** The server only exposes the tools above, but a personal access
token acts as its owner and carries its scope on the whole API. A `write` token can call every write endpoint the
owner may use, not only the ones listed here, and anything that obtains the token can call them too. Grant the
narrowest scope the agent needs, keep the token out of shared configuration, and revoke it when the agent stops.

## Setup

1. **Create a token.** In CoreLog open **Profile > Access tokens** (`/profile/tokens`) and create one:
   - Scope `read` for `list_projects`, `search_issues`, `get_issue`, `list_boards`, `list_sprints` and
     `list_transitions`.
   - Scope `write` (which includes read) if the agent must create, comment, claim, link, log time, hand off or run
     transitions.
   - Never choose `admin` for this purpose.
   - Give it an expiry. The maximum lifetime is 366 days. You can hold up to 20 active tokens.
2. **Build the binary** from the repository root (the Go workspace includes `cmd`):

   ```bash
   go build -o corelog-mcp ./cmd/mcp
   ```

3. **Register it in your agent.** Most MCP clients accept a JSON entry like this one. Put the token in the client's
   own secret or environment settings, not in a file under version control:

   ```json
   {
     "mcpServers": {
       "corelog": {
         "command": "/absolute/path/to/corelog-mcp",
         "env": {
           "CORELOG_URL": "https://api.corelog.example.com",
           "CORELOG_TOKEN": "cl_pat_..."
         }
       }
     }
   }
   ```

   In Claude Code the same server can be added with `claude mcp add corelog -e CORELOG_URL=... -e CORELOG_TOKEN=... -- /absolute/path/to/corelog-mcp`.

4. **Check it.** Ask the agent for the projects of your organization. If a tool fails, the message says whether the
   token was rejected, the scope is insufficient, or CoreLog could not be reached.

### Configuration

| Variable | Required | Meaning |
| --- | --- | --- |
| `CORELOG_URL` | yes | Origin of the CoreLog **API** host, for example `https://api.corelog.example.com`. `/api/v1` is added for you. |
| `CORELOG_TOKEN` | yes | Personal access token, starts with `cl_pat_`. Never logged or printed. |
| `CORELOG_TIMEOUT` | no | Timeout per call, such as `10s`. Default `15s`, maximum `2m`. |

Use the API host, not the address of the web application. CoreLog's web host sits behind a bot gate (an Anubis
proof-of-work challenge). A browser passes the challenge, but an agent's HTTP client does not: it receives the
challenge page instead of the JSON answer, and every tool fails. The API host answers with JSON and has no challenge.
Do not point `CORELOG_URL` at the web address.

Startup fails with exit code 2 and a message that names the variable when a setting is missing or invalid.

## Security

- **Transport**: `https` is required. Plain `http` is accepted only for `localhost` and loopback addresses.
  Addresses with user information, a query string or a fragment are rejected.
- **Token handling**: the token is sent only as `Authorization: Bearer` to the configured address. It is not written to
  logs, tool results or error messages, and `Config` prints it as `[redacted]`.
- **Redirects** are not followed, so the token never goes to another host.
- **Limits**: each call has a timeout. A response larger than 4 MiB is rejected. A single incoming message (one line)
  may be at most 4 MiB.
- **Standard output** carries only protocol messages. Diagnostics go to standard error.
- **Revocation**: revoke the token in the profile. The next call fails with `401`.

## Protocol behaviour

- Lifecycle: `initialize` (the server answers with `2025-06-18`, or with the older `2025-03-26` when the client asks
  for it), then `notifications/initialized`. Any other version request gets `2025-06-18`.
- Methods: `initialize`, `ping`, `tools/list`, `tools/call`. Unknown methods return JSON-RPC error `-32601`.
  Notifications get no reply. JSON-RPC batches are accepted.
- The server declares only the `tools` capability (no `listChanged`). It does not provide resources or prompts.
- Requests are handled one at a time. A `notifications/cancelled` message is accepted but cannot interrupt a call
  already in progress.

## Architecture

```mermaid
flowchart LR
    agent["Coding agent<br/>(MCP client)"] -- "JSON-RPC over stdio" --> mcp["corelog-mcp<br/>cmd/mcp"]
    mcp -- "HTTPS, Bearer cl_pat_..." --> api["CoreLog API<br/>/api/v1"]
    api --> authz["Token checks:<br/>scope, session-only paths,<br/>user permissions"]
    authz --> domain["Issues, projects,<br/>comments, worklogs,<br/>transitions"]
```

```mermaid
sequenceDiagram
    participant A as Agent
    participant M as corelog-mcp
    participant C as CoreLog API
    A->>M: initialize
    M-->>A: protocolVersion, capabilities.tools
    A->>M: notifications/initialized
    A->>M: tools/call claim_issue {id}
    M->>C: POST /api/v1/issues/{id}/claim (Bearer token, no body)
    alt 200
        C-->>M: {data}
        M-->>A: result content (text JSON)
    else 409 (held by someone else)
        C-->>M: {error: {code, message}}
        M-->>A: result isError true: pick another issue
    else 401 / 403 / 422
        C-->>M: {error: {code, message, details}}
        M-->>A: result isError true with code and message
    end
```

Package layout:

- `cmd/mcp/main.go`: wiring and stdio loop.
- `cmd/mcp/internal/config`: environment parsing and validation.
- `cmd/mcp/internal/corelog`: HTTP client (timeouts, size limit, redirects refused, error mapping).
- `cmd/mcp/internal/mcp`: JSON-RPC and MCP lifecycle and tools methods, implemented with the standard library.
- `cmd/mcp/internal/tools`: the tools, their schemas and argument checks. `tools.go` holds the issue and comment tools,
  `teamwork.go` the claim, board, sprint, transition, link, worklog and handoff tools.

The server uses the standard library instead of the official Go SDK to keep the dependency footprint at zero. The
protocol surface it needs is small.

## Verification status

Checked on the development machine (Windows, Go 1.27): `gofmt` reports no differences, and `go build ./...`,
`go vet ./...` and `go test ./...` pass inside `cmd/mcp`. The tests in `cmd/mcp/internal/...` use `httptest` servers
and fake APIs, so they check the requests the tools build (paths, queries, bodies, local limits and error mapping)
but not CoreLog's answers.

Not verified yet:

- a run against a live CoreLog instance, including the real answers of the new tools;
- `claim_issue` end to end: its endpoint is being added to the API in parallel, and until it is deployed the call
  fails with `404`;
- the behaviour of each MCP client;
- the scope of the CoreQL examples beyond the one in the user guide.
