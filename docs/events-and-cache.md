# Events and cache

CoreLog uses two technology-independent ports: the event bus
(`internal/platform/eventbus`) and the cache (`internal/platform/cache`). Domain code
depends only on the ports. Adapters are chosen by configuration, so changing
technology does not touch the domain.

## Ports

- `eventbus.Bus`: `Publish(ctx, Message) error`, `Subscribe(ctx, Subscription, Handler) (Subscriber, error)`,
  `Close() error`. A `Message` has `ID` (idempotency key), `Type`, `Subject` (ordering key),
  `Headers`, `ContentType`, `Payload` and `OccurredAt`.
- `cache.Cache`: `Get`, `Set` (with TTL and tags), `Delete`, `GetOrLoad` (single-flight and negative caching),
  `Invalidate(namespace, name)` and `Close`.

## Drivers and configuration

| Variable | Values | Default | Use |
| --- | --- | --- | --- |
| `EVENTBUS_DRIVER` | `memory`, `postgres`, `nats` | `memory` | `memory` within one process; `postgres` uses the `domain_events` table; `nats` uses JetStream (see the NATS section) |
| `CACHE_DRIVER` | `none`, `memory` | `none` | `none` stores nothing; `memory` is an in-process LRU |
| `CACHE_PREFIX` | text | `corelog` | service key prefix |
| `CACHE_MAX_ENTRIES` | positive integer | `10000` | maximum LRU size |
| `CACHE_NEGATIVE_TTL` | duration | `30s` | how long a "not found" is remembered |

The factories `eventbus/selector.Open(driver, Settings)` and `cache/selector.Open(driver, Settings)` return
the matching adapter. They are not yet wired into the startup of `cmd/api`.

## Semantics

- **At least once.** A message stays pending until the handler returns `nil`, or until it is
  discarded (`MaxDeliver` attempts, 5 by default, or `eventbus.ErrPermanent`). Handlers must be idempotent.
- **Deduplication.** `Publish` ignores an `ID` already accepted in the last 24 hours and returns `nil`.
- **Order.** A durable name processes messages in publication order. Members of a queue group
  may run in parallel only if the adapter keeps order per `Subject`.
- **Handler errors.** `nil` acknowledges; `ErrPermanent` discards at once; any other error
  is retried after `Backoff` (exponential from 100 ms by default, capped at 30 s).
- **Cache.** Keys carry the service prefix. `GetOrLoad` runs a single load per key
  even with concurrent calls. An `ErrNotFound` is stored as a negative result. `Invalidate`
  makes entries with that tag miss from that moment on.

### Adapter limits

- `memory` (bus): keeps the whole stream in memory, without limit; processes serially per durable name.
  A durable position survives as long as the same bus instance lives.
- `postgres` (bus): polls `domain_events` with the same advisory lock as the dispatcher. Retries
  are counted in the process: after a restart, a failing message starts over. A `Publish` does not
  join the caller's transaction. Events without concurrent commit order may be
  skipped, like the existing dispatcher. Bus messages are also visible to the
  consumers of `events`, which ignore types they do not know.
- `memory` (cache): bounded LRU, copied values, version-based tags.
- `noop` (cache): stores nothing; it is the default.

## NATS driver (JetStream)

Adapter `internal/platform/eventbus/nats`. It requires a NATS server with JetStream enabled.

| Variable | Default | Use |
| --- | --- | --- |
| `NATS_URL` | `nats://localhost:4222` | server address. Inside the compose network: `nats://nats:4222` |
| `NATS_STREAM` | `COREDOMAIN` | JetStream stream that stores the events (letters, digits, `-` and `_`) |
| `NATS_DUPLICATE_WINDOW` | `2m` | window in which the server discards a repeated `ID` |
| `NATS_USER` / `NATS_PASSWORD` | empty | user and password authentication (together) |
| `NATS_TOKEN` | empty | token authentication. Do not combine with user and password |
| `NATS_CONNECT_TIMEOUT` | `5s` | maximum time to connect and prepare the stream |

Credentials are never written to logs: `config.EventBusConfig` and `nats.Config` hide them in `String()`.

### Subjects and headers

- The stream captures `corelog.events.>`.
- `Publish` sends each message to `corelog.events.<type>`. Type characters outside `[A-Za-z0-9_-]`
  become `_` (`issue.created` is published as `corelog.events.issue_created`). The exact type travels in the
  `Corelog-Type` header, so the consumer always receives the original type.
- Headers: `Nats-Msg-Id` (the message `ID`, server deduplication), `Corelog-Subject` (ordering key),
  `Corelog-Content-Type`, `Corelog-Occurred-At` (RFC 3339) and `Corelog-Headers` (own headers as JSON,
  to preserve letter case).

### Delivery semantics

- **Durable consumer per name.** Each `Subscription.Name` is a durable pull consumer with explicit ack.
  Several subscriptions with the same name share the consumer: that is the queue group. A different name
  receives every message on its own.
- **One pending delivery at a time.** The consumer uses `MaxAckPending=1`: a single unacknowledged message at a time.
  Messages are processed in stream order, and group members never run in parallel.
  The price is throughput: a group processes one message per round trip to the server.
- **Order.** Order is strict within a durable name, across all subjects (stronger than
  per-key order). The `Subject` is not part of the transport subject: a subscription filtering by
  `Subject` consumes all messages and acknowledges those that do not concern it.
- **Ack and retries.** `nil` acknowledges. `ErrPermanent` terminates the message and calls `OnDeadLetter`.
  Any other error is retried with `NakWithDelay(Backoff(attempt))`. On reaching `MaxDeliver` it is terminated
  and `OnDeadLetter` is called. The server's `AckWait` is the subscription's plus 5 seconds, so the
  adapter times the handler out before the server does.
- **Restart.** Consumers are durable: JetStream keeps the position and delivery counters. A
  subscription that returns with the same name continues after the last acknowledged message.
- **Shutdown.** The subscription's `Close` stops the consumer and waits for the running handler. The bus `Close`
  stops the subscriptions and drains the connection (`Drain`). A delivery interrupted by shutdown is returned
  at once and counts as an attempt.

### Limits

- **Bounded deduplication.** The server remembers `ID`s only for `NATS_DUPLICATE_WINDOW` (2 minutes
  by default), not the port's 24 hours. An `ID` repeated after that window is stored again.
- **No dead letter queue.** `OnDeadLetter` is the only signal. The terminated message stays in the stream.
- **Retention.** The stream has no age limit: the limits are the server's
  (`max_file_store` and `max_memory_store` in `deploy/nats/nats-server.conf`). Watch disk usage.
- **Throughput.** A single unacknowledged message per consumer limits the rate. A queue group does not scale
  with more members while the current message is not finished.
- **Per-key order with parallelism.** If parallelism with per-key order were needed, keys would have to be
  spread over several consumers (one partition per consumer). The adapter does not do this today.

### Optional deployment (compose)

`deploy/compose/nats.yml` is an optional overlay: image `nats:2.15.3-alpine`, named volume for JetStream,
256 MB memory limit, healthcheck on `/healthz` of port 8222 and port 4222 only inside the compose
network. The monitoring port is published on `127.0.0.1` (`NATS_MONITOR_PORT`, 8222 by default). Run it
from the repository root, so the relative paths resolve:

```sh
docker compose --project-directory . -f deploy/compose/nats.yml up -d
```

### Running the conformance suite against NATS

The `bustest` suite runs against a real server if `CORELOG_TEST_NATS_URL` is set; without that variable the
tests are skipped with a notice. Each scenario uses its own stream and root subject, and deletes the stream when done.

```sh
docker run -d --name nats-test -p 127.0.0.1:4222:4222 nats:2.15.3-alpine -js
CORELOG_TEST_NATS_URL=nats://127.0.0.1:4222 go test ./internal/platform/eventbus/nats/ -count=1 -p 1 -v
docker rm -f nats-test
```

All 11 `bustest` scenarios pass against NATS. None is skipped.

## Adding an adapter (RabbitMQ, Redis or Valkey)

1. Create the package `internal/platform/eventbus/<driver>` (or `cache/<driver>`) implementing the port.
   Do not import anything from the domain.
2. Write `<driver>_test.go` calling `bustest.Run` (or `cachetest.Run`) with a factory for the adapter.
3. Add the case to the `switch` in `selector.Open` and the allowed value to the validation in `config/eventbus.go`
   or `config/cache.go`.
4. Add the new variables to `.env.example` and to the table in this document.

## Running the conformance suite

```sh
go test ./internal/platform/eventbus/... ./internal/platform/cache/... -count=1 -p 2
```

The `bustest` and `cachetest` scenarios are numbered in the package documentation, so that
another language can reimplement them. The `postgres` tests are skipped without
`CORELOG_TEST_DATABASE_URL`.
