# API gateway and service registry (Traefik)

Guide to CoreLog's **optional** gateway for the VPS: Traefik v3 acts as API gateway and single-node service registry. None of this applies itself: you have to add the package with `-f` on purpose, and the host's nginx is changed by hand, one vhost at a time, with a one-command rollback.

| File | Purpose |
| --- | --- |
| `deploy/compose/gateway.yml` | Traefik, the Docker socket proxy, the `api` and `ui` labels and the sample service (`--profile sample`) |
| `deploy/gateway/traefik.yml` | Static configuration (entry points, providers, access log, metrics) |
| `deploy/gateway/traefik-tracing.yml` | The same plus OTLP traces to the Collector (selected with `GATEWAY_STATIC_CONFIG`) |
| `deploy/gateway/dynamic/` | Reusable middlewares and transports (reloaded automatically); `forward-auth-identity` placeholder |
| `deploy/vps/nginx/` | Templates of the host nginx vhosts and their change procedure |
| `deploy/compose/observability.yml` | Only the Collector and **Jaeger** (traces only) ([observabilidad.md](observabilidad.md)) |

## 1. Architecture

```
Internet
   │  Wildcard DNS (DNS only, without Cloudflare proxy): *.utpdevs.dev and *.corelog.utpdevs.dev -> VPS
   ▼
host nginx :80/:443   TLS (wildcard certificate), GeoIP, ModSecurity/CRS, block-attacks,
   │                  limit_req (api_limit, auth_limit, req_limit_per_ip), Anubis on the web, fail2ban
   │  http://127.0.0.1:18000     (original Host, X-Forwarded-For = a single hop)
   ▼
Traefik v3 (entry point "web" :8000)     routing by Host and path prefix, middlewares, retries, circuit breakers
   │  Docker network corelog_gateway
   ├──► api   (current monolith: /api/v1 on api.corelog... and /api on corelog...)
   ├──► ui    (corelog.utpdevs.dev, remaining paths)
   ├──► issues, identity, ...      services extracted from the monolith, one per path prefix
   └──► <module>.corelog.utpdevs.dev   microfrontends and other modules (labels only)

Operation (only through an SSH tunnel, never over the Internet):
   127.0.0.1:18099  Traefik dashboard, /metrics, /ping        127.0.0.1:16686  Jaeger interface

Telemetry:  Traefik and services ──OTLP/HTTP (traces)──► Collector ──► Jaeger
Docker socket:  Traefik ──(internal network, GET only)──► socket proxy ──► /var/run/docker.sock
```

Design rules:

- **The host's nginx is still the public edge.** It keeps WAF, Anubis, GeoIP, limiters and fail2ban. Traefik never listens on 80 or 443 and is only published on `127.0.0.1` (ports 18000 and 18099). With the gateway, every microservice lives behind it and is published as `api.corelog.utpdevs.dev`.
- **Ports `127.0.0.1:18080` (API) and `127.0.0.1:18081` (UI) of the production compose still exist**: they are nginx's rollback path.
- **Traefik is both the gateway and the registry**: containers register with labels, there is no separate registry to maintain. Consul would be needed with several nodes (section 8).

## 2. How to start it

From `/opt/corelog` (or the repository root), with `--project-directory .`:

```bash
# Gateway alone, next to production
docker compose --project-directory . -f deploy/docker-compose.prod.yml -f deploy/compose/gateway.yml up -d

# With traces to the Collector (observability must be in the same stack)
export GATEWAY_STATIC_CONFIG=traefik-tracing.yml
docker compose --project-directory . -f deploy/docker-compose.prod.yml \
  -f deploy/compose/observability.yml -f deploy/compose/gateway.yml up -d

# Sample service at https://sample.corelog.utpdevs.dev (add --profile sample)
```

Variables (all optional): `GATEWAY_PORT` (18000), `GATEWAY_DASHBOARD_PORT` (18099), `GATEWAY_STATIC_CONFIG` (`traefik.yml` or `traefik-tracing.yml`), `GATEWAY_API_HOST` (`api.corelog.utpdevs.dev`), `GATEWAY_WEB_HOST` (`corelog.utpdevs.dev`), `GATEWAY_SAMPLE_HOST`, `DOCKER_GID` (the server's `docker` group, `getent group docker`, 999 by default: the socket proxy needs it to read the socket without being root).

The services joined to the gateway network (`corelog_gateway`) are `api`, `ui` and the ones you add. The socket proxy network (`corelog_gateway_socket`) is internal (`internal: true`): only Traefik and the proxy share it.

The API's `TRUSTED_PROXIES` must still cover `172.16.0.0/12`: the request now arrives with one more hop (nginx, Traefik) and `X-Forwarded-For` is `client, docker-hop`.

## 3. How a service registers (labels)

A container is only routed if it has **both** labels `traefik.enable=true` and `corelog.gateway=true` (`exposedByDefault=false` and a namespace constraint). Template for a new service (the `sample` block in `deploy/compose/gateway.yml` is the runnable version):

```yaml
  issues:
    image: ghcr.io/utp-devs/corelog-issues:${IMAGE_TAG:-latest}
    networks: [default, gateway]            # gateway: the network Traefik knows
    labels:
      traefik.enable: "true"
      corelog.gateway: "true"
      traefik.docker.network: "corelog_gateway"
      # Service port and health check (if it fails, 503 instead of 502)
      traefik.http.services.issues.loadbalancer.server.port: "8080"
      traefik.http.services.issues.loadbalancer.healthcheck.path: "/ready"
      # Rule: Host and path prefix. Priority = 1000 + prefix length
      traefik.http.routers.issues.rule: "Host(`api.corelog.utpdevs.dev`) && PathPrefix(`/api/v1/issues`)"
      traefik.http.routers.issues.priority: "1019"
      traefik.http.routers.issues.entrypoints: "web"
      traefik.http.routers.issues.middlewares: "rate-limit-api@file,inflight-limit@file,circuit-breaker@file,body-limit@file"
      traefik.http.routers.issues.service: "issues"
```

**Priorities** (the highest wins; explicit numbers so as not to depend on the rule length):

| Priority | What |
| --- | --- |
| 5000 | Event streams (SSE) |
| 1000 + prefix length | Services extracted from the monolith: the longest prefix wins |
| 200 | The monolith's account session routes (`/api/v1/auth`, strict limit) |
| 110 / 100 | Monolith, reads (GET and HEAD, with retry) / everything else |
| 20 / 10 | API host (probes and documentation) / the whole web host |

**Extracting a service from the monolith (strangling)**: bring up the new service with a `PathPrefix(/api/v1/<area>)` rule and priority `1000 + len(prefix)`. From that moment the requests for that prefix go to the new service and the rest stay in the monolith; to go back just stop the new service (or remove `corelog.gateway`) without touching nginx. One prefix is moved at a time.

**Retry only on GET**: a middleware does not filter by method, so `retry` goes only on a router whose rule includes `(Method(`GET`) || Method(`HEAD`))` (see `api-read`). Other methods are never resent.

### Available middlewares (`deploy/gateway/dynamic/middlewares.yml`)

| Name | Effect |
| --- | --- |
| `strip-internal-headers` | Removes identity headers a client could forge (`X-Internal-*`, `X-Forwarded-User`, `X-User-Id`, ...). **It is already on the entry point: it applies to every route** and cannot be forgotten. Traefik does not remove by wildcard: if a service starts trusting a new name, add it to the list |
| `secure-headers` | Same headers as the web image (`nosniff`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, COOP). Do not use it where nginx already adds them (web and browser modules) |
| `rate-limit-api` | 600 requests/min per client and burst 60 (same as nginx's `api_limit`) |
| `rate-limit-auth` | 10 requests/min and burst 5 (same as `auth_limit`) |
| `compress` | zstd, brotli and gzip from 1 KiB; excludes `text/event-stream` |
| `inflight-limit` | 50 simultaneous requests per client (not on SSE: each stream is an open request) |
| `retry` | 2 retries if the connection fails (only on GET/HEAD routers) |
| `circuit-breaker` | Opens with more than 30 % network errors or 5xx: 503 for 30 s and tries again |
| `body-limit` | 25 MB body, 1 MiB in memory (nginx already limits to 20 MB) |
| `cors-corelog` | Origins `https://*.corelog.utpdevs.dev` and `https://corelog.utpdevs.dev`, credentials yes, never `*`. **Not** used on the current API: it already answers CORS with `CORS_ALLOWED_ORIGINS` and two `Access-Control-Allow-Origin` headers make the browser reject the response. For a microfrontend to call the current API, add its origin to `CORS_ALLOWED_ORIGINS` |
| `forward-auth-identity` | **Disabled**: `forward-auth-identity.yml.example` describes the call to the future identity service. Enable it by copying it without `.example` |

### Notification stream (SSE) and timeouts

`GET /api/v1/notifications/stream` (20 s heartbeat) has its own router (priority 5000) and its own `api-stream` service:

- Without `compress`, `retry`, `body-limit`, `inflight-limit` or `circuit-breaker`, and without response buffering (`flushinterval=-1ms`).
- `writeTimeout: 0s` on the entry point: nothing in the gateway cuts a long response. `readTimeout` is 120 s (reading the whole request, not the stream) and `idleTimeout` 180 s (idle connections between nginx and Traefik).
- `stream@file` transport: no maximum time until the response header. The default transport gives 60 s to the other services; `slow@file` gives 300 s to slow ones (reports, exports).
- In nginx the stream's `location` uses `proxy-params-stream.conf`: `proxy_buffering off`, `gzip off` and 1 h reads (only there).

## 4. Module subdomains

Convention: **`<module>.corelog.utpdevs.dev`**, a single label in lowercase, digits and hyphens. With the wildcard DNS records and the wildcard certificate (`utpdevs.dev`, `*.utpdevs.dev`, `*.corelog.utpdevs.dev`) that already exist, **a new module needs neither DNS nor certificate**: just labels with `Host(`<module>.corelog.utpdevs.dev`)`. The nginx wildcard vhost (`10-corelog-modules.conf`) already receives it. `a.b.corelog.utpdevs.dev` (two labels) is not covered by the certificate.

- Reserved names that nginx rejects with 444 even if a router exists: `traefik`, `jaeger`, `grafana`, `prometheus`, `loki`, `otel`, `collector`, `dashboard`, `socket-proxy`, `docker`, `registry`, `consul` (map in `conf.d/corelog-modules.conf`).
- Anubis is optional per module (same file): it is not applied by default, because a challenge breaks module loading and `fetch` calls. Add the name to the map for pages that a person opens.
- Modules serving continuous events must answer `X-Accel-Buffering: no`.

### If the Cloudflare proxy is ever enabled

Today DNS is DNS only (no proxy), and `X-Forwarded-For` is the real IP because nginx is the first hop. With the proxy on, you must change:

1. **Real IP**: nginx would see Cloudflare's IPs. Add `set_real_ip_from` with Cloudflare's published ranges (IPv4 and IPv6, refresh them with cron) and `real_ip_header CF-Connecting-IP;` in `nginx.conf`; GeoIP, `limit_req` and fail2ban then use the restored IP. Close 80 and 443 to any other origin with UFW (only Cloudflare's ranges).
2. **SSE**: Cloudflare cuts a connection without data after about 100 s; the 20 s heartbeat prevents it (keep it under 100 s). Check that the stream is neither compressed nor buffered at the edge.
3. **TLS**: **Full (strict)** mode; the origin's Let's Encrypt certificate is still valid. The two-level wildcard `*.corelog.utpdevs.dev` is not covered by Cloudflare's universal certificate: you would need Advanced Certificate Manager or leave those names as DNS only.
4. Anubis, ModSecurity and the limits stay in nginx; Traefik's limits use `excludedIPs`, so they only count the client IP that nginx left.

## 5. Synchronous and asynchronous services

- **Synchronous** (receive requests from a client or another service): register with labels and go through the gateway.
- **Asynchronous** (consume queues, scheduled jobs, event inbox): **have no router**. They only expose `/health` and `/metrics` on an internal port of the project network; there are no probes or metric scraping in the minimal layer; they do not join `corelog_gateway` and have no Traefik labels. That way there is no way to call them from outside even if a vhost is misconfigured.

## 6. Security

- **Docker socket**: Traefik does not mount it. The `wollomatic/socket-proxy` proxy (list of exact routes: GET of version, ping, events, listing and inspection of containers and networks) runs unprivileged (`65534`), with a read-only file system, without capabilities, on an internal network with no egress, and only accepts connections from the `traefik` container. It is equivalent to Tecnativa `docker-socket-proxy` with `CONTAINERS=1` and `POST=0`, but with exact routes. Verified: `GET /containers/json` and `/version` answer 200; `/images/json`, `/volumes` and `/secrets` return 403; a `POST /containers/create` returns 405; another container on the network gets 403.
- **Dashboard and metrics**: `traefik` entry point (:8099) published only on `127.0.0.1:18099`; no router routes it from the web entry point and there is no public vhost. Inside the Docker network any container of `corelog_default` or `corelog_gateway` could request `traefik:8099` (the dashboard is read-only): do not put untrusted containers there.
- **Identity forgery**: `strip-internal-headers` applies on the entry point and `aliasHeadersStrategy: delete` removes the `X_Internal_User` and `X.Internal.User` variants. Verified: with `X-Internal-User`, `X-Internal-Roles`, `X_Internal_User` and `X-Forwarded-User` in the request, the service only received the legitimate headers.
- **Forwarded headers**: Traefik trusts `X-Forwarded-*` only from `127.0.0.1` and `172.16.0.0/12` (the nginx hop).
- **Containers**: `read_only`, `cap_drop: [ALL]`, `no-new-privileges`, Traefik as `65532`.
- **Access log** in JSON, only errors (400-599), retries and requests over 2 s (nginx already logs everything); `Authorization`, `Cookie` and `Set-Cookie` are redacted.
- **Traces**: 10 % sampling (`sampleRate` in `traefik-tracing.yml`; raise it to 1.0 for a while to debug). Traefik's static configuration does not accept environment variables if the file exists, which is why there are two files: keep their differences limited to the `tracing` block.

### Access to the Traefik dashboard and Jaeger: SSH tunnel only

There is no public vhost, subdomain or router for them. From your machine:

```bash
ssh -N -L 16686:127.0.0.1:16686 -L 18099:127.0.0.1:18099 <vps-ssh-alias>
# Jaeger:   http://localhost:16686
# Traefik:  http://localhost:18099/dashboard/   (metrics at /metrics, health at /ping)
```

The Collector and Jaeger are not published to the Internet: Jaeger's OTLP (4317 and 4318) only exists on the internal `observability` network, and the Collector only on the server's `127.0.0.1:4318`.

## 7. Deployment and rollback

1. **Gateway**: `docker compose ... -f deploy/compose/gateway.yml up -d` (without touching nginx). Check `docker compose ps` (Traefik `healthy`) and `curl -H 'Host: api.corelog.utpdevs.dev' http://127.0.0.1:18000/health`.
2. **Nginx**, one vhost at a time (modules, API, web) with a prior backup, as detailed in `deploy/vps/nginx/README.md`. The order and the one-command rollback are there. **If something fails: restore the copy, `nginx -t && systemctl reload nginx`**; ports 18080 and 18081 are still published, so the old nginx talks directly to the containers again.
3. **Removing the gateway**: `docker compose ... -f deploy/docker-compose.prod.yml up -d --remove-orphans` (without the `gateway.yml` `-f`). The `api` and `ui` services lose the label and the extra network when recreated.

## 8. When Consul would be needed

With a single node, Docker labels are enough: containers register on start and disappear on stop. Consul (or similar) is justified when:

- there are **several nodes** (services no longer share a Docker daemon) and a common catalogue with health checks is needed;
- **services outside Docker** (host processes, virtual machines) or from several providers are needed;
- a **service mesh** appears (mTLS between services, access intentions) or distributed configuration.

Traefik supports it without changing the services: add the `consulCatalog` provider next to the Docker one.

## 9. Measured resources

Isolated test (project `gwtest`, Docker Desktop, traffic from the test battery), with the tracing configuration active:

| Service | Memory | CPU | Limit |
| --- | --- | --- | --- |
| Traefik | 30-36 MiB | 0.1 % | 128 MiB |
| Socket proxy | 7 MiB | 0.1 % | 32 MiB |
| Collector | 70-73 MiB | 0.8 % | 256 MiB |
| Jaeger (Badger) | 13-16 MiB | 0.9 % | 256 MiB |
| Sample service (`whoami`) | 2 MiB | 0 % | 16 MiB |

The complete gateway (Traefik and socket proxy) is around 40 MiB; with Collector and Jaeger, about 130 MiB. Images: `traefik:v3.8.0` 293 MB, `socket-proxy:1.14.0` 20 MB, `jaeger:2.20.0` 162 MB. Jaeger will grow with the trace volume (Badger, 7 days); the 256 MiB limit and `GOMEMLIMIT=200MiB` bound it.

## 10. Pinned versions

`traefik:v3.8.0`, `wollomatic/socket-proxy:1.14.0`, `jaegertracing/jaeger:2.20.0` (2.21 and later remove the v1 API that old Jaeger clients use), `traefik/whoami:v1.12.0`, `otel/opentelemetry-collector-contrib:0.166.0`.

## 11. Validation performed

Real, isolated test (project `gwtest`, own network, ports 18000, 18099, 16686, 14318, 13300 and 19090) with the real `gateway.yml` and `observability.yml` over a test `api` and `ui`:

- `docker compose config -q` passes with production and gateway, with production, gateway and observability, and with each observability file.
- Routing by Host and prefix: `api.corelog...` to `/api/v1/*` goes to the monolith, `/api/v1/issues/*` to the extracted service (the longest prefix wins), `corelog...` with `/api/*` goes to the API and with `/` to the UI, `sample.corelog...` to the sample, an unknown Host gives 404.
- Limiters: with 20 requests in a row to `/api/v1/auth/login`, 5 pass and the other 15 give 429; with 800 concurrent requests to the API, 182 pass and 618 give 429; another client is not affected.
- Circuit breaker: with the API returning 500, after a few seconds it switches to 503 and recovers after the wait window.
- CORS: an origin `https://crm.corelog.utpdevs.dev` and the web one receive `Access-Control-Allow-Origin` with credentials; `https://evil.example.com` and a look-alike origin receive no allowed-origin header.
- Forged headers (`X-Internal-User`, `X-Internal-Roles`, `X_Internal_User`, `X-Forwarded-User`) do not reach the service.
- SSE: 7 events in 6 s with 0 to 3 ms latency through Traefik, on both hosts; a stream stayed alive 135 s (longer than `readTimeout`) and through nginx one event per second arrived.
- Ports 18000, 18099, 16686 and 14318 only listen on `127.0.0.1` (`docker port`, `netstat`; they do not answer on the machine's IPs). The dashboard is not reachable through the web entry point.
- OTLP to the Collector: the test trace and Traefik's appear in Jaeger (`/api/services`, `/api/traces`) and survive a Jaeger restart; (the minimal layer no longer has Prometheus or Grafana; Traefik's metrics are read at the dashboard's `/metrics` through the tunnel).
- nginx: `nginx -t` passes with `nginx:1.31.10-alpine` and self-signed certificates; real nginx in front of Traefik: web, API and module answer 200, an attack URI (`/.env`) and a reserved name are closed (444), the forged header does not arrive and the SSE stream delivers one event per second.

Not verified: real ModSecurity, GeoIP, `brotli` and `headers-more`, real Anubis, the server's real snippets (only the reference in `docs/vps/`), the real wildcard certificate, the behavior with the VPS socket (`docker` group and `DOCKER_GID`; the test used Docker Desktop's root group) and no change was applied to the VPS.
