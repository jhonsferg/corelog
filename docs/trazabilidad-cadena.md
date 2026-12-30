# Distributed tracing of the request chain

This document describes how the W3C trace (`traceparent`) propagates from the first HTTP entry to the API
and PostgreSQL, what configures each hop, how to enable it and how to check a trace. Traces only: no metrics
or logs are sent to the collector in this chain.

## Chain

```
browser -> host nginx (TLS, WAF) -> Traefik (gateway) -> web image nginx (SPA and /api) -> Go API -> PgBouncer -> PostgreSQL
                 |                           |                       |                              |
                 +---------------------------+-----------------------+------------------------------+--> OpenTelemetry Collector -> Jaeger
```

| Hop | Service in the trace | How it is traced | Status |
| --- | --- | --- | --- |
| Host nginx | the host's `otel_service_name` | `ngx_otel_module`, `otel_trace_context propagate` | Configured by another team. Tested with a stand-in `nginx:1.30-alpine-otel` nginx |
| Traefik | `corelog-gateway` | OTLP/HTTP with `tracing` in `deploy/gateway/traefik-tracing.yml` | Verified |
| Web image nginx | `corelog-ui` | `ngx_otel_module` enabled with `OTEL_ENABLED=true` | Verified |
| Go API | `corelog-core` | `TELEMETRY_ENABLED=true` (server span per request) | Verified |
| PgBouncer and PostgreSQL | - | No spans (PgBouncer exports no traces; there is no database instrumentation in this test) | Not covered |

## Configuration per hop

### Host nginx (stand-in in the test)

The host's nginx must load the module in the main context and propagate the context to Traefik:

```nginx
load_module modules/ngx_otel_module.so;   # main context
http {
    otel_exporter { endpoint otel-collector:4317; }
    otel_service_name <host-name>;
    otel_trace on;
    otel_trace_context propagate;          # accepts the incoming traceparent and forwards it on proxy_pass
    server { location / { proxy_pass http://127.0.0.1:18000; } }
}
```

In the test (`deploy/gateway/test/trace-chain.sh`) the stand-in is called `host-nginx-standin` and uses the
official `nginx:1.30-alpine-otel` image.

### Traefik

`deploy/gateway/traefik-tracing.yml` (a variant of `traefik.yml` with the `tracing` block):

- `tracing.serviceName: corelog-gateway`.
- `tracing.sampleRate: 0.1`: applies to requests **without** a sampled `traceparent`. Traefik follows the parent's
  decision: with `sampleRate: 0.1`, 40 of 40 requests with a sampled `traceparent` were traced.
- `tracing.otlp.http.endpoint: http://otel-collector:4318/v1/traces`.
- Each request produces two spans: `GET` (server, attributes `entry_point`, `url.path`,
  `http.response.status_code`, `client.address`) and `ReverseProxy` (client). Traefik's span does **not** include
  the router name as an attribute in v3.8.0. To know which router served a request you must look at the
  configuration or the access log, which in this file only records 400-599, slow requests and retries
  (not checked whether the access log includes the router in that configuration).

### Web image nginx (`web/`)

- Base image: `nginxinc/nginx-unprivileged:1.30-alpine-otel` (variant with `ngx_otel_module.so`).
- `web/nginx/nginx.conf` includes two files generated at startup:
  - `/etc/nginx/otel/main.conf`: `load_module` (only with tracing enabled).
  - `/etc/nginx/otel/http.conf`: `otel_exporter`, `otel_service_name`, `otel_trace on`,
    `otel_trace_context propagate` and `otel_span_attr corelog.component ui`.
- `web/nginx/15-otel.sh` (in `/docker-entrypoint.d/`) writes those files. With `OTEL_ENABLED` other than `true`
  the files are left empty: the module is not loaded and nginx works as without tracing.
- `propagate` makes the previous hop's `traceparent` the parent of the server span and makes `proxy_pass`
  to the API carry the context. The `/api/` paths and the `/api/v1/notifications/stream` stream inherit the
  `http`-level configuration.
- Checked: `nginx -t` passes with the module enabled and disabled.

### Go API

`internal/platform/middleware/telemetry.go` creates a server span per request, uses the incoming `traceparent`
as parent and names the span `METHOD route` (no query string, headers or body). Variables:
`TELEMETRY_ENABLED=true`, `OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318`,
`OTEL_TRACES_SAMPLER_ARG` (sampling ratio for roots; `1` in the test).

## How to enable the chain

| Component | Variable or file | Value |
| --- | --- | --- |
| Host nginx | the `otel_*` block and `load_module` above | load the module and `propagate` |
| Traefik | static file | `GATEWAY_STATIC_CONFIG=traefik-tracing.yml` (with the observability of `deploy/compose/observability.yml`) |
| Web nginx (`web` image) | `OTEL_ENABLED` | `true` (default `false`) |
| Web nginx | `OTEL_EXPORTER_OTLP_ENDPOINT_GRPC` | `otel-collector:4317` (default) |
| Web nginx | `OTEL_SERVICE_NAME` | `corelog-ui` (default) |
| API | `TELEMETRY_ENABLED` | `true` |
| API | `OTEL_EXPORTER_OTLP_ENDPOINT` | `http://otel-collector:4318` |

With everything disabled there is no module loaded in nginx and no export from the API.

## Measured results (test `deploy/gateway/test/trace-chain.sh`)

Environment: Docker Desktop (WSL2) on Windows, project `trace-chain`, database `tchain` created in
`corelog-local-db-1` and dropped at the end. Requests with `Host: corelog.test`.

### Full trace with an incoming `traceparent`

Trace `e76b8fab2e0b2e5d7da651fe186c64be` (the header sent had parent span `73ef492a3d302c82`):

| Hop | Service | Span | Span id | Parent | Start ms | Duration ms | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | host-nginx-standin | `/` (server) | fbf8d90b027ffcdd | 73ef492a3d302c82 (sent) | 0.00 | 3.00 | 200 |
| 2 | corelog-gateway | `GET` (server) | b6a31c7834fea2c9 | fbf8d90b027ffcdd | 0.95 | 2.53 | 200 |
| 3 | corelog-gateway | `ReverseProxy` (client) | edf797dcc578d956 | b6a31c7834fea2c9 | 1.07 | 2.11 | 200 |
| 4 | corelog-ui | `/api/` (server) | 5b33fe09b21146de | edf797dcc578d956 | 1.00 | 1.00 | 200 |
| 5 | corelog-core | `GET /api/v1/meta/countries` (server) | 225009b4513fc624 | 5b33fe09b21146de | 1.71 | 1.05 | 200 |

Key attributes: `http.route` and `http.target` in the API and web nginx; `corelog.component=ui` in the web nginx;
`entry_point=web`, `url.path` and `client.address` in Traefik.

Other verified traces (same five-span chain):

- SPA (`GET /`): stand-in -> Traefik `GET` -> `ReverseProxy` -> `corelog-ui /index.html` (4 spans).
- Without `traceparent`: the first hop starts the trace (parent `-`) and the chain is linked the same way.

### Error paths

| Request | Trace | Status per hop |
| --- | --- | --- |
| `GET /api/v1/no-such-route` | `a981c82ada02ac70362e22669de16b40` | 404 in stand-in, Traefik `GET`, `ReverseProxy`, web nginx `/api/`, API `GET /api/v1/*` |
| `GET /api/v1/notifications/stream` without a token | `2ad32a2e27c7b43b28c80710af3085d5` | 401 in stand-in, Traefik, web nginx and API `GET notifications/stream` |

Finding: the API span of the stream (which ends right away, per `telemetry.go`) has no status attribute in the
trace; the 401 is visible in the three previous hops.

### Latency and memory

- Method: 50 sequential `GET /api/v1/meta/countries` requests through the whole chain, measured with
  `curl %{time_total}`, first with tracing enabled and then disabled (same script, new containers).
- With tracing: mean 5.9 ms, p50 5.9 ms, p95 6.3 ms.
- Without tracing: mean 5.9 ms, p50 5.8 ms, p95 6.3 ms.
- The difference is within Docker Desktop's noise: no measurable latency overhead.
- Idle memory of the `tchain-ui` container (30 s after the requests): 62.6 MiB with the module; 23.4 MiB without.
  The module and its exporter add about 39 MiB in this environment.
- Image size: the `-otel` base weighs 152 MB against 29 MB for the `-slim` base (it includes perl and more
  packages). There is no `-slim` variant with the module. The final web image (`tchain-ui`) weighs 194 MB.

### Traefik sampling

With `sampleRate: 0.1`, 40 of 40 requests with a sampled `traceparent` produced a span in `corelog-gateway`.
Without `traceparent`, Traefik decides sampling with the configured ratio.

## How to verify a trace

1. Run the test: `sh deploy/gateway/test/trace-chain.sh` (requires Docker, `corelog-local-db-1` running and the
   `tchain-ui` image built from `web/`; `CHAIN_MODES=on` for only the traced chain).
2. Or, with the stack running, send a request with `traceparent` and query Jaeger:
   `curl http://127.0.0.1:<port>/api/traces/<trace-id>` (Jaeger UI on `127.0.0.1:16686` through an SSH tunnel in production).
3. Check that the services `host-nginx-standin` (or the host's), `corelog-gateway`, `corelog-ui` and
   `corelog-core` appear with the same `traceId` and that each `parent` matches the previous hop's `spanID`.

## Known limitations

- Traefik's router name is not a span attribute in v3.8.0 (requirement not met).
- PgBouncer and PostgreSQL produce no spans: the trace ends at the API.
- The web nginx always samples (`otel_trace on`); how it treats a `traceparent` with `sampled=0` has not been
  verified.
- An SSE stream span lasts as long as the connection: a real 200 stream has not been tested.
- In the first attempts the collector rejected data with `memory_limiter` (`limit_mib: 40`,
  "data refused due to high memory usage"). It has not reproduced in the last run, but the limit is tight for
  the collector; worth watching on the VPS.
- The real host nginx is configured by another team: its part is not tested here, only the stand-in.
