# PostgreSQL 18: migration from PostgreSQL 17

This document describes the migration of CoreLog's database from PostgreSQL 17 to PostgreSQL 18: why it is done, what changes in the official image, the exact cutover order on the VPS, how to verify the data, how to go back and what to do with the local environment.

## 1. Why

PostgreSQL 17 is no longer the newest fully supported version. PostgreSQL 18 brings performance and maintenance improvements, and the project keeps the 17 branch only with fixes. The production database is small (tens of MB), so the migration cost is low and it pays off to do it now, while the data volume allows a full logical copy in a few minutes.

The migration uses `pg_dump` and a restore into a new database (not `pg_upgrade`): it is simpler to verify, leaves the old volume untouched as an emergency exit and does not depend on having both versions' binaries at once.

## 2. What changes in the official `postgres` image

Checked with the `postgres:17-alpine` and `postgres:18.7-alpine` images (versions 17.12 and 18.7):

| Aspect | PostgreSQL 17 | PostgreSQL 18 |
| --- | --- | --- |
| `PGDATA` | `/var/lib/postgresql/data` | `/var/lib/postgresql/18/docker` |
| Volume declared in the image | `/var/lib/postgresql/data` | `/var/lib/postgresql` |
| Data checksums | off by default | on by default (`data_checksums = on`) |

Consequences for the stack:

- The PostgreSQL 18 volume is mounted at `/var/lib/postgresql`. Mounting it at `/var/lib/postgresql/data` (version 17's path) with the 18 image leaves the old database in a subfolder the container does not use: the application would start with an empty database.
- That is why the new volume has a **different name** (`corelog_pg18_data`). The PostgreSQL 17 volume (`corelog_db_data`) is not mounted in any new service and is kept for rollback.
- Checksums are enabled in the new database. They do not affect the application; they have a small CPU cost on writes.
- The cutover uses the `pg_dump` of the source container (17), restored into the target container (18). No client needs to be installed on the server.

Chosen image: `postgres:18.7-alpine` (the current stable minor version when this was written; the image reports `PG_VERSION=18.7`). The minor tag is pinned so image updates are explicit.

## 3. Extensions and SQL

The migrations in `migrations/postgres` use `pgcrypto` (migration 1) and `pg_trgm` (migration 42, created conditionally). Both are available in PostgreSQL 18.7 (`pgcrypto` 1.4, `pg_trgm` 1.6). The 60 migrations apply without errors on PostgreSQL 18.7 and the Go suite runs against that database (see section 8).

Behavior difference found in the rehearsal: when deleting a row referenced by an `ON DELETE RESTRICT` foreign key, PostgreSQL 17 returns SQLSTATE `23503` (`foreign_key_violation`) and PostgreSQL 18 returns `23001` (`restrict_violation`). The application code that translates those errors into "in use" or "invalid reference" now accepts both codes (`internal/workflow`, `internal/issue`, `internal/project`, `internal/calendar` and `internal/platform/retention`). Any new code that compares SQLSTATE must accept both.

## 4. Cutover on the VPS

Run in `/opt/corelog`. The commands are in `deploy/vps/postgres-17-to-18.sh`, which prints each step.

Estimated downtime (not measured at real scale): the API and UI are stopped from step 1 to the end of step 8. For 15-60 MB, dump and restore take seconds or a few minutes; the expected total downtime is **5 to 15 minutes**, depending on size and container startup time. In the rehearsal of section 8 (256 KB compressed dump) the whole `migrate` process took about 20 seconds.

Cutover order:

1. **Disable automatic deployment.** In GitHub, the deployment workflow runs on every `push` to `main` if `AUTO_DEPLOY` is `true`. While the cutover is in progress it must not run: a deployment with the new file would start an empty database. Leave `AUTO_DEPLOY` as `false` or do not merge until finished.
2. **Backup first (without stopping anything).**
   `sh /opt/corelog/deploy/vps/postgres-17-to-18.sh plan` (read-only: version, sizes, counts) and then `sh .../postgres-17-to-18.sh backup`. It produces `/var/backups/vps/corelog-pg17-YYYYMMDD-HHMMSS.sql.gz` with its `.sha256`, plus the source counts and checksums.
3. **Put the PostgreSQL 18 file in place without starting it.** Copy `deploy/docker-compose.prod.yml` to `/opt/corelog/docker-compose.yml` and, if layers are used (`COMPOSE_FILE` in `.env`), copy `deploy/` too. Do not run `docker compose up` yet. The `migrate` script refuses to continue if the file still points to PostgreSQL 17.
4. **Cutover.** `sh .../postgres-17-to-18.sh migrate`. The script does, in this order:
   1. Stops `api`, `worker` and `ui` (the writers).
   2. Computes source counts and checksums with the database still up (read-only).
   3. Dumps the final database to `/var/backups/vps/cutover-YYYYMMDD-HHMMSS/final-pg17.sql.gz`.
   4. Stops the PostgreSQL 17 `db` service. The old container is removed when the service is recreated; **its volume is not touched**.
   5. Starts `db` with the 18 image and the `<project>_corelog_pg18_data` volume (empty, created by compose).
   6. Restores the dump with `psql -v ON_ERROR_STOP=1`.
   7. Compares per-table counts and key checksums (`issues`, `comments`, `users`, `projects`, `organizations`). **If there is any difference, the script ends with an error and does not start the API.**
   8. Starts the rest of the stack and checks `/health`.
5. **Manual verification** (section 5), and re-enable `AUTO_DEPLOY` only when the PostgreSQL 18 file is on `main`.

If step 4 fails before substep 8, the PostgreSQL 17 database is still on its volume. See section 6.

## 5. Verification

Check queries in the new container (`docker exec -it <project>-db-1 psql -U corelog -d corelog`):

```sql
show server_version;                 -- 18.x
show data_checksums;                 -- on
select count(*) from issues;         -- same as the source
select md5(string_agg(id::text, ',' order by id)) from issues;   -- same as the source
select count(*) from schema_migrations where dirty;              -- 0 rows
select version, dirty from schema_migrations;                     -- same version as before the cutover
```

The script already compares every table of the `public` schema and the key checksums. The files `counts-pg17.txt`, `counts-pg18.txt`, `checksums-pg17.txt` and `checksums-pg18.txt` remain in the cutover folder.

After the cutover also check: sign-in, an issue list, a search, creating a comment and `GET /health` from the server itself.

## 6. Rollback

There are two situations:

- **Failure during `migrate` (before substep 8).** The PostgreSQL 17 volume (`<project>_corelog_db_data`) has not been modified. Run `sh .../postgres-17-to-18.sh rollback`. It is the same as going back after a successful cutover, but without a prior dump if the new container is not up.
- **Problem after the cutover.** `rollback` first saves a dump of the PostgreSQL 18 database (`/var/backups/vps/rollback-from-pg18-*.sql.gz`) to recover by hand the writes made after the cutover. Then it writes `docker-compose.pg17-rollback.yml` (image `postgres:17-alpine` and volume `corelog_db_data` at `/var/lib/postgresql/data`), stops the writers, and starts `db` with that layer and the rest of the stack.

Important points about rollback:

- Writes made in PostgreSQL 18 after the cutover are not on the old volume. They can only be recovered from the saved dump.
- **Add `docker-compose.pg17-rollback.yml` to `COMPOSE_FILE` in `/opt/corelog/.env`** (after the base file, separated by a colon). Otherwise the next deployment puts the database back on PostgreSQL 18 with the new volume.
- The layer uses `!override`, which requires Docker Compose 2.24.4 or later. Check with `docker compose version`.
- No volume is deleted in any case.

## 7. Local environment

The local stack (`docker-compose.local.yaml`, project `corelog-local`) stays on PostgreSQL 17 on purpose. Its `corelog-local_corelog_local_db_data` volume contains PostgreSQL 17 data, and the new service, without a prior copy, would start an empty database.

Steps to migrate the local environment:

1. Stop the API if it is running (`docker stop corelog-local-api-1`), so it does not write during the copy.
2. Dump the current database with `pg_dump --no-owner --no-privileges`.
3. Restore the dump with `psql -v ON_ERROR_STOP=1` into a new PostgreSQL 18 volume (`corelog-local_corelog_local_pg18_db_data`) and compare per-table counts. Do not modify or delete the old volume.
4. In `docker-compose.local.yaml`, in the `db` service: image `postgres:18.7-alpine`, volume `corelog_local_pg18_db_data:/var/lib/postgresql`, and declare `corelog_local_pg18_db_data:` in the `volumes` section (keeping `corelog_local_db_data:` for reference).
5. `docker compose -f docker-compose.local.yaml up -d db api ui` and check the application.

To go back locally, restore the previous lines of the file and start the stack: the PostgreSQL 17 volume is still intact. Delete the new volume only when you are sure it holds no data you care about.

## 8. Rehearsal performed

Everything with test containers and volumes (prefix `pg18-`, ports 17200-17219), synthetic data and no real credentials. No container or volume of the local stack was used or modified.

- Migrations: the 60 in `migrations/postgres` applied on PostgreSQL 18.7 with `migrate/migrate:v4.17.1`.
- Full Go suite (`go test ./cmd/... ./internal/...`) against PostgreSQL 18.7: every package `ok` (137), and `TestPerformanceHotEndpoints` green. Before fixing the code of section 3 there was a single failure (`TestDeleteStatusInUseByAWorkflowOrAnIssue`, SQLSTATE 23001), which passes on PostgreSQL 17 and on 18 after the fix.
- Copy procedure (`pg_dump --no-owner --no-privileges` from 17.12, restore with `psql -v ON_ERROR_STOP=1` on 18.7): 89 tables, identical per-table counts, identical checksums of `issues`, `comments`, `users`, `projects`, `organizations`.
- Scripts: `plan`, `backup`, `migrate` (on the test project, with PostgreSQL 17 before and PostgreSQL 18 after) and `rollback` (back to PostgreSQL 17 with the original volume, with the data intact).

## 9. Pending and limitations

- The error path of `migrate` (different counts) was not tested with real data: the comparison is the same as in the successful case, but a difference was not forced.
- Downtime figures are estimates; they must be measured at the first cutover.
- `docker-compose.yaml` (root, for `make docker-up`) stays on PostgreSQL 17 with the `corelog_db_data` volume for the same reason as the local one.
- Check the VPS's Docker Compose version before the cutover (`!override` requires 2.24.4 or later).
