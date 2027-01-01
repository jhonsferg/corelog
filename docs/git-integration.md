# Git integration

CoreLog links commits, branches and pull or merge requests to issues. A project administrator creates a
connection for a GitHub or GitLab repository; the repository host then sends webhook deliveries to CoreLog,
and each issue key it finds is linked to the issue of the project.

The integration only receives events. CoreLog never calls the GitHub or GitLab API, and it does not move
issues when a merge request is merged.

## Set up a connection

1. A project manager (a project lead or an organization administrator) calls
   `POST /api/v1/projects/{project}/git/connections` with `provider` (`github` or `gitlab`) and a `name`.
2. The response carries `webhook_url` and `secret`. The secret is returned only in this response; keep it
   until the webhook is configured.
3. In the repository host, add a webhook with:
   - **URL**: `webhook_url`.
   - **GitHub**: content type `application/json`, secret `secret`, events *Push* and *Pull requests*.
     GitHub signs each body with HMAC-SHA256 and sends the signature in `X-Hub-Signature-256`.
   - **GitLab**: the secret token `secret`, triggers *Push events* and *Merge request events*. GitLab
     sends the token in `X-Gitlab-Token`.

`GET /api/v1/projects/{project}/git/connections` lists the connections of a project without their secrets.
`DELETE /api/v1/projects/{project}/git/connections/{id}` removes a connection together with its deliveries
and links. A new secret cannot be read again; delete the connection and create a new one to rotate it.

## How a delivery is processed

1. The receiver reads at most 1 MiB. A larger body is refused with `413`.
2. The connection is loaded by id. An unknown connection and a wrong credential both answer `401`, so the
   receiver does not reveal which connection ids exist.
3. The credential is checked in constant time: the GitHub HMAC over the raw body, or the GitLab token
   compared with the stored secret.
4. The delivery id (`X-GitHub-Delivery` or `X-Gitlab-Event-UUID`) is required; without it the answer is `422`.
5. Events the integration does not use (for example `ping`, tag pushes, pipelines) are acknowledged with
   `status: ignored` and link nothing.
6. In one transaction the delivery id is recorded and the issue links are created. A delivery id that was
   already recorded is acknowledged with `status: duplicate` and changes nothing, so a redelivery never
   links twice.

## Which text is scanned, and what is linked

Issue keys (`PROJECT-n`, for example `KAN-12`) are found in:

| Event | Scanned text | Link kind |
| --- | --- | --- |
| Push | Branch name (`refs/heads/...`) | `branch` |
| Push | Each commit message | `commit` |
| Pull request (GitHub) | Title, body and head branch | `pull_request` |
| Merge request (GitLab) | Title, description and source branch | `merge_request` |

Matching rules:

- The key is case-insensitive, so a branch `feature/kan-12-login` matches `KAN-12`.
- A key must not touch another letter or digit, so `1KAN-12` and `KAN-12abc` do not match.
- The key is only linked when its project is the project of the connection. A key of another project is
  ignored even when the issue exists.
- Deleted issues and deleted projects are never linked.

Stored per link: the kind, the reference (commit id, branch name or request number), a title of at most
200 characters (the first line of the commit message, or the request title), and the URL when it is an
absolute `http` or `https` address of at most 2000 characters. Commit messages, bodies and descriptions are
read to find keys and are not stored.

## Who can see what

- `GET /api/v1/issues/{id}/git-links` follows the issue's visibility. A caller who cannot browse the
  project gets `404`, the same answer as for a missing issue.
- Connections are managed by project managers only (scope `pM` in the authorization registry).
- The webhook receiver is public (`security: []` in `openapi.yaml`); its protection is the signature or
  token check above.

## Secrets

Signing secrets are 32 random bytes, hex encoded. They are stored encrypted with AES-GCM using the same key
as the outgoing webhook secrets (`APP_ENCRYPTION_KEY`, or a key derived from `JWT_SECRET` when it is not set).
The associated data differs from the webhook secrets, so a sealed value cannot be used in the other feature.

## Data model

Migration `000071_git_integration` creates three tables:

- `git_connections`: project, provider, name, encrypted secret, creator, creation time.
- `git_deliveries`: one row per accepted delivery, keyed by connection and delivery id.
- `git_issue_links`: one row per issue, connection, kind and reference, unique on those four columns.

Deleting a project, a connection or an issue removes the rows that depend on it.

## Endpoints

| Method | Path | Who |
| --- | --- | --- |
| `POST` | `/api/v1/projects/{project}/git/connections` | Project managers |
| `GET` | `/api/v1/projects/{project}/git/connections` | Project managers |
| `DELETE` | `/api/v1/projects/{project}/git/connections/{id}` | Project managers |
| `GET` | `/api/v1/issues/{id}/git-links` | Anyone who can browse the issue |
| `POST` | `/api/v1/git/connections/{id}/webhook` | Repository host (signed) |

The contract is in `openapi.yaml` under the `git` tag.

## Sequence

```mermaid
sequenceDiagram
    autonumber
    actor Admin as Project manager
    participant API as CoreLog API
    participant Host as GitHub or GitLab
    participant DB as PostgreSQL

    Admin->>API: POST /projects/{project}/git/connections
    API->>DB: store connection, secret sealed with AES-GCM
    API-->>Admin: webhook_url and secret (once)
    Admin->>Host: configure webhook with URL and secret

    Host->>API: POST /git/connections/{id}/webhook (push or PR/MR event)
    API->>DB: load connection and open secret
    alt credential invalid or connection unknown
        API-->>Host: 401
    else delivery id missing
        API-->>Host: 422
    else event not used
        API-->>Host: 202 status ignored
    else valid event
        API->>DB: BEGIN
        API->>DB: insert delivery (connection, delivery id)
        alt delivery already recorded
            API->>DB: no further writes
            API->>DB: COMMIT (nothing changed)
            API-->>Host: 202 status duplicate
        else first time
            loop each issue key in branch, commit or request text
                API->>DB: find live issue of this project by key
                API->>DB: insert link (ignored if it exists)
            end
            API->>DB: COMMIT
            API-->>Host: 202 status processed, links count
        end
    end

    Note over Admin,API: Later, any user who can browse the issue
    Admin->>API: GET /issues/{id}/git-links
    API->>DB: issue project, then links of the issue
    API-->>Admin: links (kind, ref, title, url)
```

## From the app

A project manager opens **Settings > Integrations** in the project (`/projects/{key}/settings/integrations`).
The page lists the connections of the project. **New connection** asks for the provider and a name, then
shows the webhook URL and the secret with copy buttons and the setup steps for that provider. The secret stays
on screen until the person confirms they copied it, and it is never shown again. Deleting a connection asks for
confirmation; its deliveries and links go with it. Other project members see a notice instead of the list, and
an archived project shows the connections read only.
