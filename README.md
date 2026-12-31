<p align="center">
  <img alt="CoreLog" src="docs/assets/corelog-banner.png" width="640">
</p>

<h1 align="center">CoreLog - Work management platform</h1>

<p align="center">
  Organizations, teams, projects, issues, workflows, boards, sprints, search, reports,
  automation and integrations in a single application.
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=for-the-badge&logo=go&logoColor=white">
  <img alt="chi" src="https://img.shields.io/badge/chi-v5.5.0-007ec6?style=for-the-badge">
  <img alt="sqlx" src="https://img.shields.io/badge/sqlx-v1.4.0-007ec6?style=for-the-badge">
  <img alt="golang-jwt" src="https://img.shields.io/badge/golang--jwt-v5.3.1-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white">
  <img alt="go-playground validator" src="https://img.shields.io/badge/go--playground_validator-v10.30.5-007ec6?style=for-the-badge">
  <img alt="godotenv" src="https://img.shields.io/badge/godotenv-v1.5.1-007ec6?style=for-the-badge">
  <img alt="Angular" src="https://img.shields.io/badge/Angular-21-DD0031?style=for-the-badge&logo=angular&logoColor=white">
  <img alt="PrimeNG" src="https://img.shields.io/badge/PrimeNG-21-007ec6?style=for-the-badge">
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-6.0.3-3178C6?style=for-the-badge&logo=typescript&logoColor=white">
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-18-4169E1?style=for-the-badge&logo=postgresql&logoColor=white">
  <img alt="Docker" src="https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white">
  <img alt="Docker Compose" src="https://img.shields.io/badge/Docker_Compose-v2-2496ED?style=for-the-badge&logo=docker&logoColor=white">
  <img alt="nginx" src="https://img.shields.io/badge/nginx-1.30-009639?style=for-the-badge&logo=nginx&logoColor=white">
  <img alt="golang-migrate" src="https://img.shields.io/badge/golang--migrate-v4.17.1-007ec6?style=for-the-badge">
  <img alt="Node.js" src="https://img.shields.io/badge/Node.js-24-5FA04E?style=for-the-badge&logo=nodedotjs&logoColor=white">
  <img alt="npm" src="https://img.shields.io/badge/npm-11.19.0-CB3837?style=for-the-badge&logo=npm&logoColor=white">
  <img alt="GitHub Actions" src="https://img.shields.io/badge/GitHub_Actions-2088FF?style=for-the-badge&logo=githubactions&logoColor=white">
  <img alt="OpenAPI" src="https://img.shields.io/badge/OpenAPI-3-6BA539?style=for-the-badge&logo=openapiinitiative&logoColor=white">
</p>

CoreLog is a work management platform in the spirit of Jira: it organizes people, projects and issues with configurable workflows, kanban and scrum boards, advanced search, reports and automation.

## Table of contents

- [Features](#features)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Quick start](#quick-start)
- [Sample data (seed)](#sample-data-seed)
- [Scripts and commands](#scripts-and-commands)
- [Environment variables](#environment-variables)
- [Testing](#testing)
- [Continuous integration and delivery](#continuous-integration-and-delivery)
- [Deployment](#deployment)
- [Troubleshooting](#troubleshooting)
- [Documentation](#documentation)
- [Project conventions](#project-conventions)

## Features

| Area | What it includes |
|---|---|
| Organizations and teams | Organizations with members and invitations, roles, teams with project access, catalogs and custom fields |
| Projects | Scrum, Kanban, task and bug templates; unique key, visibility, per-project roles and permissions, archiving, favorites, versions and components |
| Issues | Epic, story and subtask hierarchy, links, comments, attachments, watchers, time logging, bulk actions and export |
| Workflows | Per-project statuses and transitions with a visual editor, conditions and post actions |
| Boards, backlog, sprints and releases | Board with WIP limits, sortable backlog, sprint cycle with report and burndown, versions |
| Search | CoreQL query language, saved filters and subscriptions |
| Notes | Personal notes that can be linked to issues |
| Time and reports | Timesheets and per-project reports |
| Dashboards, roadmap and calendar | Dashboards with gadgets, roadmap, calendar with recurring events and ICS subscription |
| Notifications | Per-organization and per-project schemes, preferences and email digest, real-time stream (SSE) and security alert for new sign-ins ("It wasn't me") |
| Automation and integrations | Rules with a visual builder, signed webhooks, API tokens, CSV import wizard and CSV and JSON export |
| Audit and security | Two-step verification, revocable sessions, attempt lockout and rate limits, legal consents at registration, phone with country code, exportable audit log and soft delete |

The usage guide for each feature is in [`docs/user-guide.md`](docs/user-guide.md). The list of changes is in [`CHANGELOG.md`](CHANGELOG.md).

## Architecture

Backend and frontend follow a hexagonal architecture (ports and adapters): the domain and the use cases know nothing about HTTP, SQL or Angular, and adapters are connected through explicit interfaces.

```mermaid
flowchart LR
  subgraph Web["web/ (Angular 21)"]
    P["portal /"]
    W["workspace /workspace/"]
    A["admin /admin/"]
    L["libs: core, ui, features"]
    P --- L
    W --- L
    A --- L
  end
  N["nginx (ui image)"]
  subgraph API["Go API (cmd/api)"]
    H["adapter/in/http (chi)"]
    U["application/usecase"]
    D["domain"]
    R["adapter/out/postgres (sqlx)"]
    H --> U --> D
    U --> R
  end
  DB[("PostgreSQL 18")]
  O["outbox, events and jobs"]
  Web --> N -->|"/api/v1"| H
  R --> DB
  U --> O
  O --> DB
  O -->|"SSE, email, webhooks"| Web
```

Repository layout:

```
corelog/
├── cmd/                      Go module of the binaries
│   ├── api/                  API composition point and HTTP server
│   ├── internal/app/         composition root shared by the api and worker binaries
│   ├── worker/               background runtimes without the public HTTP server
│   ├── scheduler/            periodic jobs only
│   ├── seed/                 deterministic data seeding
│   └── coverage-check/       checks the coverage threshold
├── go.work                   Go workspace listing the modules of the repository
├── platform/                 Go module of shared infrastructure: configuration, database, events (outbox), jobs,
│                             email, SSE stream, rate limits, JWT, middleware
├── modules/                  one Go module per feature: user, organization, team, project, issue, workflow, board,
│                             sprint, release, search, note, report, dashboard, roadmap, calendar, notification,
│                             automation, webhook, apitoken, importexport, audit, legal, authorization, worklog, favorite
│   └── <module>/             one hexagon
│       ├── domain/               entities and rules, no external dependencies
│       ├── application/          port (interfaces) and usecase (orchestration and authorization)
│       ├── adapter/in/http/      handlers, DTOs and routes
│       ├── adapter/out/postgres/ sqlx repositories with explicit SQL
│       └── module.go             wires the hexagon
├── internal/migrationtest/   tests that apply and roll back the SQL migrations
├── migrations/postgres/      versioned SQL migrations (golang-migrate)
├── web/                      Angular workspace: portal, workspace and admin apps; core, ui and features libs
├── docker/                   API Dockerfile
├── deploy/                   production compose
├── docs/                     deployment, user guide, API standards
└── openapi.yaml              API contract (OpenAPI 3)
```

The repository is a Go workspace: the binaries (`cmd/`), the root module (contracts and migration tests), `platform/` and one module per feature under `modules/`. `platform/` imports nothing from them, and features live in their own modules. `./...` stops at module boundaries, so use the `work` pattern (`go build work`) to cover every module. After changing dependencies, run `go mod tidy` in each module.

Functional modules do not import each other's adapters: each one declares the ports it needs, and `cmd/internal/app` (the composition root shared by `cmd/api` and `cmd/worker`) connects the adapters. Domain events are published to an *outbox* table within the same transaction; background jobs (email, digest, subscriptions, purging) and the SSE stream consume them. Frontend details are in [`web/README.md`](web/README.md).

Request flow, for example creating an issue: `adapter/in/http` -> input port -> `usecase` (authorization and orchestration) -> `domain` -> output port -> `adapter/out/postgres`.

## Prerequisites

- Go 1.27 or later
- Node.js 24 and npm
- Docker and Docker Compose v2
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI, only to run migrations by hand (`make migrate-up`)

## Quick start

### Quick install with Docker (recommended)

The only requirement is Docker with the Compose v2 plugin (Docker Desktop on Windows and macOS, Docker Engine on Linux). After cloning, one command starts PostgreSQL, the migrations, the API and the web application:

```sh
sh scripts/install.sh                 # Linux, macOS or Git Bash
```

```powershell
pwsh -File scripts/install.ps1        # Windows, PowerShell 7
```

The script creates `.env` from `.env.example`, generates the secrets that are still empty (database password, JWT secret, `TWO_FACTOR_ENCRYPTION_KEY` and `APP_ENCRYPTION_KEY`), builds the images (several minutes the first time) and waits until the API reports ready. Then open **`http://localhost:5173`**.

- **First administrator.** Register the first account in the web application. On an empty installation the first account becomes the platform administrator; later accounts are ordinary users. Do it before anyone else can reach the site.
- **Secrets.** They are written only to `.env` (git ignores it; on Linux and macOS only your user can read it) and never appear in the compose file or in the images. Running the script again keeps every value that is already set. Compose refuses to start while a secret is empty, so no install runs with a public placeholder. Changing `JWT_SECRET` signs every user out; changing `DB_PASSWORD` after the first start does not change the database password, which lives in its volume.
- **Data.** Database, attachments, avatars, logos and imports live in the named volumes `corelog_*`. `docker compose down` keeps them; `docker compose down -v` deletes them.
- **Network.** The web application listens on `127.0.0.1:5173` only; PostgreSQL and the API are not published. To change the port, set `CORELOG_WEB_PORT` in `.env` and run `docker compose up -d` (a variable exported only in the shell is not kept by later commands). Set `CORELOG_PUBLIC_URL` too when the public address differs from `http://localhost:<port>` (it is used in mail links). To serve other machines, set `CORELOG_BIND_ADDRESS=0.0.0.0` and put TLS in front of it; see [`docs/deployment.md`](docs/deployment.md#single-machine-install). Browsers accept the Secure session cookie on `http://localhost` only.
- **Mail.** Set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD` and `SMTP_FROM` in `.env` and run `docker compose up -d`. Without `SMTP_HOST` the mails are only written to the API log.
- **Video meetings (optional).** They stay disabled while `LIVEKIT_URL`, `LIVEKIT_API_KEY` and `LIVEKIT_API_SECRET` are empty. To enable them, set the three values (all of them, from a LiveKit server that browsers can reach) in `.env`, then run `docker compose up -d`. The setup is described in [`docs/meetings.md`](docs/meetings.md).
- **Day-to-day commands** (from the repository root): `docker compose ps`, `docker compose logs -f api`, `docker compose down`. To update: `git pull` and then `sh scripts/install.sh` again.

### Development stack (local configuration)

Starts the same set with a configuration for development, with fixed development credentials:

```sh
docker compose -f docker-compose.local.yaml up -d --build
```

- UI: `http://localhost:5173` · API: `http://localhost:8080` · PostgreSQL: `localhost:5432`.
- The first registered account gets the platform administrator role.
- Ports are changed with `CORELOG_LOCAL_UI_PORT`, `CORELOG_LOCAL_API_PORT` and `CORELOG_LOCAL_DB_PORT`; development credentials have default values and are customized with `DB_USER`, `DB_PASSWORD`, `DB_NAME` and `JWT_SECRET`.
- To stop without losing data: `docker compose -f docker-compose.local.yaml down` (never use `-v` if you want to keep the database).

With frontend hot reload (Angular development container), or with the Makefile shortcut:

```sh
docker compose -f docker-compose.local.yaml -f docker-compose.dev.yaml up -d --build
make stack-up
```

Do not use this configuration for a real installation: it uses development secrets and disables the rate limiter. The quick install above is the one for real use.

### Native frontend with the API in Docker

The usual development flow runs only the API and the database in Docker, and the frontend directly on your machine:

```sh
cp .env.example .env
docker compose -f docker-compose.local.yaml up -d db migrate api
cd web
npm ci --ignore-scripts
sh scripts/dev-host.sh            # development server at http://localhost:5173
```

To run a single application instead: `npm run start:portal` (also `start:workspace` and `start:admin`).

### Verify

```sh
curl http://localhost:8080/health
```

It returns `{"status":"ok"}` when the API is reachable. Open the UI, register an account, and create an organization and a project.

## Sample data (seed)

`cmd/seed` fills the database with deterministic data: the same scenario always produces the same data. The password of every account comes from the `SEED_PASSWORD` variable, which is required, has no default and is never printed.

```sh
SEED_PASSWORD='<password>' go run ./cmd/seed --scenario demo
SEED_PASSWORD='<password>' go run ./cmd/seed --scenario e2e
SEED_PASSWORD='<password>' go run ./cmd/seed --scenario scale --issues 50000
```

```powershell
$env:SEED_PASSWORD = '<password>'; .\scripts\seed.ps1 --scenario demo
```

`scripts/seed.sh` and `scripts/seed.ps1` require `SEED_PASSWORD` and forward the remaining arguments to `cmd/seed`. `make seed` is also available.

| Scenario | Contents |
|---|---|
| `demo` | 21 accounts (`admin@corelog.local`, `agent@corelog.local`, `requester@corelog.local` and `@corelog.test` people), 5 teams, 4 projects (CORE, OPS, SEC, WEB), 120 issues with comments, watchers, links, sprints, saved filters and notifications |
| `e2e` | Accounts and organizations for the Playwright tests, teams, projects (SCRUM with an active sprint, KAN, private SEC and empty EMP) and sample issues |
| `scale` | The `demo` organization and `--issues N` issues (50,000 by default) for performance tests |

Options: `--scenario` (`demo` by default, `e2e` or `scale`), `--issues N` (`scale` only) and `--force-reset`.

> **Warning about `--force-reset`.** It empties every application table (never `schema_migrations`) before seeding. Without it, `cmd/seed` refuses to seed a database that already has users. In addition, `--force-reset` **refuses** to run if the database contains real accounts (emails outside `@corelog.test` and `@corelog.local`), so it cannot wipe someone's work by accident. That protection is only bypassed with `SEED_ALLOW_DATA_LOSS=yes`: use it only on a disposable database, after taking a dump, and never against production.

The seeding tests need PostgreSQL: with `CORELOG_TEST_DATABASE_URL` set they use isolated schemas; without it they are skipped.

## Scripts and commands

Backend, from the root `Makefile`:

| Command | Description |
|---|---|
| `make run` / `make build` | Runs the API with `go run ./cmd/api` / builds the three binaries in `bin/` |
| `make test` | Go tests (every module of the workspace) |
| `make test-race`, `make test-coverage` | With the race detector and `-p 2` / with coverage and a 70% threshold |
| `make authz-audit`, `make perf-check` | Route authorization audit and performance with 20,000 issues (they need `CORELOG_TEST_DATABASE_URL`) |
| `make lint`, `make tidy` | `go vet` / `go mod tidy` |
| `make seed` | Data seeding (see above) |
| `make stack-up`, `make stack-down` | Local stack with hot reload |
| `make docker-up`, `make docker-down`, `make docker-logs` | `docker-compose.yaml` stack |
| `make migrate-up`, `make migrate-down`, `make migrate-create name=<name>` | Migrations with golang-migrate |

Frontend (`make web-*` or directly in `web/`):

| Command | Description |
|---|---|
| `make web-install` | `npm ci --ignore-scripts` |
| `make web-build` | `npm run build:libs` and `npm run build:all:local` |
| `make web-test` | `npm run test:all` |
| `make web-format` | `npm run format:check` (Prettier) |
| `make web-serve` | Serves `web/dist` like nginx and proxies `/api` |
| `make e2e-install`, `make e2e-native`, `make e2e` | Installs Chromium / runs Playwright against `web-serve` / `npm run e2e` |

`scripts/setup.sh` and `scripts/setup.ps1` wrap the environment setup (`check`, `env`, `dev`, `prod`, `build`, `package`, `clean`); run them without arguments to see the help.

## Environment variables

They all live in `.env` (a copy of `.env.example`) or in the process environment. The main ones:

| Variable | Default | Description |
|---|---|---|
| `APP_ENV` | `development` | With `production`, encryption keys are required and `RATE_LIMIT_DISABLED` and `WEBHOOK_ALLOW_PRIVATE` are ignored |
| `SERVER_PORT` | `8080` | API HTTP port |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` | `localhost`, `5432`, `corelog`, `corelog`, `corelog`, `disable` | PostgreSQL connection |
| `JWT_SECRET`, `JWT_EXPIRATION` | `change-me-in-production`, `24h` | Session signing and lifetime |
| `TWO_FACTOR_ENCRYPTION_KEY`, `APP_ENCRYPTION_KEY` | empty | 32-byte AES keys in base64 (`openssl rand -base64 32`) |
| `CORS_ALLOWED_ORIGINS` | empty | Allowed origins (the older `CORS_ALLOWED_ORIGIN` variable still works) |
| `SMTP_*`, `APP_PUBLIC_URL`, `PUBLIC_URL` | see `.env.example` | Outgoing email and public links |
| `TRUSTED_PROXIES`, `RATE_LIMIT_*`, `LOCKOUT_*` | see `.env.example` | Trusted proxies, rate limits and account lockout |
| `ATTACHMENTS_DIR`, `IMPORTS_DIR`, `AVATARS_DIR`, `LOGOS_DIR` | `data/...` | File folders |
| `JOBS_ENABLED`, `PURGE_ENABLED`, `PURGE_DRY_RUN`, `AUDIT_RETENTION_DAYS` | see `.env.example` | Background jobs and retention |

The full table with the recommended production values is in [`docs/deployment.md`](docs/deployment.md).

## Testing

```sh
gofmt -l .                              # must print nothing
go build work
go vet work
go test -p 2 $(go list work | grep -vE '/corelog/(web|contracts)(/|$)')
```

- **Real database:** with the database up, set `CORELOG_TEST_DATABASE_URL=postgres://corelog:corelog@localhost:5432/corelog?sslmode=disable`; the tests create and drop isolated schemas. Without the variable they are skipped.
- **Coverage:** `make test-coverage` requires at least 70%.
- **Frontend unit tests (Vitest):** in `web/`, `npm run build:libs` and `npm run test:all`; formatting with `npx prettier --check .`.
- **Playwright (native, no Docker for the web):** with the API up, the `e2e` scenario seeded and the server at `http://localhost:5173`, run `sh scripts/e2e-local.sh` from `web/` (one run at a time). It covers three screen sizes in light and dark themes. `web/e2e/specs/a11y/screens.spec.ts` runs axe on the main screens.

## Continuous integration and delivery

Every pull request to `main` runs these GitHub Actions workflows:

| Workflow | What it checks |
|---|---|
| CI (`ci.yml`) | Backend: `gofmt`, `go build`, `go vet`, `go test -race -p 2` with at least 70% coverage. Frontend: Prettier, libraries, tests and builds of the three applications |
| E2E (`e2e.yml`) | Database, migrations and API with Docker, seeded `e2e` scenario and the Playwright suite |
| Code Quality | `golangci-lint` and ESLint |
| CodeQL | Static analysis of Go and TypeScript |
| Dependency Review | New or changed dependencies |
| Secret Scan | `gitleaks` and `trufflehog` |
| Security Scan | `govulncheck`, `nancy` and `npm audit` |
| Supply Chain | Dependency integrity and version-pinned actions |
| OpenSSF Scorecard | Repository best practices (weekly) |

The `main` branch is protected: it requires a pull request, an approval and green checks. `release.yml` publishes a `vX.Y.Z` release when code changes are merged (documentation-only or configuration-only changes do not create one). `deploy.yml` builds and publishes the images to GHCR and deploys to the VPS.

## Deployment

Production deployment (compose, variables, upgrading from the previous version, reverse proxy with SSE, TLS, backups) is covered in [`docs/deployment.md`](docs/deployment.md) and the files [`deploy/docker-compose.prod.yml`](deploy/docker-compose.prod.yml) and [`docker/Dockerfile.api`](docker/Dockerfile.api). Server preparation is in [`docs/vps/`](docs/vps/README.md).

## Troubleshooting

- **Blank screen or navigation error after a deployment (stale chunks):** the browser is holding an earlier version of the application. The UI reloads itself when it detects this; if it does not, reload with `Ctrl+Shift+R`.
- **Port in use (5173, 8080 or 5432):** change `CORELOG_LOCAL_UI_PORT`, `CORELOG_LOCAL_API_PORT` or `CORELOG_LOCAL_DB_PORT`, or stop the process using it (`docker ps` lists the containers).
- **`migrate: command not found`:** install golang-migrate or use the compose `migrate` service.
- **`relation "users" does not exist` with Docker:** the migrations were not applied; check `docker compose logs migrate`.
- **Stuck migration (`Dirty database version N`):** a migration failed halfway. Restore a backup, or fix the state with `migrate ... force <version>` only after checking what was applied.
- **CORS errors:** `CORS_ALLOWED_ORIGINS` must match the exact frontend origin (`http://localhost:5173` by default).
- **`401 Unauthorized`:** protected routes require `Authorization: Bearer <token>` from `POST /api/v1/auth/login`, or a personal API token.
- **Real-time notifications are slow or drop behind a proxy:** disable buffering and raise the read timeout for `/api/v1/notifications/stream` (see `docs/deployment.md`).
- **`seed` refuses to run:** the database already has users or real accounts; read the `--force-reset` warning above.
- **Locked accounts during manual testing:** failed-attempt lockout is disabled locally with `RATE_LIMIT_DISABLED=true` (the local compose already does this; it is ignored in production).

## Documentation

| Document | Contents |
|---|---|
| [`docs/user-guide.md`](docs/user-guide.md) | User guide for every feature |
| [`docs/deployment.md`](docs/deployment.md) | Deployment, environment variables, upgrades and operations |
| [`docs/api-standards.md`](docs/api-standards.md) | API conventions (format, errors, pagination, authentication) |
| [`openapi.yaml`](openapi.yaml) | Full API contract |
| [`web/README.md`](web/README.md) | Frontend structure and commands |
| [`docs/vps/`](docs/vps/README.md) | Server preparation and hardening |
| [`CHANGELOG.md`](CHANGELOG.md) | Changes by version |

## Project conventions

- Ports before adapters: each use case depends on an `application/port` interface, never on `adapter/out/*`. The composition root is the only place where concrete adapters are chosen (`cmd/api` in the backend, `provideCorelog` in `web/projects/core` in the frontend).
- One adapter, one persistence responsibility: `adapter/out/postgres` maps rows to the domain.
- Authorization is decided in the use cases; the middleware only authenticates.
- Frontend: each component has its `.html` template and `.scss` styles in their own files, using BEM and the `--cl-*` tokens; imports use the workspace aliases (`@corelog/core`, `@corelog/ui/<name>`, `@corelog/features/<name>`).
- Code, commit messages and documentation are written in English; the user interface is in Spanish.

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) for setup, tests, branch and commit conventions and the pull request process. Report security vulnerabilities as described in [SECURITY.md](SECURITY.md), and follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## License

CoreLog is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0). See [LICENSE](LICENSE). Contributions are accepted under the same license.
