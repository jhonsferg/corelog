# PgBouncer: CoreLog's connection pool

This document explains why CoreLog uses PgBouncer in production, which logical database each kind of
work uses, how to configure it, how to watch it and how to return to a direct connection.

## Why

Each API instance opens its own connections to PostgreSQL. With several replicas, or with the background
processes (dispatchers, scheduler, purge), the number of connections grows quickly and PostgreSQL performs
worse with many active connections. PgBouncer sits in front: clients (the API) open many lightweight
connections and PgBouncer spreads a small number of real PostgreSQL connections among them.

The pool mode determines what can be done with a connection:

- **Transaction** (`pool_mode=transaction`): one real connection serves several clients, between transactions.
  It is the most efficient mode and the one normal HTTP requests use.
- **Session** (`pool_mode=session`): one real connection is assigned to a client until the client
  disconnects. It is required for anything that lives in the PostgreSQL session.

What lives in the session and **cannot** go through the transaction pool:

- `LISTEN` / `NOTIFY` (the real-time notification bus, `internal/platform/sse/bus.go`).
- Session advisory locks (`pg_try_advisory_lock` / `pg_advisory_lock` followed by the unlock on the same
  connection): event dispatchers, scheduler leader, retention tasks and the lock of the automation's
  scheduled rules.

Transactional advisory locks (`pg_advisory_xact_lock`) do work in transaction mode.

## Two logical databases

A single PgBouncer exposes two logical databases pointing at the same PostgreSQL database:

| Alias | Pool mode | What uses it |
| --- | --- | --- |
| `corelog` | `transaction` | HTTP requests, normal reads and writes (the API's main pool). `migrate` does not go through PgBouncer. |
| `corelog_session` | `session` | Session advisory locks, the bus's `LISTEN` connection and the scheduler leader. |

In the code, the session handle (`database.OpenSession`) is passed only to the event dispatchers, the
scheduler (leader), the retention tasks, the scheduled rule lock and the SSE bus. The rest of the
application uses the normal handle. If the `DB_SESSION_*` variables are not set, both handles are the same
and behavior is identical to before.

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `DB_HOST`, `DB_PORT`, `DB_NAME` | `localhost`, `5432`, `corelog` | Target of the main connection. With PgBouncer: `pgbouncer`, `6432`, `corelog`. |
| `DB_POOLER` | `none` | `none` connects directly. `pgbouncer` says the main connection goes through PgBouncer in transaction mode. Any other value is rejected at startup. |
| `DB_SESSION_HOST` | same as `DB_HOST` | Host of the session database. |
| `DB_SESSION_PORT` | same as `DB_PORT` | Port of the session database. |
| `DB_SESSION_NAME` | same as `DB_NAME` | Session database. With PgBouncer: `corelog_session`. |
| `DB_MAX_OPEN_CONNS` | `25` (`10` with `DB_POOLER=pgbouncer`) | Maximum connections of the main pool. With PgBouncer the low value is recommended because PgBouncer multiplexes. |
| `DB_MAX_IDLE_CONNS` | `25` (`10` with `DB_POOLER=pgbouncer`) | Idle connections kept. |

Validation rules:

- With `DB_POOLER=pgbouncer` the session database must differ from the main one (`DB_SESSION_NAME`,
  or `DB_SESSION_HOST`/`DB_SESSION_PORT`). Otherwise the application does not start: with the transaction pool,
  session locks do not work.
- The application's session pool has at most 8 open and 2 idle connections (constants in
  `internal/platform/database/postgres.go`).
- If `DB_MAX_OPEN_CONNS` is set explicitly, it is honored even with `DB_POOLER=pgbouncer`.

The `.env.example` file documents the same variables.

## Deployment

Files:

- `deploy/compose/pgbouncer.yml`: Compose overlay with the `pgbouncer` service and the `api` configuration.
- `deploy/pgbouncer/pgbouncer.ini`: PgBouncer configuration (template).
- `deploy/pgbouncer/entrypoint.sh`: generates the `userlist` and the configuration from `DB_USER` and `DB_PASSWORD`
  at startup, so no password enters the repository.

Enabling it locally (requires `DB_PASSWORD` in the environment, because the overlay demands it):

```sh
docker compose -f docker-compose.local.yaml -f deploy/compose/pgbouncer.yml up -d
```

Enabling it in production (on top of the production file, in the same deployment directory):

```sh
docker compose -f deploy/docker-compose.prod.yml -f deploy/compose/pgbouncer.yml up -d
```

Notes:

- The image is `pgbouncer/pgbouncer:1.25.1` (PgBouncer 1.25.1). PgBouncer 1.23 or later is required.
- The service publishes no ports: it is only reachable from the Compose network.
- `migrate` still connects directly to `db`: migrations are DDL and must not go through the pool.
- The `worker` service of the local compose `split` profile does not go through the overlay. If used, it may stay
  connected directly (it works the same).
- The overlay sets `DB_MAX_OPEN_CONNS` and `DB_MAX_IDLE_CONNS` to `10` by default (`${VAR:-10}`), which replaces the `25`
  of the production file. For another value, set the variable at startup.

## Sizing

- PostgreSQL: `max_connections` is `100` by default. Reserve at least 10 for superuser and maintenance.
- PgBouncer: `default_pool_size = 20` real connections per logical database and user. With both databases the
  theoretical peak is 40 real connections.
- API client per replica: up to 10 transaction connections and up to 8 session ones. In session mode, each
  open connection holds a real session pool connection while it exists, even when idle.
- Rule of thumb: `default_pool_size` of `corelog_session` >= 8 x API replicas + a margin of 2. With 2 replicas,
  20 is enough; from 3 replicas on, raise `pool_size` of `corelog_session` in `pgbouncer.ini`.
- `max_client_conn = 400` easily covers the expected replicas and background processes.
- `reserve_pool_size = 5` gives headroom when the pool saturates for a moment.
- `max_prepared_statements = 100` lets the driver use prepared statements in transaction mode.

## Monitoring

PgBouncer administration console: the `pgbouncer` logical database (the admin user is `DB_USER`).
From the `db` container, which includes `psql`:

```sh
docker compose exec -e PGPASSWORD="$DB_PASSWORD" db psql -h pgbouncer -p 6432 -U "$DB_USER" -d pgbouncer -c "SHOW POOLS"
docker compose exec -e PGPASSWORD="$DB_PASSWORD" db psql -h pgbouncer -p 6432 -U "$DB_USER" -d pgbouncer -c "SHOW STATS"
docker compose exec -e PGPASSWORD="$DB_PASSWORD" db psql -h pgbouncer -p 6432 -U "$DB_USER" -d pgbouncer -c "SHOW CLIENTS"
docker compose exec -e PGPASSWORD="$DB_PASSWORD" db psql -h pgbouncer -p 6432 -U "$DB_USER" -d pgbouncer -c "SHOW SERVERS"
```

Columns that matter in `SHOW POOLS`:

- `cl_active` and `cl_waiting`: clients with a running transaction and clients waiting for a real connection.
  A `cl_waiting` sustained above zero indicates an insufficient pool or slow queries.
- `sv_active`: busy real connections. If it reaches the pool maximum with high `cl_waiting`, raise the pool or
  reduce the number of replicas.
- `maxwait`: maximum seconds a client has waited. High values indicate saturation.

If `SHOW POOLS` shows `corelog_session` with a high, stable `sv_active`, that is normal: it is the locks and the
`LISTEN` of each replica and its dispatchers.

## Precautions

- **Session features on the `corelog` alias**: do not use `LISTEN`, session locks, `SET` (without `SET LOCAL`),
  temporary tables, explicit `PREPARE` meant to be reused across transactions, or `WITH HOLD`. In transaction
  mode, any session state is lost or moves to another connection.
- **Prepared statements**: the `pgx` driver uses named prepared statements. PgBouncer 1.21 and later support
  them with `max_prepared_statements > 0`, and it is configured that way. With the value at zero, PgBouncer does
  not know the client's prepared statements and, according to its documentation, queries fail with
  `prepared statement does not exist` (the latter was not tested in this environment). Do not lower it to zero.
- **`search_path`**: PgBouncer does not forward the `search_path` startup parameter. A client that sends it gets
  `unsupported startup parameter: search_path`. The application does not use it. Integration tests that depend on
  `search_path` do not work against PgBouncer.
- **Long transactions**: an open transaction holds a real connection for its whole duration. Keep
  transactions short.
- **`DISCARD ALL`** (`server_reset_query`): in session mode it cleans the connection when the client disconnects,
  which also releases session advisory locks. Do not remove it.
- **Passwords**: the `userlist` is generated at startup. Double quotes in the password are escaped, but
  avoid control characters in it.

## Verification performed

Measured in the local environment (PgBouncer 1.25.1, PostgreSQL 17.11):

- Session advisory lock taken and released on the same connection, 200 repetitions under background load:
  - direct connection: 200 of 200 releases confirmed;
  - `corelog_session` alias: 200 of 200 confirmed;
  - `corelog` alias (transaction): only 22 locks were taken (178 times another pool session held the lock) and
    21 of 22 releases were not confirmed by the server.
- `LISTEN` / `NOTIFY`: the notification arrives through `corelog_session`; through `corelog` it does not (3 s timeout).
- Prepared statements on the `corelog` alias: 4000 parameterized queries and 4000 inside transactions, without
  errors.
- Load of 100 simultaneous clients against the `corelog` alias: `SHOW POOLS` showed 20 active real connections
  and 80 waiting clients; there were no failures.
- API with 100 simultaneous requests (`/api/v1/meta/countries` and `/api/v1/legal/documents`): all 200. `/health`
  and `/ready` answered 200.

## Returning to a direct connection

1. Start without the overlay: `docker compose -f docker-compose.local.yaml up -d` (or `-f docker-compose.yaml`, or
   the production file without `deploy/compose/pgbouncer.yml`).
2. If `.env` has `DB_POOLER`, `DB_SESSION_*` or `DB_HOST=pgbouncer`, remove them or set the direct values:
   `DB_POOLER=none`, `DB_HOST=db`, `DB_PORT=5432`, without `DB_SESSION_*`.
3. With `DB_POOLER=none` and no `DB_SESSION_*`, the application uses a single handle as before.
4. With `DB_POOLER=pgbouncer` the application requires a session database different from the main one: it is not
   possible to use a single transaction alias behind PgBouncer.
