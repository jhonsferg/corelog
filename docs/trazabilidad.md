# Tracing a request (OpenTelemetry)

← [Observability](observabilidad.md) · [Gateway](gateway.md) · [nginx image](vps/06-imagen-nginx-clang.md)

**Goal:** a request coming from the Internet can be followed end to end in Jaeger, from the first layer (the host's nginx) to the API, with a shared trace identifier (`traceparent`, W3C Trace Context).

Scope: **traces only**. There are no metrics or logs along this path.

## 1. Path

```
browser ──HTTPS──► host nginx ──► Traefik (127.0.0.1:18000) ──► UI nginx (container) ──► API
                     │  ngx_otel_module   │  traces already on       │                       │
                     │  (nginx-clang r3)  │  (gateway, 10% sampling) │                       │
                     └────────── OTLP/gRPC 127.0.0.1:4317 ──► collector ──► Jaeger
```

| Layer | What it adds to the trace | Status |
|---|---|---|
| Browser | Nothing (it sends no traces). It may send its own `traceparent` | Not instrumented |
| **Host nginx** (image `nginx-clang:1.31.9-r3`) | Creates the **entry span** of each request (name `METHOD /path`, status code, host, request identifier). Extracts an incoming `traceparent` or creates a new trace, and **injects** `traceparent` into the upstream request with the nginx span as parent | **Verified** in an isolated test |
| Traefik (gateway) | Its own routing span; already exports to Jaeger with 10% sampling (`deploy/gateway/traefik-tracing.yml`) | Configured in the repository; not verified inside this chain |
| UI nginx (container) | No tracing module in the repository | Only propagates headers if configured |
| API | Depends on each service's SDK | Not verified in this chain |

What makes the chain a single trace is the **propagation header**: every layer that reads and forwards `traceparent` keeps the same trace identifier. If a layer does not forward it, the trace is cut there and shows up as a new one.

## 2. Propagation header

`traceparent` has four fields separated by hyphens:

```
traceparent: 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01
             │  │                                │                │
             │  trace identifier (16 bytes)      │                flag: 01 = sampled
             version                           parent span identifier (8 bytes)
```

With `otel_trace_context propagate` (in [`snippets/otel.conf`](../deploy/vps/nginx/snippets/otel.conf)):

- **Incoming with `traceparent`:** nginx keeps the trace identifier, takes the incoming span as parent and creates its own span.
- **Incoming without `traceparent`:** nginx generates a new trace.
- **Outgoing to the upstream:** the request carries `traceparent` with the same trace identifier and, as parent identifier, the **nginx span**.

Measured in the isolated test (see [section 5](#5-isolated-end-to-end-test)): with the incoming `traceparent` `…4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01`, the upstream received `…4bf92f3577b34da6a3ce929d0e0e4736-0a809a645eb55f09-01`. Span `0a809a645eb55f09` appears in Jaeger as the nginx span with parent `00f067aa0ba902b7`. Without an incoming header, the upstream received a new trace whose nginx span is the exact parent of the header sent.

## 3. Reading a trace in Jaeger (SSH tunnel)

Jaeger is not published on the Internet: its UI only listens on the server's `127.0.0.1:16686`. From your workstation:

```bash
ssh -N -L 16686:127.0.0.1:16686 <vps-ssh-alias>
```

And in the browser: `http://localhost:16686`.

1. In **Search**, choose the service **`corelog-nginx`** (the `otel_service_name` in the snippet).
2. Each row is an incoming request. The span name is `METHOD /path` (for example `GET /api/v1/projects`).
3. Open a trace: the nginx span has these attributes (those configured in the snippet):

| Attribute | Contents |
|---|---|
| `http.method`, `http.target`, `http.route` | Method, path with parameters and path without query |
| `http.status_code` | nginx response code |
| `http.host` | `Host` header |
| `request.id` | nginx request identifier (`$request_id`); used to match it with the access log |
| `net.sock.peer.addr`, `http.user_agent`, … | Module default attributes |

Also through the API (the same interface, without a browser): `http://127.0.0.1:16686/api/traces?service=corelog-nginx` through the tunnel.

To join the layers: copy the trace identifier from Jaeger and search for it in the Traefik and API logs; they all use the same identifier while the chain is unbroken.

## 4. Sampling

The sampling decision is in `snippets/otel.conf`:

```nginx
split_clients "$request_id" $otel_ratio {
    100%    on;     # <- change 100% to 10% to sample one request in ten
    *       off;
}
```

With the current value (**100%**) every request is exported. Lowering the percentage is **one line**: the sites do not need touching, because the `otel_trace` directive is in the `http` block and every `server` inherits it.

Exemptions (no trace, in `map $uri $otel_skip`): Anubis internal subrequests (`/_anubis_check`), `/.within.website/` paths, health probes (`/health`, `/healthz`, `/ready`, `/livez`, `/readyz`) and static files (images, CSS, JS, fonts).

If a request arrives with `traceparent` without the sampled flag, the module **propagates** the trace to the upstream but exports no span of its own. This has not been tested with an unsampled `traceparent` (see [section 7](#7-what-is-not-verified)).

## 5. Isolated end-to-end test

Test environment (not production): its own network, collector and Jaeger with the repository's images and configurations (`otel/opentelemetry-collector-contrib:0.166.0`, `jaegertracing/jaeger:2.20.0`), an echo server that returns the headers it receives, and nginx `nginx-clang:1.31.9-r3` with the real snippet.

| Case | Result |
|---|---|
| Request without `traceparent` | The upstream receives a new trace and a parent equal to the nginx span in Jaeger |
| Request with sampled `traceparent` | Same trace identifier as the input; parent = nginx span; the span appears in Jaeger with its attributes |
| Path with `auth_request` | A single trace per client request: **subrequests create no spans**. The main request (and its parent) are the same as in the previous case |
| `/health` | No trace (exempt) |

## 6. Measured overhead

Method: load of 50,000 requests per variant, 32 keep-alive connections, from a container on the same machine (`golang`, custom generator). The route is `return 200` in nginx (no upstream), so it only measures the cost of nginx and the module. Three rounds per variant, interleaved.

| Variant | Requests/s (mean, range) | p99 (mean) | Idle RSS (master + worker) |
|---|---|---|---|
| Without module | 22,262 (20,833–24,774) | 6.2 ms | 9.8 MB |
| Module loaded, `otel_trace off` | 25,769 (23,206–28,473) | 5.3 ms | 21.4 MB |
| Module loaded, `otel_trace on` (100%) | 24,345 (22,197–25,696) | 5.2 ms | 21.3 MB |

Reading: on this machine the difference between variants is **within the noise** (±10% between rounds). The fixed cost that does show is memory: about **11.6 MB** for the module (gRPC and the OpenTelemetry SDK in the master and worker processes). The case with a real upstream, or with low sampling, was not measured.

## 7. What is not verified

- **ModSecurity** with real rules: no WAF with CRS was run in the trace test.
- **Real Anubis**: the `auth_request` behavior was checked with a test upstream, not with Anubis.
- **Full chain** (host nginx → Traefik → UI → API): the security headers test (`deploy/vps/nginx/test/headers-dedup.sh`) never answered on Docker Desktop for Windows, with or without the new image (the failure is identical with `1.31.9-r2`, due to the host network mode on that platform).
- **Incoming unsampled trace** (`traceparent` with flag `00`): not tested.
- **TLS and worker checks** of the image's functional test (HTTP/2 and `www-data`): cannot run with Git Bash's `curl` and `ps` on Windows.
- **Mixed sampling** with Traefik: if nginx and Traefik sample differently, the trace may reach Jaeger incomplete. Not measured.

## 8. Deployment on the server

1. Load the `nginx-clang:1.31.9-r3` image (see [06](vps/06-imagen-nginx-clang.md), section 8) and check `nginx -V`.
2. In `nginx.conf`, **before** the `http` block: `load_module modules/ngx_otel_module.so;`.
3. Inside the `http` block: `include /etc/nginx/snippets/otel.conf;`. The vhosts do not change: they inherit tracing.
4. Start the collector with port `127.0.0.1:4317` published (`deploy/compose/observability.yml`, `OTLP_GRPC_PORT`); the host's nginx exports to that address.
5. Validate with `nginx -t` and deploy with the procedure in [16](vps/16-mantenimiento-y-versionado-de-la-imagen.md). If the collector goes down, nginx keeps serving: traces are discarded.

The image review and its deployment procedure are in [06](vps/06-imagen-nginx-clang.md) (section 12) and [16](vps/16-mantenimiento-y-versionado-de-la-imagen.md) (section 9).
