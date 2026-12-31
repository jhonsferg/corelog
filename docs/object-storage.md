# Object storage

CoreLog stores binary files (attachments, avatars, logos, reports and exports) through the `platform/blobstore` port. The adapter is chosen with `BLOB_DRIVER`:

| Value | Use | Infrastructure |
| --- | --- | --- |
| `disk` (default) | A local directory, atomic writes. Development and small deployments. | None |
| `s3` | Any S3-compatible service. | An existing bucket |
| `memory` | Tests only. Content is lost when the process exits. | None |

## What the port does not depend on

- **Server-side encryption (SSE).** CoreLog never sends SSE headers. If encryption at rest is needed, apply it at the provider, disk or volume level.
- **Object versioning.** Not used. Protection against accidental deletion is the backup described below.

## Enabling S3 storage

Create a bucket and an access key at the provider, then set in `.env`:

```sh
BLOB_DRIVER=s3
BLOB_S3_ENDPOINT=https://s3.example.com
BLOB_S3_REGION=...
BLOB_S3_BUCKET=corelog
BLOB_S3_ACCESS_KEY=...
BLOB_S3_SECRET_KEY=...
```

The repository does not ship an object storage server.

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `BLOB_DRIVER` | `disk` | `disk`, `s3` or `memory`. |
| `BLOB_DISK_ROOT` | `data/blobs` | Directory of the `disk` adapter. |
| `BLOB_S3_ENDPOINT` | (empty) | Base URL of the service, with `http://` or `https://` and no path. Example: `https://s3.example.com`. |
| `BLOB_S3_REGION` | `garage` | Signing region of the provider. |
| `BLOB_S3_BUCKET` | (empty) | Existing bucket. Must be 3 to 63 lowercase characters, digits, dots or hyphens. |
| `BLOB_S3_ACCESS_KEY` | (empty) | Key identifier. Required with `s3`. |
| `BLOB_S3_SECRET_KEY` | (empty) | Key secret. Required with `s3`. Never logged: the configuration's representation hides it. |
| `BLOB_S3_PATH_STYLE` | `true` | `http://endpoint/bucket/key` addressing. Garage needs this mode without wildcard DNS. |

Compose layer variables: `GARAGE_RPC_SECRET` and `GARAGE_ADMIN_TOKEN` (required), `BLOB_S3_HOST_PORT` (port published on `127.0.0.1`, 3900 by default), `GARAGE_LOG`, `GARAGE_ZONE`, `GARAGE_CAPACITY_BYTES`.

## Backup

With `s3`, back up the bucket with the provider tools or `rclone sync`, together with the database dump.

## Limits

- Conditional writes are not used: the adapter checks for existence before writing when `IfNotExists` is requested, and that check is not atomic on S3.
- Multipart uploads: the SDK may use them for large objects, but the adapter does not expose them as an API.

## Conformance tests

`platform/blobstore/blobstoretest` defines 17 scenarios that every adapter must pass. To run the S3 one, point it at a disposable bucket:

```sh
export CORELOG_TEST_S3_ENDPOINT=https://s3.example.com
export CORELOG_TEST_S3_ACCESS_KEY=...
export CORELOG_TEST_S3_SECRET_KEY=...
export CORELOG_TEST_S3_BUCKET=corelog
go test ./platform/blobstore/... -v
```

Without those variables, the S3 scenario is skipped.
