# CoreLog MCP server

`cmd/mcp` is a [Model Context Protocol](https://modelcontextprotocol.io) server that lets coding agents read and
create CoreLog issues. It speaks MCP over stdio (JSON-RPC 2.0, one message per line) and calls CoreLog's public
HTTP API (`/api/v1`) with a personal access token. Everything it does runs with the permissions of the token's owner.

## Tools

| Tool | Endpoint | Token scope | What it does |
| --- | --- | --- | --- |
| `list_projects` | `GET /projects` | read | Active projects of an organization the user can see. Needs `organization_id`; optional `q`, `page`, `page_size`. |
| `search_issues` | `GET /issues/search` | read | CoreQL query in `jql` (for example `assignee = currentUser()`), optional `order`, `project_id`, paging. |
| `get_issue` | `GET /issues/{id}` | read | One issue by UUID or key (`CORE-12`), with the user's permissions and available transitions. |
| `create_issue` | `POST /issues` | write | Creates an issue from `summary` and `description`; optional `project_id`, `issue_type_id`, `priority_id`, `assignee_id`, `parent_id`, `due_date`. |
| `add_comment` | `POST /issues/{id}/comments` | write | Public comment, or a reply with `parent_id`. |

Tool results are the JSON bodies returned by CoreLog (`data`, and `meta` where the API sends it). Failures come back as
tool errors with CoreLog's code and message, so the agent can correct its input.

### What the token cannot do through this server

- **Internal comments**: `add_comment` only creates public comments.
- **Other operations**: editing or deleting issues or comments, transitions, assignments after creation, worklogs,
  boards, sprints, releases, notifications, imports and exports, and administration are not exposed.
- **Token and account management**: the API refuses tokens on `/auth`, `/me/api-tokens`, `/me/password`,
  `/me/sessions`, `/me/deactivate`, `/me/phone` and `/me/consents`. Create and revoke tokens in the web profile.
- **Admin scope**: the server never asks for it, and CoreLog only grants it to platform administrators.
- **Mentions**: the text of a comment may contain `@[Name](user:UUID)`, but the server does not look up users for you.
- **Key ambiguity**: when an issue key exists in several organizations, pass `organization_id` or use the UUID.

Permissions still apply on top of the scope: a user who cannot see a project gets `404`, and one who cannot create
issues there gets `403`.

## Setup

1. **Create a token.** In CoreLog open **Profile > Access tokens** (`/profile/tokens`) and create one:
   - Scope `read` for `list_projects`, `search_issues` and `get_issue`.
   - Scope `write` (which includes read) if the agent must create issues or comments.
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
           "CORELOG_URL": "https://corelog.example.com",
           "CORELOG_TOKEN": "cl_pat_..."
         }
       }
     }
   }
   ```

   In Claude Code the same server can be added with `claude mcp add corelog -e CORELOG_URL=... -e CORELOG_TOKEN=... -- /absolute/path/to/corelog-mcp`.

4. **Check it.** Ask the agent to list the projects of your organization. If a tool fails, the message says whether the
   token was rejected, the scope is insufficient, or CoreLog could not be reached.

### Configuration

| Variable | Required | Meaning |
| --- | --- | --- |
| `CORELOG_URL` | yes | Origin of the CoreLog deployment, for example `https://corelog.example.com`. `/api/v1` is added for you. |
| `CORELOG_TOKEN` | yes | Personal access token, starts with `cl_pat_`. Never logged or printed. |
| `CORELOG_TIMEOUT` | no | Timeout per call, such as `10s`. Default `15s`, maximum `2m`. |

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
    authz --> domain["Issues, projects,<br/>comments"]
```

```mermaid
sequenceDiagram
    participant A as Agent
    participant M as corelog-mcp
    participant C as CoreLog API
    A->>M: initialize
    M-->>A: protocolVersion, capabilities.tools
    A->>M: notifications/initialized
    A->>M: tools/call search_issues {jql}
    M->>C: GET /api/v1/issues/search?jql=... (Bearer token)
    alt 200
        C-->>M: {data, meta}
        M-->>A: result content (text JSON)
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
- `cmd/mcp/internal/tools`: the five tools, their schemas and argument checks.

The server uses the standard library instead of the official Go SDK to keep the dependency footprint at zero. The
protocol surface it needs is small.

## Verification status

The unit tests in `cmd/mcp/internal/...` use `httptest` servers and fake APIs. They are written but were not executed
in the development environment: `go vet` and `golangci-lint` pass, and a smoke test of the built binary over stdin
returned the expected protocol replies.

Not verified yet: a run against a live CoreLog instance, the behaviour of each MCP client, and the scope of the CoreQL
examples beyond the one in the user guide.
