# Deployment and operation

Operating guide for CoreLog's continuous deployment on the VPS. It contains no secrets: sensitive values live in the *secrets* of GitHub's `production` environment and in `/opt/corelog/.env` on the server.

## Prerequisites

- A Linux server with Docker Engine and the Docker Compose v2 plugin, and nginx on the host as the only public entry.
- One domain for the frontend and another for the API (or the same one, see below) with a valid TLS certificate.
- Access to GHCR (`ghcr.io/jhonsferg/corelog-api` and `corelog-ui`) from the server.
- An SMTP server for outgoing mail (password recovery, verification, digest and alerts).
- The `/opt/corelog/.env` file with the values of the section *API environment variables*. The mandatory ones make `docker compose` refuse to start if they are missing: `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `JWT_SECRET`, `TWO_FACTOR_ENCRYPTION_KEY`, `APP_ENCRYPTION_KEY`, `APP_PUBLIC_URL` and `CORS_ALLOWED_ORIGINS` (or the older variable `CORS_ALLOWED_ORIGIN`).

Minimal template of `/opt/corelog/.env` (sample values, never publish yours):

```dotenv
DB_USER=corelog
DB_PASSWORD=<long, unique password>
DB_NAME=corelog
JWT_SECRET=<output of: openssl rand -base64 48>
TWO_FACTOR_ENCRYPTION_KEY=<output of: openssl rand -base64 32>
APP_ENCRYPTION_KEY=<output of: openssl rand -base64 32>
APP_PUBLIC_URL=https://corelog.example.com
PUBLIC_URL=https://corelog.example.com
CORS_ALLOWED_ORIGINS=https://corelog.example.com
TRUSTED_PROXIES=172.16.0.0/12
SMTP_HOST=smtp.example.com
SMTP_USER=<user>
SMTP_PASSWORD=<password>
SMTP_FROM=CoreLog <no-reply@example.com>
```

## Single-machine install

To run CoreLog on one host without the VPS pipeline (a team server, a lab or a trial), use `docker-compose.yaml`. It starts `db`, `migrate`, `api` and `ui`; the quick install in the README does the setup in one command (`scripts/install.sh` or `scripts/install.ps1`).

**What the install creates.** `.env` (ignored by git; on Linux and macOS only your user can read it) with four generated secrets: `DB_PASSWORD`, `JWT_SECRET`, `TWO_FACTOR_ENCRYPTION_KEY` and `APP_ENCRYPTION_KEY`. Nothing else is secret. The API runs with `APP_ENV=production` (override with `CORELOG_APP_ENV`), so it refuses to start with an empty JWT secret or without `TWO_FACTOR_ENCRYPTION_KEY`; the rate limiter and account lockout stay on. Without `APP_ENCRYPTION_KEY` the API only logs a warning and derives the webhook key from `JWT_SECRET`, which is why the install sets it.

**The `.env` file is the only copy of the two encryption keys.** Two-factor secrets are encrypted with `TWO_FACTOR_ENCRYPTION_KEY` and webhook secrets with `APP_ENCRYPTION_KEY`. Back up `.env` with the database, and do not change those two keys once users or webhooks exist: the stored secrets would become unreadable. `JWT_SECRET` can be changed at any time, but every session is then signed out.

**First administrator.** The first account registered on an empty database becomes the platform administrator. Register it from the web application straight after the install, before the address is reachable by anyone else.

**Storage.** Named volumes (the Compose project is `corelog`, so the names start with `corelog_`): `corelog_db_data` (PostgreSQL), `corelog_attachments`, `corelog_avatars`, `corelog_logos` and `corelog_imports`. They survive `docker compose down` and an image rebuild.

Backups (run from the repository root, with the stack up):

```sh
docker compose exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB"' | gzip > corelog-db-$(date +%F).sql.gz
docker run --rm -v corelog_corelog_attachments:/data:ro -v "$PWD":/backup alpine tar czf /backup/attachments-$(date +%F).tgz -C /data .
```

Repeat the second command for `corelog_avatars`, `corelog_logos` and `corelog_imports`. Restore the database into an empty stack with `gunzip -c corelog-db-<date>.sql.gz | docker compose exec -T db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'`, and test the restore in a separate place before relying on it.

**Network and TLS.** `ui` is published on `127.0.0.1:${CORELOG_WEB_PORT:-5173}` only; `db` and `api` are not published at all. To reach the site from other machines:

1. Put a reverse proxy with a valid certificate in front of it (host nginx or Caddy on port 443) that forwards to `127.0.0.1:5173`, and set `X-Forwarded-For` and `X-Forwarded-Proto`.
2. Set `CORELOG_PUBLIC_URL=https://<your name>` in `.env`, then `docker compose up -d`. Session cookies are `Secure`, so logging in over plain HTTP from another machine does not work.
3. Keep `CORELOG_BIND_ADDRESS=127.0.0.1` so that the only way in is the proxy. Setting it to `0.0.0.0` exposes the plain-HTTP web application on the network.

The compose file sets `TRUSTED_PROXIES=172.16.0.0/12` so that the API takes the client address from the proxy headers of the `ui` container. Adjust it when the Docker networks use other ranges.

**Video meetings (optional).** Meetings need a LiveKit server that the browsers can reach over TLS. Set `LIVEKIT_URL`, `LIVEKIT_API_KEY` and `LIVEKIT_API_SECRET` in `.env` (all three), then run `docker compose up -d`. Without them the meeting module runs and answers 503 where media is needed. `deploy/compose/livekit.yml` runs LiveKit on the VPS as one option; [`meetings.md`](meetings.md) explains the webhook and the configuration.

**Mail.** Without `SMTP_HOST` the messages are only written to the API log (`docker compose logs api`). With it, set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD` and `SMTP_FROM` in `.env`, then run `docker compose up -d`.

**Upgrading.** `git pull`, then `sh scripts/install.sh` (or the PowerShell script). It rebuilds the images, runs the migrations again (already applied ones are skipped) and keeps every value in `.env`.

## Architecture

```
Internet ─► nginx (host, wildcard TLS) ─┬─► frontend  127.0.0.1:18081  (ui container)
                                        └─► API       127.0.0.1:18080  (api container) ─► PostgreSQL (internal network)
```

- Frontend: `https://corelog.utpdevs.dev` · API: `https://api.corelog.utpdevs.dev`.
- `api` and `ui` only listen on `127.0.0.1`; nginx is the only public entry. PostgreSQL publishes no ports.
- The images are published on GHCR: `ghcr.io/jhonsferg/corelog-api` and `ghcr.io/jhonsferg/corelog-ui`.

## Deployment flow

Workflow: `.github/workflows/deploy.yml`. On every push to `main` it builds and publishes the images, but it **only deploys to the server** if it is run manually (*workflow_dispatch*) or if the repository variable `AUTO_DEPLOY` is `true`. While it is not defined, merging into `main` does not touch the VPS: that way the database upgrade can be verified beforehand.

1. `build-and-push`: builds both images and publishes them with the commit SHA and `latest`.
2. `deploy` (`production` environment): opens SSH with the server's fingerprint pinned, copies `deploy/docker-compose.prod.yml` and the migrations to `/opt/corelog`, runs `docker compose pull && up -d` and verifies that the API answers from the server itself.
3. Before updating, the flow dumps PostgreSQL to `/opt/corelog/backups/pre-deploy-<date>.sql.gz` (the last 5 are kept; skipped on the first deployment).
4. The `migrate` service applies pending migrations before starting the API. `migrate up` is idempotent: without new migrations it does nothing.
5. The final verification calls the API's `GET /health` from the server itself and requires `200`. The API and the database have a *healthcheck* in the compose file; the frontend image ships its own (`/healthz`). The API exposes `/health` (liveness) and `/ready` (readiness: answers 503 if the database does not respond, so a load balancer stops sending it traffic).

### Required GitHub configuration

| Type | Name | Use |
|---|---|---|
| Secret (`production` environment) | `VPS_HOST`, `VPS_USER` | SSH destination |
| Secret (`production` environment) | `VPS_SSH_KEY` | Private deployment key |
| Secret (`production` environment) | `VPS_KNOWN_HOSTS` | Server fingerprint (prevents MITM) |
| Secret / API environment variable | `TWO_FACTOR_ENCRYPTION_KEY` | 32-byte base64 key that encrypts the two-step verification secrets (mandatory in production) |
| Variable | `WEB_BUILD_CONFIGURATION` | Angular environment configuration of the build (optional, `production` by default) |

Recommended: enable *required reviewers* on the `production` environment so a merge does not deploy without approval.

## Upgrading from the version before the management platform

The previous version was a single-space application. The new migrations create the default organization and assign to it the existing people, teams, projects and issues, and add roles, catalogues, workflows, notifications, automation, tokens, webhooks, import, indexes and soft delete. Some rewrite data, so order matters.

1. **Back up first.** Even though the automatic flow makes a dump, make a manual one and store it off the server:
   ```bash
   cd /opt/corelog
   docker compose exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB"' | gzip > corelog-before-upgrade-$(date +%F).sql.gz
   ```
   Also back up the attachments volume (`corelog_attachments`).
2. **Complete `/opt/corelog/.env`** with the new mandatory variables (`JWT_SECRET`, `TWO_FACTOR_ENCRYPTION_KEY`, `APP_ENCRYPTION_KEY`, `APP_PUBLIC_URL`, `CORS_ALLOWED_ORIGINS`). Keep the two encryption keys in a secrets manager.
3. **Deploy** (*workflow_dispatch*, or push to `main` with `AUTO_DEPLOY=true`). Order of operations: prior dump, `docker compose pull`, `up -d`; the `migrate` service applies the migrations in order and the API starts only if they finished successfully. If a migration fails the API does not start: check `docker compose logs migrate`.
4. **Verify:** `curl -s http://127.0.0.1:18080/health` returns `{"status":"ok"}`; sign in with the administrator account, confirm that the default organization exists with its projects and that people keep their roles.
5. **Review the API log** (`docker compose logs api`) for configuration warnings.

**Reverting.** There are `down` migrations, but undoing the default organization loses the link between the data and its organization. The safe way is to restore the prior dump: stop `api` and `ui`, restore the database (see *Backups and restore*) and go back to the previous image with `IMAGE_TAG`. Do it as soon as possible: whatever was written with the new version after the dump would be lost.

## Rollback

Each deployment leaves the image tagged with its SHA. To go back to a previous version, on the server:

```bash
cd /opt/corelog
IMAGE_TAG=<previous-sha> docker compose pull
IMAGE_TAG=<previous-sha> docker compose up -d
```

Migrations are not reverted on their own: if the previous version is not compatible with the current schema, restore the prior dump (preferred) or run the corresponding `down` migration before starting the previous image.

## Adding a subdomain

The DNS (`*.utpdevs.dev` and `*.corelog.utpdevs.dev`) and the wildcard certificate already exist, so all that is missing is a `server` in nginx that uses that certificate:

```nginx
server {
    listen 443 ssl;
    http2 on;
    server_name new.utpdevs.dev;
    ssl_certificate     /etc/letsencrypt/live/utpdevs.dev/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/utpdevs.dev/privkey.pem;
    location / { proxy_pass http://127.0.0.1:<port>; }
}
```

Validate and reload: `docker compose exec nginx nginx -t && docker compose exec nginx nginx -s reload`.

A different third-level subdomain (for example `x.other.utpdevs.dev`) requires extending the certificate with `*.other.utpdevs.dev`.

Container ports must always be published on `127.0.0.1`: Docker ignores `ufw` rules for ports published on `0.0.0.0`.

## Backups and restore

A daily cron backs up the server configuration and a PostgreSQL dump (14-day retention). The PostgreSQL 17 to 18 migration and its rollback are described in [docs/postgres-18.md](postgres-18.md). To restore the database:

```bash
zcat corelog-db-<date>.sql.gz | docker exec -i corelog-db-1 sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
```

Test the restore periodically in a separate environment.

Besides the database, back up the file volumes: `corelog_attachments` (attachments), `corelog_avatars` (profile pictures), `corelog_logos` (organization logos) and `corelog_imports` (import CSVs). Example for one volume:

```bash
docker run --rm -v corelog_corelog_attachments:/data:ro -v "$PWD":/backup alpine tar czf /backup/attachments-$(date +%F).tgz -C /data .
```

(The real volume name carries the Compose project prefix: confirm it with `docker volume ls`.)

## Reverse proxy and real-time notifications

The web image's nginx template already includes its own block for this stream (unbuffered, uncompressed and with one-hour reads). The following fragment is for an additional reverse proxy in front of the image.

The `GET /api/v1/notifications/stream` stream is an SSE connection that stays open for hours. If a proxy buffers it or cuts it for inactivity, notifications arrive late or the interface reconnects endlessly. The API answers with `X-Accel-Buffering: no`, sends a heartbeat comment every 20 s and exempts that route from the 30 s deadline of normal requests, but it is advisable to configure every nginx it goes through explicitly. In the host's nginx:

```nginx
location /api/v1/notifications/stream {
    proxy_pass http://127.0.0.1:18080;
    proxy_http_version 1.1;
    proxy_set_header Connection "";
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_buffering off;
    proxy_cache off;
    proxy_read_timeout 1h;
}
```

If the API domain differs from the frontend's, this rule goes in the API's `server`. If the browser uses the frontend as the entry door (`/api/` to the `ui` container), the frontend image's nginx also mediates the connection: its `location /api/` block uses `proxy_read_timeout 60s` and does not explicitly disable buffering. With the 20 s heartbeat and the `X-Accel-Buffering` header it works, but adding a block equivalent to the one above for the stream there is recommended.

## TLS

- Terminate TLS at the host's nginx with a valid certificate and automatic renewal; the API and the `ui` container only listen on `127.0.0.1`.
- Enable `HSTS_ENABLED=true` (the default in the production compose file) only when all traffic goes over HTTPS.
- Use `https://` in `APP_PUBLIC_URL`, `PUBLIC_URL` and `CORS_ALLOWED_ORIGINS`.
- `DB_SSLMODE` can stay at `disable` while the database lives on the compose internal network; the `migrate` service also connects without TLS over that network.
- `TRUSTED_PROXIES` must include the range of the Docker network the requests arrive through (for example `172.16.0.0/12`), not only `127.0.0.1`: the host's nginx reaches the container from the *bridge* gateway.

## Logs and sensitive data

The API writes structured logs (JSON outside `development`) with each request's identifier. It does not log passwords, tokens or webhook secrets, and email bodies are only shown in `development`. Even so: do not send logs to third parties without reviewing them, rotate Docker's (`max-size`/`max-file` in the daemon or `logrotate`) and limit access to them, because they contain email and IP addresses. Never paste the contents of `/opt/corelog/.env` into issues or chats.


## Rotating the deployment key

1. Generate a new pair: `ssh-keygen -t ed25519 -f deploy_key -N ""`.
2. Replace the corresponding line in the deployment user's `authorized_keys`.
3. Update the `VPS_SSH_KEY` secret and delete the local private key.

## Process roles (ROLE and RUNTIMES)

The same binary (and the same image) can run everything or only a part. Each background task is a named *runtime*. **Asynchronous** runtimes react to events or tasks and never serve business requests (they only expose the health listener); the `http` runtime is the synchronous one. By default `ROLE=all`: a single process runs every runtime, as always.

- `ROLE=all` (default): every runtime. `ROLE=http`: only `http`. `ROLE=worker`: all asynchronous ones.
- `RUNTIMES=name1,name2`: exact list of runtimes (takes priority over `ROLE`). An unknown name, an empty list or an invalid `ROLE` stops startup with a clear error.
- The `cmd/worker` binary never serves the API: it starts all asynchronous runtimes or those in `RUNTIMES`, and rejects `http`.

| Runtime | Type | What it does | `all` | `http` | `worker` |
|---|---|---|---|---|---|
| `http` | synchronous | `/api/v1/...` API, notification SSE stream and its `LISTEN` | yes | yes | no |
| `notifications-dispatch` | asynchronous | Mentions and notification schemes (event inbox) | yes | no | yes |
| `audit` | asynchronous | Audit consumer | yes | no | yes |
| `webhooks` | asynchronous | Event capture and webhook delivery engine | yes | no | yes |
| `automation` | asynchronous | Rules engine and scheduled rules | yes | no | yes |
| `imports` | asynchronous | Execution of CSV imports | yes | no | yes |
| `scheduler` | asynchronous | Scheduler with a single leader: mail outbox, digests, subscriptions, purges and retention | yes | no | yes |

Processes without `http` only open a health listener on `WORKER_HTTP_ADDR` (default `:8081`) with `/health` and `/ready` (later `/metrics`). Outgoing mail, digests and retention are `scheduler` tasks: they share a single leader, which is why there is no separate mail runtime.

Operating notes:

- Notifications created outside the `http` process still reach browsers: saving them emits a PostgreSQL `NOTIFY`, and the `http` process receives it on its `LISTEN` connection and forwards it to its open streams. All processes must point to the same database.
- Several instances of the same runtime (or a worker next to an `all` process) can run without duplicating work: each event consumer takes a PostgreSQL advisory lock, webhook deliveries, imports and the mail outbox reserve rows with `FOR UPDATE SKIP LOCKED`, the scheduler elects a leader and the scheduled automation rules are serialized with another lock.
- `ATTACHMENTS_DIR` and `IMPORTS_DIR` must be the same volume in `http` and in the processes with `imports`: the CSV is uploaded to the API and read by the imports runtime.
- Graceful shutdown is the same in all of them: requests stop being accepted, runtimes are cancelled, there is a wait of up to `SERVER_SHUTDOWN_TIMEOUT` and the database connection is closed last. The `/ready` of a process without `http` answers 503 while shutting down.
- Example with the same image: API container with `ROLE=http`; another with `ROLE=worker` (or `RUNTIMES=webhooks`, `RUNTIMES=imports`, etc., one per service) and the same environment. Health check: `wget -q -O /dev/null http://localhost:8081/ready`.
- Locally: `CORELOG_API_ROLE=http CORELOG_IMPORTS_DIR=/var/lib/corelog/imports docker compose -f docker-compose.local.yaml --profile split up -d` brings up the API without background tasks and the `worker` service. Without the `split` profile nothing changes.
- Without `ROLE` or `RUNTIMES` in this compose file the process is still `all`. Production sets its runtimes through the `monolith-runtimes.yml` layer of the `corelog-deploy` repository (see [Monolith as HTTP fallback in production](#monolith-as-http-fallback-in-production)).

## Handing tasks over to another service

When a background task moves to a new service, the monolith must stop running it without turning off the others. Two variables allow it, both empty by default (if empty, nothing changes):

| Variable | What it disables | Format |
|---|---|---|
| `SCHEDULER_DISABLED_JOBS` | One or more scheduler tasks (table below) | Comma-separated names: `email-outbox,filter-subscriptions` |
| `RETENTION_DISABLED_RULES` | One or more rules inside a multi-rule task | Comma-separated names: `sessions,audit` |

Behavior rules:

- Names are not sensitive to case or to spaces around the comma.
- A disabled task is neither registered nor run. At startup a log line is written for each one (`job disabled by SCHEDULER_DISABLED_JOBS`). A disabled rule does not run and does not count in its task's result.
- A name that matches no task or rule produces a log warning at startup, to detect typos. It does not stop the process.
- `GET /admin/jobs` reads the whole `scheduler_jobs` table, without filtering by `last_seen_at`. A disabled task that was registered before still appears, with its `last_seen_at` frozen at the last startup when it was active and with the date of its last run. A task disabled since the first startup never appears in the list.
- The PostgreSQL locks of the purge do not change: `0x636c726574_01` (deleted), `_02` (housekeeping) and `_03` (orphan files). Another service can reuse `_02`.
- The `password_reset_tokens` and `email_verification_tokens` rules appear in two tasks (`retention-housekeeping` and `security-cleanup`). Their name disables the cleanup in both, because it is the same data.

### Scheduler tasks

| Task | Schedule | Rules (`RETENTION_DISABLED_RULES`) | Disable with |
|---|---|---|---|
| `email-outbox` | every 10 s | - | `SCHEDULER_DISABLED_JOBS` |
| `email-digest` | `EMAIL_DIGEST_SCHEDULE` (default daily 08:00 UTC) | - | `SCHEDULER_DISABLED_JOBS` |
| `filter-subscriptions` | every 1 min | - | `SCHEDULER_DISABLED_JOBS` |
| `notification-cleanup` | daily 03:30 UTC | `notification_deliveries` (mail deliveries older than 30 days), `scheduler_runs` (task history older than 14 days) | `SCHEDULER_DISABLED_JOBS` or the rule |
| `soft-delete-purge` | daily 04:00 UTC (requires `PURGE_ENABLED=true`) | `soft_deleted_issues`, `soft_deleted_projects` | `SCHEDULER_DISABLED_JOBS` or the rule |
| `retention-soft-deleted` | daily 04:15 UTC (requires `PURGE_ENABLED=true`) | `soft_deleted_attachments` (rows and files), and `soft_deleted_<table>` for `issue_links`, `automation_rules`, `webhooks`, `api_tokens`, `saved_filters`, `filters`, `dashboards`, `custom_fields`, `labels`, `components`, `versions`, `sprints`, `boards`, `teams`, `issue_types`, `priorities`, `resolutions`, `notes` and `organizations` | `SCHEDULER_DISABLED_JOBS` or the rule |
| `retention-housekeeping` | daily 04:30 UTC (requires `PURGE_ENABLED=true`) | `login_fingerprints`, `password_reset_tokens`, `email_verification_tokens`, `sessions` (expired or revoked sessions), `invitations` (invitations revoked or expired without acceptance), `read_notifications` | `SCHEDULER_DISABLED_JOBS` or the rule |
| `retention-orphan-files` | daily 04:45 UTC (requires `PURGE_ENABLED=true`) | `orphan_files` | `SCHEDULER_DISABLED_JOBS` or the rule |
| `audit-retention` | every 24 h | `audit` | `SCHEDULER_DISABLED_JOBS` or the rule |
| `security-cleanup` | every 1 h | `auth_lockouts`, `password_reset_tokens`, `email_verification_tokens` | `SCHEDULER_DISABLED_JOBS` or the rule |

The `soft-delete-purge` and `retention-*` tasks only exist with `PURGE_ENABLED=true`; with `false` there is nothing to disable.

### Runtimes that stop running with `RUNTIMES`

Event runtimes are turned off by removing them from `RUNTIMES`. It works with `ROLE=all` (the default): the list must contain the other runtimes. For example, to leave only the scheduler and the API:

```
RUNTIMES=http,scheduler
```

| Runtime to remove | What stops running |
|---|---|
| `notifications-dispatch` | mentions and notification schemes |
| `audit` | audit consumer (audit retention is the scheduler's `audit` rule) |
| `webhooks` | event capture and webhook delivery |
| `automation` | rules engine and scheduled rules |
| `imports` | CSV imports |

Note: webhook delivery, scheduled automation rules and imports live inside their runtime, not in the scheduler. `SCHEDULER_DISABLED_JOBS` does not disable them; only `RUNTIMES` does.

### Handover recipe

1. Check in the new service that its task is ready (same schedule and, if any, test mode).
2. In the monolith add the name to `SCHEDULER_DISABLED_JOBS` or `RETENTION_DISABLED_RULES`, or remove the runtime from `RUNTIMES`, and restart the process (`docker compose up -d` in the production deployment, which already passes these variables to the API).
3. Confirm in the monolith log the line `job disabled by SCHEDULER_DISABLED_JOBS` (or the rule warning) and that no new run of that task appears in `scheduler_runs` at its next scheduled time.
4. Enable the task in the new service and verify its first run in its own log.
5. To go back, remove the name from the variable (or return the runtime to `RUNTIMES`) and restart. Old `scheduler_runs` rows are not touched.

If the task is daily, disable here and enable there on the same day so that no schedule goes unrun. Cleanup tasks are idempotent, so a brief overlap is safe.

## Monolith as HTTP fallback in production

In production the monolith runs only the `http` runtime: `MONOLITH_RUNTIMES=http` in the server environment. The `monolith-runtimes.yml` layer passes that value to the process's `RUNTIMES`. Routes, event processors and scheduled tasks live in independent services, and the monolith remains as the HTTP fallback: it still serves the routes that do not have a service yet and is the fallback path for the others.

The layers of each piece are in the `corelog-deploy` repository, folder `compose/`:

- `service-<name>.yml` and `route-service-<name>.yml`: the service and the routing of its paths (with Traefik, the monolith remains the fallback path). Services with routes: auth, note, favorite, legal, audit, job, team, api-token, roadmap, calendar, notification, search, dashboard, report, organization, webhook, automation-rule, version, workflow, worklog, sprint, board, project, import-export and issue.
- `event-<name>.yml`: event processors and scheduled tasks. Processors: job, auth, notification, organization, webhook, audit, automation, import-export, search and retention. They are enabled by adding their layer to `COMPOSE_FILE`; some also need their activation variable.
- `monolith-runtimes.yml`: limits the monolith's runtimes to those indicated by `MONOLITH_RUNTIMES`. To run a runtime in the monolith again, restore its value in `MONOLITH_RUNTIMES` and recreate the `api` container.

To check the state after a layer change: the `api` process must log the `http` runtime at startup and `/ready` must answer 200 through Traefik.

## API environment variables

The API reads its configuration from the environment (and from a `.env` file if it exists). `.env.example` contains the full list with development values. The tables summarize each variable, its default, what it is for and which value to use in production.

### Server and database

| Variable | Default | Purpose | Production |
|---|---|---|---|
| `APP_ENV` | `development` | Execution mode. With `production`, `RATE_LIMIT_DISABLED` and `WEBHOOK_ALLOW_PRIVATE` are ignored, and `TWO_FACTOR_ENCRYPTION_KEY` is required | `production` |
| `SERVER_PORT` | `8080` | API port | `8080` (published only on `127.0.0.1`) |
| `SERVER_READ_HEADER_TIMEOUT` | `5s` | Time the client has to send the headers (defense against slow connections) | Keep |
| `SERVER_READ_TIMEOUT`, `SERVER_WRITE_TIMEOUT`, `SERVER_SHUTDOWN_TIMEOUT` | `10s`, `10s`, `15s` | HTTP server and graceful shutdown deadlines. The notification stream sets its own write deadline | Raise `SERVER_WRITE_TIMEOUT` only if there are slow exports |
| `SERVER_IDLE_TIMEOUT` | `120s` | Closes unused *keep-alive* connections | Keep |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | `localhost`, `5432`, `corelog`, `corelog`, `corelog` | PostgreSQL connection | Own user and password, never the development ones |
| `DB_SSLMODE` | `disable` | TLS mode of the connection | `require` or higher if the database is not on the compose internal network |
| `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME` | `25`, `25`, `5m` | Connection pool | Tune to PostgreSQL's `max_connections` |
| `CORS_ALLOWED_ORIGINS` | empty | Origins allowed by CORS, comma-separated. Takes priority over `CORS_ALLOWED_ORIGIN` | Only the frontend domain, with `https://` |
| `CORS_ALLOWED_ORIGIN` | `http://localhost:5173` | Older variable (a single origin); used if there is no `CORS_ALLOWED_ORIGINS` | Prefer `CORS_ALLOWED_ORIGINS` |
| `ROLE` | `all` | What the process runs: `all`, `http` or `worker` (see "Process roles") | `all` until processes are split |
| `RUNTIMES` | empty | Comma-separated list of runtimes; takes priority over `ROLE` | empty |
| `WORKER_HTTP_ADDR` | `:8081` | Health listener (`/health`, `/ready`) of processes without `http` | `:8081`, unpublished |
| `JOBS_ENABLED` | `true` | Enables background tasks (mail sending, digest, subscriptions, purge). With `false` none runs | `true` |
| `TELEMETRY_ENABLED` | `false` | Enables OpenTelemetry traces (traces only by default) | `true` with the observability layer |
| `TELEMETRY_METRICS_ENABLED` | `false` | Also exports metrics over OpenTelemetry (not collected: check them with Docker) | normally `false` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | empty | OTLP/HTTP destination (the collector) | `http://otel-collector:4318` |
| `OTEL_SERVICE_NAME` | `corelog-core` | Service name in traces | |
| `OTEL_TRACES_SAMPLER_ARG` | `0.1` | Fraction of traces kept (0 to 1) | `1` while traffic is low |
| `ATTACHMENTS_DIR` | `data/attachments` | Attachments folder | Persistent volume included in the backup |
| `IMPORTS_DIR` | `data/imports` | Folder of the CSVs uploaded for import | Persistent volume |
| `AVATARS_DIR` | `data/avatars` | Profile pictures folder | Persistent volume |
| `LOGOS_DIR` | `data/logos` | Organization logos folder | Persistent volume |

### Authentication and encryption

| Variable | Default | Purpose | Production |
|---|---|---|---|
| `JWT_SECRET` | `change-me-in-production` | Signs session tokens and invitation links | Long random string (32 bytes or more); the default value is not acceptable |
| `JWT_EXPIRATION` | `24h` | Access token lifetime; the web client renews it (see `docs/sessions.md`) | `15m` |
| `REFRESH_ABSOLUTE_TTL` | `720h` | How long a sign-in can be renewed | `720h` or less |
| `REFRESH_IDLE_TTL` | `168h` | How long a session may go without renewal | `168h` or less |
| `TWO_FACTOR_ENCRYPTION_KEY` | empty | 32-byte base64 AES key that encrypts the two-step verification secrets. Outside `development` the API does not start without it | `openssl rand -base64 32`; do not rotate it without a plan, because it invalidates stored secrets |
| `APP_ENCRYPTION_KEY` | empty | 32-byte base64 AES key that encrypts webhook signing secrets. Without it, it is derived from `JWT_SECRET` and a warning is logged | Define it and different from `JWT_SECRET`, so changing `JWT_SECRET` does not invalidate webhooks |
| `LEGAL_ENFORCEMENT` | `warn` | `warn` only reports pending consents; `block` answers 403 `legal.consent_pending` until the person accepts | `block` if consent is a legal obligation |
| `REQUIRE_EMAIL_VERIFICATION` | `false` | Requires verifying the email before signing in | `true` if SMTP is configured and tested |

### Abuse protection

| Variable | Default | Purpose | Production |
|---|---|---|---|
| `RATE_LIMIT_DISABLED` | `false` | Turns off rate limits and account lockout (local testing only; ignored in production) | Unset |
| `RATE_LIMIT_LOGIN_PER_MIN` | `10` | Sign-in attempts per minute and address | `10` or less |
| `RATE_LIMIT_REGISTER_PER_HOUR` | `20` | Registrations per hour and address | `5` to `20` |
| `RATE_LIMIT_FORGOT_PER_HOUR` | `5` | Password recovery requests per hour | `5` |
| `RATE_LIMIT_PHONE_PER_HOUR` | `10` | Phone verification code requests per hour | `10` |
| `API_TOKEN_RATE_LIMIT_PER_MIN` | `600` | Requests per minute of each API token | According to the expected load of the integrations |
| `LOCKOUT_THRESHOLD` | `5` | Failed attempts of an account that trigger the lockout | `5` |
| `LOCKOUT_DURATION` | `15m` | Duration of the first lockout; doubles on each consecutive lockout up to 24 hours | `15m` |
| `TRUSTED_PROXIES` | empty | Addresses or CIDRs whose `X-Forwarded-For` is accepted | The nginx address (for example `127.0.0.1`). Empty makes every request look like it comes from the proxy and the limits apply to all of them together |
| `HSTS_ENABLED` | `false` | Sends `Strict-Transport-Security` | `true` when all traffic goes over TLS |
| `MAX_JSON_BODY_BYTES` | `1048576` | Maximum size of a JSON body (1 MiB) | Keep unless really needed |
| `WEBHOOK_ALLOW_PRIVATE` | `false` | Allows webhooks to private or local addresses (testing); ignored in production | Unset |

### Mail, links and retention

| Variable | Default | Purpose | Production |
|---|---|---|---|
| `SMTP_HOST` | empty | SMTP server. Without a value, mails are only written to the log (the body is only shown in `development`) | Mandatory |
| `SMTP_PORT` | `587` | SMTP port | `587` or your provider's |
| `SMTP_USER`, `SMTP_PASSWORD` | empty | SMTP credentials. The password is never logged | Environment secrets, not the repository's |
| `SMTP_FROM` | `CoreLog <no-reply@localhost>` | Sender | An address of the domain with SPF and DKIM configured |
| `APP_PUBLIC_URL` | `http://localhost:5173` | Public address of the frontend for mail links (recovery, verification, digest) | `https://` and the real domain |
| `LIVEKIT_URL`, `LIVEKIT_API_KEY`, `LIVEKIT_API_SECRET` | empty | Video server of the meetings module; see `docs/meetings.md` | All three or none |
| `AUTH_PASSWORD_ENABLED`, `AUTH_<PROVIDER>_*`, `AUTH_OAUTH_REDIRECT_BASE` | password on, providers off | Sign-in methods; see `docs/federated-login.md` | Set the client secrets only in `.env` |
| `PUBLIC_URL` | empty | Public base address of invitation links and of the calendar ICS subscription. Without it the request origin is used | The same public domain |
| `EMAIL_DIGEST_SCHEDULE` | `daily at 08:00 UTC` | When the mail digest is sent. Accepts `daily at 08:00 America/Bogota`, `every 10m` or `cron 0 8 * * *` | The local time of most of your users |
| `AUDIT_RETENTION_DAYS` | `365` | Days the audit is kept | According to the compliance policy |
| `PURGE_ENABLED` | `false` | Enables the daily purge (04:00 UTC) of issues and projects deleted more than 30 days ago | `true` after testing with `PURGE_DRY_RUN=true` |
| `PURGE_DRY_RUN` | `true` | With `true` the purge only logs what it would delete; with `false` it really deletes | `false` only when the test log is what you expect |
| `PURGE_RETENTION_DAYS` | `30` | Days a deleted item is kept before being purged (development retention; check the current value in `.env.example`) | `30` or the organization's policy |
| `PURGE_NOTIFICATION_RETENTION_DAYS` | `180` | Days old notifications are kept | According to the privacy policy |
| `PURGE_FINGERPRINT_RETENTION_DAYS` | `90` | Days session device fingerprints are kept | According to the privacy policy |
| `PURGE_DELETE_ORPHANS` | `false` | Deletes orphan files from the attachment folders | `false` until tested in dry-run mode |
| `SCHEDULER_DISABLED_JOBS` | empty | Scheduler tasks not registered in this process (handover to another service, see above) | empty |
| `RETENTION_DISABLED_RULES` | empty | Purge and cleanup rules that are skipped, without affecting the others (see above) | empty |

### Sample data tool

`cmd/seed` reads `SEED_PASSWORD` (mandatory, no default value, not printed) and `SEED_ALLOW_DATA_LOSS`. With `SEED_ALLOW_DATA_LOSS=yes`, `--force-reset` also empties a database that contains accounts that are not from the seed. Never define this variable or run the seed against a production database.

`deploy/docker-compose.prod.yml` passes to the API every variable in the tables above (except `RATE_LIMIT_DISABLED` and `WEBHOOK_ALLOW_PRIVATE`, which must not exist in production) and mounts persistent volumes for attachments, avatars, logos and imports. The mandatory ones use `${VAR:?message}`; the rest have a safe default. Values are read from `/opt/corelog/.env`.

## Production hardening checklist

Tick each item before opening the service to real users.

- [ ] **TLS:** all public traffic goes over HTTPS (nginx with a valid certificate) and `HSTS_ENABLED=true`. `DB_SSLMODE` consistent with the database's network.
- [ ] **Secrets:** `JWT_SECRET`, `TWO_FACTOR_ENCRYPTION_KEY` and `APP_ENCRYPTION_KEY` are random, different from each other and stored in the environment secrets, not in git. There is a copy in a secrets manager: without them the 2FA and webhook secrets cannot be decrypted.
- [ ] **Passwords:** own `DB_PASSWORD`; the seed (`cmd/seed`) has never been run on this database.
- [ ] **Proxies:** `TRUSTED_PROXIES` contains only nginx; neither the API nor the database is published outside `127.0.0.1` or the internal network.
- [ ] **CORS:** `CORS_ALLOWED_ORIGINS` lists only the frontend domain.
- [ ] **Limits:** `RATE_LIMIT_*` and `LOCKOUT_*` with the default values or stricter; `RATE_LIMIT_DISABLED` unset.
- [ ] **Mail:** `SMTP_*` configured, sender with SPF and DKIM, and password recovery and email verification tested with a real account. If you enable `REQUIRE_EMAIL_VERIFICATION=true`, confirm first that mails arrive.
- [ ] **Links:** `APP_PUBLIC_URL` and `PUBLIC_URL` point to the public domain with `https://`.
- [ ] **Retention and privacy:** `AUDIT_RETENTION_DAYS` in line with the policy; legal documents published and `LEGAL_ENFORCEMENT` decided; purge (`PURGE_*`) tested in dry-run mode first.
- [ ] **Backups:** the PostgreSQL dump and the attachment (`ATTACHMENTS_DIR`) and import (`IMPORTS_DIR`) volumes are in the daily backup, and the restore was tested in a separate environment.
- [ ] **Background tasks:** with several API replicas, confirm in the log that mail and digest are not sent twice; when in doubt, leave `JOBS_ENABLED=true` on only one.
- [ ] **Integrations:** `WEBHOOK_ALLOW_PRIVATE` unset; API tokens have an expiry and the minimum scope.
- [ ] **Observation:** review the API logs after deploying (warnings such as "APP_ENCRYPTION_KEY is not set" indicate pending configuration) and check that `GET /health` answers.

## Optional observability and edge

There are two optional Compose packages that do not apply themselves: `deploy/compose/observability.yml` (traces only: OpenTelemetry Collector and Jaeger, published only on `127.0.0.1`; Grafana, Prometheus and Loki are not part of this file) and `deploy/compose/edge.yml` (Caddy for a test environment or a future migration; it does not replace the production nginx with WAF and Anubis). How to start them, variables, alerts and consumption: [observability.md](observability.md).

## Optional API gateway (Traefik)

`deploy/compose/gateway.yml` adds Traefik v3 as a single-node gateway and service registry: services register with labels, the host's nginx stays the public edge and forwards to `127.0.0.1:18000`. It does not apply itself either. Architecture, labels, module subdomains, SSH tunnel access to the dashboard and Jaeger, deployment and rollback: [gateway.md](gateway.md). Nginx templates and their change procedure: `deploy/vps/nginx/README.md`.

## PgBouncer

From the next version, PostgreSQL connections go through PgBouncer (transaction mode for normal traffic and a session-mode alias for locks and `LISTEN`). Configuration, variables and checks in [`docs/pgbouncer.md`](pgbouncer.md); the compose layer is in `deploy/compose/pgbouncer.yml`.

## Optional layers and `COMPOSE_FILE`

The deployment copies the repository's `deploy/` folder to `/opt/corelog/deploy` and the base file to `/opt/corelog/docker-compose.yml`. The optional layers (`deploy/compose/pgbouncer.yml`, `gateway.yml`, `observability.yml`) are enabled on the server with the `COMPOSE_FILE` variable of `/opt/corelog/.env`, without touching the workflow:

```sh
# PgBouncer only
COMPOSE_FILE=docker-compose.yml:deploy/compose/pgbouncer.yml
# PgBouncer, Traefik gateway and observability
COMPOSE_FILE=docker-compose.yml:deploy/compose/pgbouncer.yml:deploy/compose/gateway.yml:deploy/compose/observability.yml
```

With the variable empty or absent only the base file is used. To go back, just remove the layer from `COMPOSE_FILE` and run `docker compose up -d --remove-orphans`. Before enabling a layer, validate the combination with `docker compose config -q` in `/opt/corelog`. Enable layers one at a time and compare with `deploy/vps/capacity-snapshot.sh` before and after.
