# Object storage

CoreLog stores binary files (attachments, avatars, logos, reports and exports) through the `internal/platform/blobstore` port. The adapter is chosen with `BLOB_DRIVER`:

| Value | Use | Infrastructure |
| --- | --- | --- |
| `disk` (default) | A local directory, atomic writes. Development and small deployments. | None |
| `s3` | Any S3-compatible service. Recommended: Garage 2.x. | `deploy/compose/objectstore.yml` |
| `memory` | Tests only. Content is lost when the process exits. | None |

The chosen server is **Garage v2.6.0** (image `dxflrs/garage:v2.6.0`), a single-node service with one copy of each object. SeaweedFS remains a future alternative: the port does not depend on any Garage-specific feature.

## What the port does not depend on

- **Server-side encryption (SSE).** Garage silently ignores SSE headers. CoreLog never sends them, so behavior is the same on any service. If encryption at rest is needed, apply it at disk or volume level.
- **Object versioning.** Not used. Protection against accidental deletion is the backup described below.

## Enabling S3 storage

1. Generate the secrets (they are not stored in git):

   ```sh
   openssl rand -hex 32   # GARAGE_RPC_SECRET (64 hexadecimal characters)
   openssl rand -hex 32   # GARAGE_ADMIN_TOKEN
   ```

   The access key must have the form `GK` followed by 24 hexadecimal characters (for example `GK` + `openssl rand -hex 12`) and the secret 64 hexadecimal characters (`openssl rand -hex 32`).

2. Add the variables to the local `.env` (not versioned):

   ```sh
   GARAGE_RPC_SECRET=...
   GARAGE_ADMIN_TOKEN=...
   BLOB_S3_BUCKET=corelog
   BLOB_S3_ACCESS_KEY=GK...
   BLOB_S3_SECRET_KEY=...
   BLOB_DRIVER=s3
   BLOB_S3_ENDPOINT=http://garage:3900
   ```

3. Bring up the layer from the repository root, on top of the local stack:

   ```sh
   docker compose --project-directory . -f docker-compose.local.yaml -f deploy/compose/objectstore.yml up -d
   ```

   The `garage-init` service creates the cluster layout, the bucket and the key, and exits with code 0. You can run it again: each step checks first whether it already exists.

4. Check the status:

   ```sh
   docker compose --project-directory . -f docker-compose.local.yaml -f deploy/compose/objectstore.yml logs garage-init
   ```

To disable it, just remove `-f deploy/compose/objectstore.yml` from the command and set `BLOB_DRIVER=disk`.

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `BLOB_DRIVER` | `disk` | `disk`, `s3` or `memory`. |
| `BLOB_DISK_ROOT` | `data/blobs` | Directory of the `disk` adapter. |
| `BLOB_S3_ENDPOINT` | (empty) | Base URL of the service, with `http://` or `https://` and no path. Example: `http://garage:3900`. |
| `BLOB_S3_REGION` | `garage` | Signing region. Garage uses `garage` by default (`s3_region` in `garage.toml`). |
| `BLOB_S3_BUCKET` | (empty) | Existing bucket. Must be 3 to 63 lowercase characters, digits, dots or hyphens. |
| `BLOB_S3_ACCESS_KEY` | (empty) | Key identifier. Required with `s3`. |
| `BLOB_S3_SECRET_KEY` | (empty) | Key secret. Required with `s3`. Never logged: the configuration's representation hides it. |
| `BLOB_S3_PATH_STYLE` | `true` | `http://endpoint/bucket/key` addressing. Garage needs this mode without wildcard DNS. |

Compose layer variables: `GARAGE_RPC_SECRET` and `GARAGE_ADMIN_TOKEN` (required), `BLOB_S3_HOST_PORT` (port published on `127.0.0.1`, 3900 by default), `GARAGE_LOG`, `GARAGE_ZONE`, `GARAGE_CAPACITY_BYTES`.

## Ports and security

- The S3 port is published only on `127.0.0.1`. Other services reach it through the Compose network.
- The administration API (port 3903) is not published. It is reachable from the Compose network and protected by `GARAGE_ADMIN_TOKEN`; the init job uses it.
- The Garage container has a 128 MB memory limit.

## Backup and restore

There are two levels. Both are mandatory in production.

**1. Bucket copy (recommended, online).** Use an S3 client with the read-only key or the application key, for example `rclone`:

```sh
# Backup: the whole bucket to a directory off the server
rclone sync garage:corelog /path/to/backup/corelog-$(date +%F)
# Restore: from the backup directory to the bucket
rclone sync /path/to/backup/corelog-YYYY-MM-DD garage:corelog
```

Configure rclone's `garage` remote with provider `Other`, `endpoint = http://127.0.0.1:17702` (or the published port), `region = garage`, `force_path_style = true` and the key's credentials.

**2. Volume copy (offline).** Stop Garage before copying the `garage_meta` and `garage_data` volumes, so they do not change during the copy:

```sh
docker compose --project-directory . -f docker-compose.local.yaml -f deploy/compose/objectstore.yml stop garage
# copy the volumes with your usual tool (for example, a one-off container with tar)
docker compose --project-directory . -f docker-compose.local.yaml -f deploy/compose/objectstore.yml start garage
```

The two copies must be kept together: the metadata volume and the data volume form a single state.

> Verification status: the `rclone` backup and restore procedure has not yet been run against the server. Before relying on it, test a full restore in a separate Compose project (`-p`).

## License

Garage is distributed under **AGPL-3.0**. CoreLog runs it unmodified, as an independent service that communicates over HTTP. With that use, the AGPL obligation applies to modifications of Garage, not to CoreLog's code. If Garage is modified or its code is integrated, the AGPL requires publishing those modifications to the service's users. This note is informational and is not legal advice.

## What Garage does not support (or is not used)

- Server-side encryption (SSE-S3, SSE-KMS, SSE-C): silently ignored.
- Object versioning and Object Lock.
- Complex IAM policies: authorization is per bucket and per key (read, write, owner).
- Bucket event notifications and cross-site replication: not tested in this single-node setup.
- Conditional writes (`If-None-Match`): not verified. That is why the adapter checks for existence before writing when `IfNotExists` is requested, and that check is not atomic on S3.
- Multipart uploads: the SDK may use them for large objects; the 20 MB test passed, but the adapter does not expose them as an API.

## Measured performance

Measured with the real `dxflrs/garage:v2.6.0` container on the same machine (Windows 11, Docker Desktop). Each figure comes from 500 sequential operations, with the `s3` adapter and with the `disk` adapter on the same machine volume.

| Size | Operation | Adapter | p50 | p99 |
| --- | --- | --- | --- | --- |
| 4 KB | Put | s3 | 5.95 ms | 9.49 ms |
| 4 KB | Put | disk | 2.05 ms | 2.69 ms |
| 4 KB | Get | s3 | 3.70 ms | 5.33 ms |
| 4 KB | Get | disk | 0 ms (*) | 1.00 ms |
| 5 MB | Put | s3 | 51.1 ms | 101.3 ms |
| 5 MB | Put | disk | 7.15 ms | 33.4 ms |
| 5 MB | Get | s3 | 29.7 ms | 43.2 ms |
| 5 MB | Get | disk | 2.08 ms | 3.29 ms |

(*) The Windows clock has coarse resolution; values below 1 ms are not reliable.

Garage container memory (`docker stats`, includes the container's page cache): 37.3 MiB idle and 40.3 MiB after the 4,000 operations. Well below the 128 MB limit.

To repeat the measurement: with the service running, export `CORELOG_TEST_S3_LATENCY=1` together with the `CORELOG_TEST_S3_ENDPOINT`, `CORELOG_TEST_S3_ACCESS_KEY`, `CORELOG_TEST_S3_SECRET_KEY` and `CORELOG_TEST_S3_BUCKET` variables, and run `go test ./internal/platform/blobstore/s3/ -run TestLatency -v`.

## Conformance tests

`internal/platform/blobstore/blobstoretest` defines 17 scenarios that every adapter must pass. To run the S3 one against a local Garage:

```sh
export CORELOG_TEST_S3_ENDPOINT=http://127.0.0.1:3900
export CORELOG_TEST_S3_ACCESS_KEY=GK...
export CORELOG_TEST_S3_SECRET_KEY=...
export CORELOG_TEST_S3_BUCKET=corelog
go test ./internal/platform/blobstore/... -v
```

Without those variables, the S3 scenario is skipped.
