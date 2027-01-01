# Changelog

All notable changes to CoreLog are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [semantic versioning](https://semver.org/).

## [Unreleased]

### Added

- **Claim an issue:** `POST /api/v1/issues/{id}/claim` assigns an unassigned issue to the caller in one conditional write. It returns 200 with the issue, also when the caller is already the assignee, and 409 `issue.already_assigned` when someone else holds it. It needs the same permission as assigning.

### Security

- Personal API tokens can no longer reach `/me/consents`; like the other account paths, it is limited to real sessions.

## [2.0.0] - 2026-12-31

Version 2.0 turns CoreLog, a single-space issue tracker, into a complete work management platform: organizations, projects, workflows, boards, search, reports, automation and integrations, with a new Angular interface, and adds Kanban boards, chat and video meetings. **Breaking change:** the root `docker-compose.yaml` now needs a `.env` with generated secrets (`scripts/install.sh`) and publishes only the web. To upgrade an earlier installation, follow the guide in `docs/deployment.md` and take a backup first.

### Added

- **Board views:** table and calendar views of a Kanban board.
- **Organizations and teams:** organizations as the top level, with members, invitations by link, roles (owner, administrator, member, guest), teams with a role in projects, catalogs of types, priorities and resolutions, custom fields and organization statuses. Existing installations move into a default organization.
- **Projects:** templates (Scrum, Kanban, task and bug tracking), unique key per organization, open or private visibility, per-project roles and permission schemes, archive and restore, favorites and recents, versions and components.
- **Issues:** epic, story and subtask hierarchy, links, labels, comments with mentions and edits, time logging and estimates, clone, move and convert, bulk actions, attachments, watchers and CSV export.
- **Workflow engine:** per-project statuses and transitions with a visual editor, conditions, validators and post actions.
- **Boards, backlog, sprints and releases:** board with WIP limits, sortable backlog, full sprint cycle with report and burndown, versions and releases.
- **CoreQL search**, saved filters and filter subscriptions.
- **Personal notes**, linkable to issues.
- **Time and reports:** timesheets and per-project reports.
- **Dashboards, roadmap and calendar:** dashboards with gadgets, per-project roadmap, calendar with recurring events and ICS subscription.
- **Notifications:** per-organization and per-project schemes, personal preferences (in-app, immediate email or daily digest), email queue with retries, real-time stream (`GET /api/v1/notifications/stream`, SSE) and security alert for new sign-ins with the "It wasn't me" action.
- **Automation:** rules with triggers, conditions and actions, a builder in the UI, loop protection and execution limits.
- **Integrations:** signed webhooks with retries and queryable deliveries, personal API tokens with scopes and expiry, CSV issue import with a wizard, and JSON project export.
- **Security and compliance:** two-step verification with recovery codes, revocable sessions, lockout after failed attempts, rate limits, email verification, password policy, audit log with export and configurable retention, legal consents at registration with versioned documents, phone with country code and account deactivation.
- **Deployment:** production compose with every configuration variable, volumes for attachments, avatars, logos and imports, *healthchecks*, backup before each deployment and an upgrade, reverse proxy and TLS guide in `docs/deployment.md`.
- **Kanban boards:** boards with lists and cards, created from templates; card details with due dates, people in charge, labels, checklists, comments, attachments and history; filters and export. Board access goes to people or teams with the viewer, commenter or editor role; commenters can comment without editing cards.
- **Kanban notifications and reminders:** assignees and commenters get in-app notifications, and assignees of cards due within 24 hours are reminded every five minutes.
- **Chat:** direct messages, groups and public channels inside an organization, with unread counts, a mentions inbox, edit and delete, and a live event stream (SSE) under `/api/v1/chat`.
- **Video meetings:** organization rooms with invitation links, a lobby for guests and host moderation, with media through LiveKit. Optional: they stay disabled until the `LIVEKIT_*` variables are set.
- **PDF and Excel export:** `/api/v1/documents` renders table rows as a PDF report or an XLSX workbook, and the Kanban board export uses it (one row per card).
- **Quick install:** `scripts/install.sh` (or `scripts/install.ps1` on Windows) creates `.env` with generated secrets and starts the stack with Docker Compose.
- **Quality:** authorization audit of every route, performance tests with 20,000 issues, Playwright suite in three sizes and two themes, accessibility scan and backend coverage threshold.

### Changed

- **Interface rewritten in Angular 21** (portal, workspace and administration, with `core`, `ui` and `features` libraries), replacing the previous React interface.
- **Performance:** new indexes for lists, boards, backlog and search; batched queries without N+1.
- **Soft delete** on 18 tables (organizations, projects, issues, comments, notes, dashboards, rules, webhooks and others): deleted items are hidden and can be restored instead of being erased immediately. Revoked API tokens are hidden from the list, with a toggle to show them.
- Data seeding (`cmd/seed`) is driven by the environment: the password comes from `SEED_PASSWORD`, and `--force-reset` refuses to empty a database with real accounts unless `SEED_ALLOW_DATA_LOSS=yes`.
- Backend tests run with `-p 2` and the pipeline enforces a minimum coverage of 70%.
- **Modular monolith:** the backend is split into Go modules under `modules/` and `platform/`, joined by `go.work`, with the `api`, `worker` and `scheduler` binaries in `cmd/`. The services planned earlier were dropped.
- **License:** CoreLog is licensed under the GNU AGPL-3.0 (see `LICENSE`).
- **Breaking:** the root `docker-compose.yaml` now requires a `.env` file: every secret is marked as required and Compose refuses to start without it. Run `scripts/install.sh` or `scripts/install.ps1` to create it. Only the web application is published, on `127.0.0.1:5173` by default (`CORELOG_BIND_ADDRESS` and `CORELOG_WEB_PORT` change this); PostgreSQL and the API are no longer published on the host.

### Security

- Complete authorization audit: every route decides permissions in the use cases, hidden resources answer 404 and visible ones without permission answer 403; isolation between organizations is verified by tests.
- AES-GCM encryption of 2FA secrets and webhook signing secrets; API and session tokens are stored only as hashes.
- SSRF protection in webhooks (private addresses rejected in production), security headers and optional HSTS, JSON body size limit and HTTP server timeouts.
- Immediate alert on a new sign-in, with the option to close that session from the alert itself.
- Logs contain no passwords, tokens or secrets; no CORS headers when there are no valid origins.
- Sessions renew through a rotating, single-use refresh cookie; expired access tokens are reported so that clients renew them.

### Deprecated

- The `CORS_ALLOWED_ORIGIN` variable (a single origin) is kept for compatibility; use `CORS_ALLOWED_ORIGINS`.
- The `make ui-install`, `ui-dev`, `ui-build`, `ui-lint` and `ui-test` aliases are kept out of habit; use the `web-*` targets.

### Removed

- The React interface (`ui/` folder), replaced by the Angular workspace in `web/`.
- The SQL sample data script, replaced by `cmd/seed`.
- The OIDC sign-in of the web application, the Garage object storage deployment and the code that only served the extracted services.

### Known limitations

- The included legal texts (privacy, data processing, terms, cookies, communications) are drafts: they require legal review before being used with real people.
- There is no real SMS provider: the phone verification code does not reach any device.
- Statuses and memberships are still deleted permanently (no soft delete or restore).
- Permanent purging of soft-deleted items (`PURGE_ENABLED`, configurable 30-day retention) is implemented with a dry-run mode (`PURGE_DRY_RUN=true` by default): check its counts in the scheduled jobs console before actually enabling it. It does not purge deleted comments, work logs or calendar events.
- With several API replicas, background jobs may be duplicated; run them in a single replica.
- Video meetings need a LiveKit server, and joining a room requires an account.
