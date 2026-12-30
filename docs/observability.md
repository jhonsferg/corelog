# Trace observability and optional edge

This guide describes two **optional** Docker Compose bundles. Neither is applied by itself: you must add them with `-f` on purpose. Current production (the host's nginx with ModSecurity/CRS, Anubis and GeoIP in front of the containers) **does not change**.

| File | Purpose |
| --- | --- |
| `deploy/compose/observability.yml` | Minimal **tracing** layer: OpenTelemetry Collector and Jaeger |
| `deploy/compose/edge.yml` | Caddy v2 as an edge with automatic HTTPS, only for a staging environment or a future migration |
| `deploy/observability/` | Collector (`otel-collector.yml`) and Jaeger (`jaeger.yml`) configuration |
| `deploy/edge/Caddyfile` | Caddy configuration |

Current scope: **traces only**. There are no metrics or centralized logs in the repository. Grafana, Prometheus, Loki and the blackbox probes were removed from production and are not part of any layer. Metrics are checked with `docker stats` (or `deploy/vps/capacity-snapshot.sh`), and each service's logs will be queried later, shipped over OTLP by each service's OpenTelemetry SDK.

## 1. Architecture

```
Go API and services ──OTLP/HTTP :4318──► OpenTelemetry Collector ──OTLP/gRPC──► Jaeger (Badger, 7 days)
Traefik (traefik-tracing.yml) ──OTLP/HTTP :4318──┘                                      │
                                                                  Jaeger UI 127.0.0.1:16686 (SSH tunnel)
```

- **Collector** (`otel/opentelemetry-collector-contrib`, pinned version 0.166.0): receives traces over OTLP/HTTP (4318) and OTLP/gRPC (4317) on the internal network and forwards them to Jaeger. It publishes `127.0.0.1:4318` for host processes. It only has the traces *pipeline*: metrics sent by a service get `404` and are not stored, and there is no log receiver.
- **Jaeger v2** (`jaegertracing/jaeger:2.20.0`, pinned): **Badger** storage in the `jaeger_data` volume with a 7-day expiry. Elasticsearch needs more than 1 GB of memory (too much for the 8 GB VPS) and in-memory mode loses traces on restart. Jaeger's OTLP ports exist only on the internal `observability` network; its UI is published only on `127.0.0.1:16686`. **There is no public vhost**: it is opened through an SSH tunnel (section 3).
- **Network**: the Collector joins the project's `default` network (so `api` and `ui` can reach `otel-collector:4318`) and `observability`; Jaeger is only on `observability`.
- **Ports**: all are published on `127.0.0.1`; nothing is exposed to the Internet.

## 2. Environment variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `OTLP_HTTP_PORT` | No | `4318` | Local port of the OTLP/HTTP receiver (`127.0.0.1`) |
| `JAEGER_UI_PORT` | No | `16686` | Local port of the Jaeger UI (`127.0.0.1`) |
| `CORELOG_DEPLOY_DIR` | No | `./deploy` | Folder containing `observability/` and `edge/`, relative to the project directory |
| `CORELOG_DOMAIN`, `ACME_EMAIL` | Only with `edge.yml` | (none) | Public domain and contact email for certificates |

For the API to send traces, add to its environment (`/opt/corelog/.env` or the service's equivalent variable):

```
TELEMETRY_ENABLED=true
OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318
OTEL_SERVICE_NAME=corelog-core
```

## 3. How to start it (nothing is automatic)

Always run from the repository root (or `/opt/corelog` on the VPS) with `--project-directory .`, so the relative mount paths resolve correctly.

```bash
# Local, next to the development stack
docker compose --project-directory . \
  -f docker-compose.local.yaml -f deploy/compose/observability.yml up -d

# VPS, next to production
docker compose --project-directory . \
  -f deploy/docker-compose.prod.yml -f deploy/compose/observability.yml up -d
```

To stop it without touching the application: `docker compose ... -f deploy/compose/observability.yml stop otel-collector jaeger`. Traces live in the `jaeger_data` volume; `down -v` deletes it.

### Opening Jaeger through an SSH tunnel

There is only one way in: an SSH tunnel. Replace `<vps-ssh-alias>` with the alias from your `~/.ssh/config`:

```bash
ssh -N -L 16686:127.0.0.1:16686 <vps-ssh-alias>
# Jaeger: http://localhost:16686
```

For the Traefik dashboard add `-L 18099:127.0.0.1:18099` (`http://localhost:18099/dashboard/`). The tunnel needs nothing else on the server.

Never change the binding to `0.0.0.0`, and never expose it through nginx. The Collector only listens on the server's `127.0.0.1:4318` and Jaeger only on the internal `observability` network.

## 4. Metrics and logs

- **Metrics**: not collected. To see container consumption use `docker stats` or `deploy/vps/capacity-snapshot.sh`.
- **Logs**: the Collector does not read Docker logs (there is no `filelog` receiver or Docker log driver). Service logs will later be sent over OTLP by each service's OpenTelemetry SDK, without mounting the Docker socket or installing Docker plugins.
- **API metrics**: if the API exports metrics over OTLP, the Collector answers `404` to `/v1/metrics` and the API's exporter logs it as an error. Unless decided otherwise, disable its metrics export in the API.

## 5. Resource consumption (measured)

Measured with `docker stats` in an isolated project (`obs-slim`, only the two layers, without API or UI, about 3 minutes after startup, with no traffic except one test trace):

| Service | Idle memory | Configured limit |
| --- | --- | --- |
| Collector | 37 MiB | 48 MiB |
| Jaeger (Badger) | 10 MiB | 64 MiB |
| **Total** | **~47 MiB** | **112 MiB** |

Jaeger's limit is left at 64 MiB (with `GOMEMLIMIT=48MiB`) because Badger needs headroom when writing traces; real usage will grow with trace volume. The layer fits comfortably on an 8 GB VPS. Watch the disk: Jaeger's retention is 7 days.

## 6. Relationship with the host's nginx (current edge)

The production edge is the host's nginx with ModSecurity/CRS, Anubis and GeoIP (see `docs/vps/`). **It is not replaced.**

`deploy/compose/edge.yml` adds Caddy v2 (automatic HTTPS with Let's Encrypt, HTTP/3, the same security headers as `web/nginx/security-headers.conf` plus HSTS, proxy to `ui` and `api`, SSE route `/api/v1/notifications/stream` with `flush_interval -1` and reads of up to 1 h, health checks, JSON access log without credentials). Use it only on a server where ports 80 and 443 are free: **do not start it on the VPS while the host's nginx is active** (port clash, and no WAF or Anubis).

```bash
export CORELOG_DOMAIN=staging.example.com ACME_EMAIL=ops@example.com
docker compose --project-directory . -f deploy/docker-compose.prod.yml -f deploy/compose/edge.yml up -d
```

Limits you should know: Caddy has no rate limiter of its own (the API already limits sign-in, registration and tokens with `RATE_LIMIT_*`; for an edge limit you must compile Caddy with the `caddy-ratelimit` module), no WAF and nothing equivalent to Anubis. Set the API's `TRUSTED_PROXIES` to the Compose network range.

## 7. Validation performed

Real, isolated test (project `obs-slim`, ports 17300 and 17301, only `observability.yml`):

- `docker compose config -q` passed.
- Both containers healthy: Jaeger `healthy`; the Collector has no healthcheck (its image has no shell).
- Ports published only on `127.0.0.1` (`docker port` and `netstat`); they do not answer from the machine's network IP.
- An OTLP/HTTP trace sent to `127.0.0.1:17300/v1/traces` appears in Jaeger (`/api/traces/<id>`).
- An OTLP metric sent to `/v1/metrics` gets `404` and produces no errors in the Collector log.
- Idle consumption: section 5.
