# 09 · Anubis (anti-bot challenge)

← [08 WAF](08-waf-modsecurity-crs.md) · [Index](README.md) · Next: [10 Nginx as a host service](10-nginx-como-servicio-del-host.md)

**Goal:** real browsers solve a small proof-of-work challenge before seeing the frontend, and scrapers, AI bots and automated tools are kept out.

[Anubis](https://github.com/TecharoHQ/anubis) is a standalone service that Nginx consults with `auth_request` before serving each page.

## 1. "Anubis inside" the Nginx image?

No: Anubis runs in **its own container** and Nginx queries it on `127.0.0.1`. It is a deliberate decision, not a limitation:

| Alternative | Problem |
|---|---|
| Putting Anubis in the Nginx image | Two processes in one container (needs a supervisor, which the minimal image lacks), coupled updates and more surface |
| Separate container (this guide) | One responsibility per container; updated and restarted independently; if Anubis goes down, Nginx carries on (see "Fail open") |

Both services form **a single stack**: they are brought up on the same server, share the `host`/loopback network and are watched together by monitoring ([14](14-backups-monitoreo-y-alertas.md)). They are kept as two Compose projects (`/opt/nginx` and `/opt/anubis`); merging them into a single `docker-compose.yml` is possible but **was not tested**.

## 2. Flow

```
Browser ─► Nginx ──auth_request──► Anubis (127.0.0.1:10020)
                │                         │
                │   204 = has a valid cookie ──► continues to the frontend
                │   401 = no cookie ──► 307 to /.within.website/?redir=… (challenge page)
                ▼
            Frontend (127.0.0.1:18081)
```

1. Every request to the frontend triggers an internal subrequest to Anubis (`/_anubis_check`).
2. If the visitor has already solved the challenge, Anubis answers 204 and Nginx serves the page.
3. Otherwise it answers 401 and Nginx redirects to the challenge page. Once solved, Anubis issues a signed cookie (7 days) and sends the visitor back to the original URL.

## 3. Container

Files: [`recursos/anubis/docker-compose.yml`](recursos/anubis/docker-compose.yml), [`politica.yaml`](recursos/anubis/politica.yaml), [`env.example`](recursos/anubis/env.example).

```yaml
services:
  anubis:
    image: ghcr.io/techarohq/anubis:latest
    container_name: anubis-corelog
    restart: unless-stopped
    env_file: .env
    environment:
      BIND: ":8923"
      TARGET: " "                    # empty: auth_request mode only, no proxying
      DIFFICULTY: "4"
      COOKIE_SECURE: "true"
      COOKIE_SAME_SITE: Lax
      COOKIE_EXPIRATION_TIME: 168h
      COOKIE_PARTITIONED: "false"
      REDIRECT_DOMAINS: "app.example.com,example.com"
      POLICY_FNAME: /etc/anubis/politica.yaml
      SLOG_LEVEL: INFO
    volumes:
      - ./politica.yaml:/etc/anubis/politica.yaml:ro
    ports:
      - "127.0.0.1:10020:8923"      # loopback only
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
```

Container hardening: read-only file system, no Linux capabilities, no privilege escalation and a loopback-only port.

### Variables

| Variable | Meaning |
|---|---|
| `ED25519_PRIVATE_KEY_HEX` | Key that signs the cookies. **Required and secret**: `openssl rand -hex 32` in `/opt/anubis/.env` (`chmod 600`). If it changes, every visitor sees the challenge again |
| `DIFFICULTY` | Leading hexadecimal zeros required of the proof-of-work hash. 4 is fast on a modern browser; raising it punishes bots more, but slow phones too |
| `COOKIE_SECURE` / `COOKIE_SAME_SITE` | HTTPS only, `Lax` |
| `COOKIE_EXPIRATION_TIME` | Cookie validity after solving |
| `REDIRECT_DOMAINS` | Domains Anubis may send the visitor back to (prevents open redirects) |
| `TARGET: " "` | `auth_request` mode: validation only; Nginx does the proxying |

```bash
mkdir -p /opt/anubis && cd /opt/anubis
printf 'ED25519_PRIVATE_KEY_HEX=%s\n' "$(openssl rand -hex 32)" > .env
chmod 600 .env
chmod 644 politica.yaml docker-compose.yml        # the unprivileged container must be able to read the policy
docker compose up -d
```

> **`umask` and an unreadable policy.** If `.env` was created in the same session with `umask 077`, `politica.yaml` may have ended up as `600` and the container (unprivileged user, `read_only`, without `CAP_DAC_OVERRIDE`) enters a restart loop with `permission denied` when reading it. Fix: `chmod 644 politica.yaml`.

## 4. Policy

[`politica.yaml`](recursos/anubis/politica.yaml): evaluated in order, the first matching rule wins.

| Rule | Action |
|---|---|
| Empty User-Agent | `DENY` (403) |
| AI scrapers (`GPTBot`, `ClaudeBot`, `CCBot`, `PerplexityBot`, `Bytespider`, …) | `DENY` |
| Scanners and tools (`sqlmap`, `nikto`, `nmap`, `masscan`, `python-requests`, `playwright`, …) | `DENY` |
| Everything else | `CHALLENGE` (difficulty 4, `fast` algorithm) |

To allow a legitimate bot (a monitor, a search engine), add an entry with `action: ALLOW` and its User-Agent **before** the general rule. Note that a User-Agent is easy to forge; Anubis stops lazy bots, not determined attackers (that is what the WAF and fail2ban are for).

## 5. Integration with Nginx

### Exclusion map

[`conf.d/anubis-map.conf`](recursos/nginx/conf.d/anubis-map.conf): paths that do **not** go through the challenge (needed so other systems work):

```nginx
map "$host|$request_uri" $anubis_skip {
    default 0;
    "~^[^|]+\|.*(\.\.|%2[eE]|%5[cC]|//)" 0;        # paths with traversal tricks: never skipped
    "~^[^|]+\|/(\.well-known/|favicon\.ico($|\?)|robots\.txt($|\?))" 1;
}
```

### Gate (`anubis-gate.conf`)

[`snippets/anubis-gate.conf`](recursos/nginx/snippets/anubis-gate.conf), included in the frontend's `server` block:

```nginx
auth_request /_anubis_check;
error_page 401 = @anubis_challenge;

location = /_anubis_check {
    internal;
    if ($anubis_skip) { return 204; }
    proxy_pass http://127.0.0.1:10020/.within.website/x/cmd/anubis/api/check;
    proxy_pass_request_body off;
    proxy_set_header Content-Length "";
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    …
    proxy_connect_timeout 2s;
    proxy_read_timeout 5s;
    proxy_intercept_errors on;
    error_page 500 502 503 504 = @anubis_abierto;      # fail open
}
location @anubis_abierto { return 204; }

location ^~ /.within.website/ {                          # the challenge page and its assets
    auth_request off;
    proxy_pass http://127.0.0.1:10020;
    …
    include /etc/nginx/snippets/security-headers-anubis.conf;
}
location @anubis_challenge {
    add_header Cache-Control "no-store" always;
    return 307 /.within.website/?redir=$scheme://$host$request_uri;
}
```

### Design decisions

- **Fail open (`@anubis_abierto`).** If Anubis does not answer (5xx, down), Nginx lets the request through instead of taking the site offline. It is a choice of **availability over protection**; if you prefer the opposite, remove that line and the site will return an error while Anubis is down. Monitoring ([14](14-backups-monitoreo-y-alertas.md)) alerts that the `anubis-corelog` container stopped.
- **Frontend only.** The browser consumes the API with `fetch`/XHR: it cannot solve a challenge, and the Anubis cookie for the frontend domain is not sent to the API domain. The API is protected with the WAF, rate limits, CORS and fail2ban ([07](07-nginx-configuracion.md)).
- **Its own CSP on the challenge page.** It needs inline scripts and *workers* (`worker-src blob:`) to compute the hash; the frontend's strict CSP would break it. [`security-headers-anubis.conf`](recursos/nginx/snippets/security-headers-anubis.conf) repeats HSTS and defines that CSP (the `add_header` directives of a `location` replace the inherited ones).
- **307 redirect**, not 302: it preserves the HTTP method.

## 6. Testing

From a machine in the allowed country:

```bash
UA="Mozilla/5.0 (Windows NT 10.0) Chrome/120 Safari/537.36"
curl -s -o /dev/null -A "$UA" -w "%{http_code} -> %{redirect_url}\n" https://app.example.com/
# 307 -> https://app.example.com/.within.website/?redir=https://app.example.com/
curl -s -o /dev/null -A "sqlmap/1.7" -w "%{http_code}\n" https://app.example.com/      # 403 (policy)
curl -s -o /dev/null -A "" -w "%{http_code}\n" https://app.example.com/                # 403 (no UA)
curl -s -o /dev/null -A "$UA" -w "%{http_code}\n" "https://app.example.com/.within.website/?redir=https://app.example.com/"   # 200 (challenge)
curl -s -o /dev/null -A "$UA" -w "%{http_code}\n" https://app.example.com/robots.txt   # 200 (excluded)
```

> **The challenge cannot be completed with `curl`** (it requires running JavaScript). The final test is to open the site in a real browser, solve it and check that the page loads and sign-in works. That check **must be done by hand** after every policy or CSP change.

## 7. Operations

```bash
docker logs --tail 50 anubis-corelog
docker compose -f /opt/anubis/docker-compose.yml pull && docker compose -f /opt/anubis/docker-compose.yml up -d
```

- The image uses `latest`: pin a specific version if you want full control over when behavior changes.
- The store is `memory` (state in RAM, lost on restart). Cookies already issued depend on the key in `.env`, which persists.
- Test the site with a real browser after every update.

## 8. Verification

| Check | Expected result |
|---|---|
| `docker ps --filter name=anubis` | `Up` |
| Browser without cookie → frontend | Challenge and then the application |
| `curl` with a browser UA | `307` to the challenge |
| `curl -A sqlmap` / no UA | `403` |
| `curl /robots.txt` | `200` |
| `docker stop anubis-corelog` and repeat | The site still answers (fail open) and monitoring alerts |

Continue with [10 · Nginx as the host's default service](10-nginx-como-servicio-del-host.md).
