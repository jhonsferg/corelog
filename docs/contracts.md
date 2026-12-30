# Shared contracts

The `contracts/` directory holds the contracts shared by the Go monolith and the services to come (realtime, chat, meet, worker). Today it contains the domain event schemas in Protocol Buffers and the Go code generated from them. The REST API is still documented in `openapi.yaml`, at the repository root.

## Layout

| Path | Contents |
| --- | --- |
| `contracts/buf.yaml` | buf module: `STANDARD` lint rules and `FILE` compatibility rules |
| `contracts/buf.gen.yaml` | Code generation (Go into `contracts/gen/go`) |
| `contracts/proto/corelog/<domain>/v1/*.proto` | Schemas, one package per domain and version |
| `contracts/gen/go/` | Generated code; it is committed and never edited by hand |
| `contracts/events/events.md` | Event catalog: type, JSON payload, producer and consumers |
| `contracts/envelope_test.go` | Round-trip and golden-bytes tests |

## Event envelope

Every event travels inside `corelog.events.v1.EventEnvelope`: `id`, `type`, `aggregate_type`, `aggregate_id`, `organization_id`, `actor_id`, `occurred_at`, `schema_version`, `correlation_id`, `causation_id` and `payload`. The payload is a byte string with its `payload_content_type`: current events carry JSON (`application/json`) and new ones may carry a protobuf message (`application/x-protobuf; type=<message>`). This way a consumer decodes only the types it understands and forwards the rest untouched.

## Adding an event

1. Create or extend a file in `contracts/proto/corelog/events/v1/` with the payload message (fields in `snake_case`, enums with an `_UNSPECIFIED = 0` value).
2. Document the type (the `type` string), payload, producer and consumers in `contracts/events/events.md`.
3. Run `make contracts-lint` and `make contracts-generate`.
4. Add a test in `contracts/` with a round trip and, if the format is already in production, golden bytes.
5. Commit the `.proto` files, the generated code and the catalog together.

## Adding a service API

Create the package `contracts/proto/corelog/<service>/v1/` with its messages and its `service`. Add the plugins that clients need to `contracts/buf.gen.yaml` (there is a commented example for TypeScript); new languages are added only when a consumer uses them.

## Versioning rule

- Within `v1`, only new fields with new numbers are added. Never change the type or number of a field, and never reuse a removed number (use `reserved`).
- Fields, messages, enums and enum values are not removed or renamed in `v1`.
- A breaking change requires a new `v2` package that coexists with `v1`.
- Deploy in two releases: first publish the consumers that understand the new format, then the producers that emit it; `v1` is retired only when no service uses it.
- `buf breaking` in CI compares against `main` and blocks incompatible changes.

## Local use

There is no need to install buf: the targets use `go run github.com/bufbuild/buf/cmd/buf@v1.50.0` (pinned version). Generation downloads the remote Go plugin, so it needs network access.

| Command | What it does |
| --- | --- |
| `make contracts-lint` | Validates the schemas |
| `make contracts-breaking` | Compares against the `main` branch (fails while `main` has no `contracts/`; use `CONTRACTS_AGAINST` for another branch) |
| `make contracts-generate` | Regenerates `contracts/gen/go` |
| `make contracts-check` | Regenerates and fails if the committed code differs |
| `go test ./contracts/...` | Envelope and event tests |

The `.github/workflows/contracts.yml` workflow runs lint, compatibility, generation check and build when `contracts/**` changes.

## Event catalog

See `contracts/events/events.md`. It includes the mapping between the `domain_events` outbox row and the envelope, and a list of mismatches detected between producers and consumers.
