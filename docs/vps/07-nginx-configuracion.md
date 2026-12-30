# 07 · Nginx configuration

← [06 Nginx image](06-imagen-nginx-clang.md) · [Index](README.md) · Next: [08 WAF](08-waf-modsecurity-crs.md)

**Goal:** leave Nginx (in a container, `nginx-clang` image, host service) serving the applications with TLS, security headers, rate limits, geographic and private path blocking, and **logs both in files and on the console**.

## 1. Layout on the server

System layout (the server's, mode B of [10](10-nginx-como-servicio-del-host.md)):

```
/etc/nginx/
├── nginx.conf                    ← main configuration
├── mime.types
├── conf.d/                       ← included in the http block
│   ├── security-maps.conf        ← private path / scanner detection
│   └── anubis-map.conf           ← paths that skip the challenge
├── snippets/                     ← reusable fragments (include)
│   ├── ssl-params.conf  proxy-params.conf  block-attacks.conf
│   ├── anubis-gate.conf  security-headers-app.conf  security-headers-anubis.conf
├── sites-enabled/                ← one file per application
│   ├── 00-default.conf           ← default server (unknown host)
│   └── app.conf
└── geoip/GeoLite2-Country.mmdb
/var/www/{acme,default}/                   ← ACME challenge and default page
/etc/modsecurity/modsecurity.conf          ← see document 08
/usr/share/modsecurity-crs/                ← OWASP CRS rules
/etc/letsencrypt/                          ← certificates (document 12)
/var/log/nginx/  /var/log/modsecurity/  /var/log/modsec_audit.log
```

Ready-made files in [`recursos/nginx/`](recursos/nginx/). Copy them to `/etc/nginx/` and replace `example.com` with the real domain. (The simpler Compose mode uses `/opt/nginx/` with the same structure; see section 2.)

## 2. The container

The container is started by the `nginx.service` unit through [`nginx-container`](recursos/scripts/nginx-container) ([10](10-nginx-como-servicio-del-host.md)). These are the mounts it defines:

| Mount (host → container) | Mode | Purpose |
|---|---|---|
| `/etc/nginx` → `/etc/nginx` | `ro` | Configuration, maps, snippets, GeoIP database |
| `/etc/letsencrypt` → `/etc/letsencrypt` | `ro` | TLS certificates and keys |
| `/etc/modsecurity` → `/etc/modsecurity` | `ro` | WAF configuration |
| `/usr/share/modsecurity-crs` → same | `ro` | OWASP CRS rules |
| `/var/www` → `/var/www` | `ro` | ACME challenge and default page |
| `/var/log/nginx`, `/var/log/modsecurity`, `/var/log/modsec_audit.log` | read-write | The only things Nginx and ModSecurity need to write |
| `/etc/localtime`, `/etc/timezone` → same | `ro` | The image has no `tzdata` ([06](06-imagen-nginx-clang.md)) |

And the `docker run` options: `--network host` (Nginx sees the client's real IP, without Docker NAT, listens on 80/443 directly and reaches the other containers at `127.0.0.1`), `--rm --init`, `--pull never` and `--userns host`.

Prepare the GeoIP database, directories and log files first:

```bash
mkdir -p /etc/nginx/{conf.d,sites-enabled,snippets,geoip} /var/www/{acme,default} /var/log/nginx /var/log/modsecurity
touch /var/log/modsec_audit.log
curl -fsSL https://raw.githubusercontent.com/nginx/nginx/master/conf/mime.types -o /etc/nginx/mime.types   # the image does not ship it
chown -R www-data:www-data /var/log/modsec_audit.log /var/log/modsecurity ; chmod 750 /var/log/modsecurity ; chmod 640 /var/log/modsec_audit.log
```

### Unprivileged workers (`user www-data`)

`nginx.conf` starts with `user www-data;`: the master process runs as `root` (it needs to read the TLS keys and open the ports) and the **workers as `www-data`** (uid 33, the same as in the image and the Debian host). Verified: `ps -eo user,args | grep 'nginx: worker'` shows `www-data`.

> **Owner of the ModSecurity logs.** The *workers* write the audit log, so `/var/log/modsec_audit.log` and `/var/log/modsecurity` must belong to `www-data`. If they belong to `root`, ModSecurity cannot write and the log stays empty **without any visible error**. (Without the `user` directive, workers would run as `nobody` and the owner would have to be `nobody:nogroup`.) The other logs (`access.log`, `error.log`, `attacks.log`, `geo_blocked.log`) are opened by the master process as `root` and need no change.

### Alternative: Docker Compose (mode A)

If system integration is not needed, a `docker-compose.yml` is simpler ([`recursos/nginx/docker-compose.yml`](recursos/nginx/docker-compose.yml)). It mounts the same, but with the configuration in `/opt/nginx/`:

```yaml
services:
  nginx:
    image: nginx-clang:1.31.9-r2
    container_name: nginx
    network_mode: host
    restart: unless-stopped
    volumes:
      - /opt/nginx/nginx.conf:/etc/nginx/nginx.conf:ro
      - /opt/nginx/mime.types:/etc/nginx/mime.types:ro
      - /opt/nginx/conf.d:/etc/nginx/conf.d:ro
      - /opt/nginx/sites-enabled:/etc/nginx/sites-enabled:ro
      - /opt/nginx/snippets:/etc/nginx/snippets:ro
      - /opt/nginx/www/acme:/var/www/acme:ro
      - /opt/nginx/www/default:/var/www/default:ro
      - /opt/nginx/geoip:/etc/nginx/geoip:ro
      - /etc/modsecurity:/etc/modsecurity:ro
      - /usr/share/modsecurity-crs:/usr/share/modsecurity-crs:ro
      - /var/log/modsecurity:/var/log/modsecurity
      - /var/log/modsec_audit.log:/var/log/modsec_audit.log
      - /etc/letsencrypt:/etc/letsencrypt:ro
      - /var/log/nginx:/var/log/nginx
      - /etc/localtime:/etc/localtime:ro
```

With Compose, `nginx.conf` and `mime.types` are mounted as **single files** and that has a trap (section 8). The server started in this mode and was migrated to mode B.

## 3. `nginx.conf` explained

File: [`recursos/nginx/nginx.conf`](recursos/nginx/nginx.conf).

```nginx
user www-data;                             # unprivileged workers (the master stays root)
worker_processes auto;
pid /run/nginx.pid;
error_log /var/log/nginx/error.log warn;   # errors → file
error_log stderr warn;                     # errors → console (docker logs)

load_module modules/ngx_http_headers_more_filter_module.so;
load_module modules/ngx_http_brotli_filter_module.so;
load_module modules/ngx_http_brotli_static_module.so;
load_module modules/ngx_http_geoip2_module.so;
load_module modules/ngx_http_modsecurity_module.so;
```

Important blocks inside `http { … }`:

| Block | What it does |
|---|---|
| `server_tokens off; more_clear_headers Server;` | Reveals neither the version nor the server |
| `client_*_timeout`, `client_max_body_size 20m`, `large_client_header_buffers` | Client limits against slow connections and huge bodies |
| `limit_req_zone … api_limit / auth_limit / req_limit_per_ip`, `limit_conn_zone` | Rate limit zones (section 6) |
| `modsecurity on; modsecurity_rules_file …` | Enables the WAF for the whole server ([08](08-waf-modsecurity-crs.md)) |
| `geoip2 … map $geoip2_country_code $is_blocked_country` | Flags every request whose country is not allowed |
| `log_format main/blocked_geo` + `access_log` | Logs (section 5) |
| `include conf.d/*.conf; include sites-enabled/*;` | Loads maps and sites |

### Allowed country (GeoIP)

```nginx
map $geoip2_country_code $is_blocked_country {
    default 1;      # any country → blocked
    PE      0;      # Peru → allowed
    ""      0;      # no data (private IP / loopback) → allowed
}
```

Change `PE` to the country or countries you need (one line per country). The `GeoLite2-Country.mmdb` database is MaxMind's (free account, own license); it must be updated periodically. The reference server uses its own service (`geoip-updater`) with a daily timer.

> **Important side effect.** GitHub Actions *runners* are outside the allowed country: deployment verification **cannot** query the public URL. It must be done from inside the server (see [13](13-usuario-de-despliegue-y-cicd.md)).

## 4. Blocking private paths and scanners

Files: [`conf.d/security-maps.conf`](recursos/nginx/conf.d/security-maps.conf) and [`snippets/block-attacks.conf`](recursos/nginx/snippets/block-attacks.conf).

Three `map` blocks classify each request:

- `$attack_uri`: `1` if the path targets something private: `/.env`, `/.git`, `/.aws`, `/.ssh`, `/wp-admin`, `/wp-login.php`, `phpmyadmin`, `/cgi-bin`, `/actuator`, `/etc/passwd`, `../`, `%00`, and `.sql .bak .old .pem .key .log .conf .yml .php .sh …` files.
- `$attack_agent`: `1` if the User-Agent belongs to a known scanner (`sqlmap`, `nikto`, `nmap`, `nuclei`, `wpscan`, `masscan`…).
- `$is_attack`: `1` if either one is.

And two effects:

```nginx
log_format attack '$remote_addr [$time_local] "$request" $status host="$host" ua="$http_user_agent"';
access_log /var/log/nginx/attacks.log attack if=$is_attack;   # feeds fail2ban
```

```nginx
# snippets/block-attacks.conf — included in every server
if ($is_attack) { return 444; }                               # closes without answering
```

`444` is an Nginx-specific code: it closes the connection without sending anything, so the attacker does not even get an error to analyze. The record in `attacks.log` is what fail2ban reads ([11](11-fail2ban.md)) for the permanent ban.

> **Adapt it to each application.** If the application publishes paths such as `/admin` or serves `.yml` files publicly, remove them from the map. The current map deliberately does **not** block `/admin`.

## 5. Logs: files and console

| Log | File | Console (`docker logs nginx`) | Contents |
|---|---|---|---|
| Access | `/var/log/nginx/access.log` | Yes (`access_log /dev/stdout main`) | Every request, with country, host, timings and User-Agent |
| Errors and WAF | `/var/log/nginx/error.log` | Yes (`error_log stderr warn`) | Nginx errors and ModSecurity blocks |
| Attack attempts | `/var/log/nginx/attacks.log` | No | Private paths / scanners (fail2ban input) |
| Country blocks | `/var/log/nginx/geo_blocked.log` | No | `BLOCKED ip=… country=…` |
| WAF audit | `/var/log/modsec_audit.log` + `/var/log/modsecurity/` | No | Detail of every blocked request |

Access format:

```
"$remote_addr [$time_local] \"$request\" $status $body_bytes_sent country=\"$geoip2_country_code\" host=\"$host\" rt=$request_time urt=\"$upstream_response_time\" ua=\"$http_user_agent\""
```

Nginx accepts **several `error_log` and `access_log` directives in the same context**: the first writes to a file and the second to the console. In a container, Docker collects `/dev/stdout` and `stderr`; with `log-opts max-size/max-file` ([05](05-docker.md)) the console stays bounded at 3 × 10 MB.

Verified on the server: the same request appears in `access.log` and in `docker logs nginx`; a WAF block appears in `error.log` and on the console.

```bash
docker logs -f nginx                       # console, live
tail -f /var/log/nginx/access.log          # file
tail -f /var/log/nginx/attacks.log         # attack attempts
```

### Rotation

[`recursos/logrotate/nginx-docker`](recursos/logrotate/nginx-docker) → `/etc/logrotate.d/nginx-docker`:

```
/var/log/nginx/*.log {
    daily
    rotate 14
    compress
    delaycompress
    missingok
    notifempty
    sharedscripts
    postrotate
        docker exec nginx nginx -s reopen >/dev/null 2>&1 || true
    endscript
}

# ModSecurity keeps its own descriptor: truncate instead of reopening
/var/log/modsec_audit.log {
    daily
    rotate 14
    compress
    delaycompress
    missingok
    notifempty
    copytruncate
}
```

`nginx -s reopen` makes Nginx open the files again after they are renamed, but it does **not** reopen the ModSecurity audit log: that one is rotated with `copytruncate`. Always test with a forced rotation:

```bash
logrotate -f /etc/logrotate.d/nginx-docker
ls -la /var/log/nginx
# after a request, access.log must have new lines
```

## 6. Rate limits

```nginx
limit_req_zone $binary_remote_addr zone=api_limit:10m rate=600r/m;        # general API
limit_req_zone $binary_remote_addr zone=auth_limit:10m rate=10r/m;        # sign-in/registration
limit_req_zone $binary_remote_addr zone=req_limit_per_ip:10m rate=50r/s;  # global
limit_conn_zone $binary_remote_addr zone=conn_limit_per_ip:10m;
limit_req zone=req_limit_per_ip burst=100 nodelay;
limit_conn conn_limit_per_ip 100;
```

In the API vhost:

```nginx
limit_req zone=api_limit burst=60 nodelay;
location /api/v1/auth/ {
    limit_req zone=auth_limit burst=5 nodelay;
    limit_req_status 429;
    …
}
```

Verified: 25 sign-in attempts in a row give 401 for the first ones and **429** once the burst is exceeded; fail2ban (jail `nginx-limit-req`) bans whoever insists. Tune `rate` and `burst` to the real load.

## 7. Vhosts

[`recursos/nginx/sites-enabled/app.conf`](recursos/nginx/sites-enabled/app.conf) defines three blocks:

1. **Port 80:** applies the blocks, serves `/.well-known/acme-challenge/` and redirects everything else to HTTPS (301).
2. **Frontend** (`app.example.com`): TLS, country and attack blocking, **Anubis** ([09](09-anubis.md)), CSP and proxy to `127.0.0.1:18081`.
3. **API** (`api.example.com`): TLS, blocking, rate limits (general and sign-in) and proxy to `127.0.0.1:18080`. **Without Anubis**: the browser consumes it with `fetch` and a challenge would break it.

The order inside each `server` matters: first country blocking, then attack blocking, and only then the real work.

### Default server

[`sites-enabled/00-default.conf`](recursos/nginx/sites-enabled/00-default.conf):

```nginx
server {                                   # direct IP or unknown host on port 80
    listen 80 default_server;
    server_name _;
    include /etc/nginx/snippets/block-attacks.conf;
    location /.well-known/acme-challenge/ { root /var/www/acme; }
    location / { return 444; }
}
server {                                   # unknown SNI on 443
    listen 443 ssl default_server;
    server_name _;
    ssl_reject_handshake on;               # cuts the TLS handshake, hands out no certificate
}
```

Without this second block, an HTTPS request to a subdomain without a vhost falls into the **first** `server` listening on 443 (the frontend) and receives its certificate. With `ssl_reject_handshake` the client gets `tlsv1 unrecognized name` and nothing else.

> **How to test it.** `curl https://127.0.0.1/` without a host name **fails on purpose** (there is no SNI). Always test with `--resolve app.example.com:443:127.0.0.1`.

### Security headers

[`snippets/ssl-params.conf`](recursos/nginx/snippets/ssl-params.conf) (every vhost): TLS 1.2/1.3, ECDHE suites with AES-GCM and ChaCha20, HSTS, `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`. It has no `ssl_stapling`: Let's Encrypt retired OCSP and Nginx would only emit warnings.

[`snippets/security-headers-app.conf`](recursos/nginx/snippets/security-headers-app.conf) (frontend only):

```nginx
add_header Content-Security-Policy "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self' https://api.example.com; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'" always;
add_header Permissions-Policy "camera=(), microphone=(), geolocation=(), payment=(), usb=(), interest-cohort=()" always;
add_header Cross-Origin-Opener-Policy "same-origin" always;
```

The CSP is strict because the application loads nothing external: only its own scripts and a connection to its API. **Before applying a CSP to another application**, check which external resources it uses (fonts, analytics, CDN) and widen it accordingly, or the page breaks. Check the built HTML: there must be no inline scripts.

> `add_header` inside a `location` **replaces** (does not add to) the ones from the upper level. That is why the Anubis challenge page has its own snippet with HSTS and its CSP.

`base-uri` must be `'self'`: with `'none'` the browser ignores the SPA's `<base href>` and deep links (for example `/workspace/browse/<id>`) break.

### One copy of each header

Each layer can add its headers: the API (Go), the `ui` container (the application's nginx) and this host nginx. If all add the same ones, the browser receives duplicated or contradictory copies (for example two `Strict-Transport-Security` with different values). The rule is:

- **Each layer hides, with `proxy_hide_header`, the upstream copies of the headers it adds itself.** That way its copy is the only one.
- Inner layers **add no headers to proxied API responses**: the `ui` container only sets them in its static locations, never at server level.
- `Cache-Control`, `Vary`, CORS and SSE behavior (unbuffered, 1 h reads) do not change.

The two hiding snippets are in the snippets directory:

| Snippet | Where it is included | Headers it hides |
| --- | --- | --- |
| `hide-upstream-security-headers.conf` | every proxy `location` of the web vhost (`/` and the notification stream) | `Strict-Transport-Security`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, `Cross-Origin-Opener-Policy`, `Content-Security-Policy` |
| `hide-upstream-tls-headers.conf` | every proxy `location` of the API vhost (`/api/v1/auth/`, the stream and `/`) | `Strict-Transport-Security`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy` |

A `proxy_hide_header` only affects upstream responses; the server's own `add_header` still adds its copy. The module vhost (`10-corelog-modules.conf`) uses the same snippet as the web one.

**Testing the rule** (requires Docker; it touches neither the VPS nor existing containers):

```bash
sh deploy/vps/nginx/test/headers-dedup.sh               # working tree: each header appears once
HDR_REF=HEAD sh deploy/vps/nginx/test/headers-dedup.sh  # original git files: shows the duplicates
```

The script starts three temporary containers (a fake API with the API's headers, a `ui` container with the real template rendered by the image, and the host nginx with the vhosts in `deploy/vps/nginx/`), requests eight paths through the host and exits non-zero if any header appears more than once. The ModSecurity and brotli modules are not tested; Anubis stays active and fails open as in production.

## 8. Applying changes

Mode B (host service, the server's):

```bash
nginx -t                          # validates the configuration from the host (wrapper)
systemctl reload nginx            # validates again and reloads without dropping connections
systemctl restart nginx           # orderly stop + start (~1-2 s outage)
```

The unit runs `nginx -t` **before** reloading: if the configuration is invalid the reload **fails**, the service stays active and the site keeps serving with the previous configuration (verified). `/etc/nginx` is mounted as a **directory**, so `sed -i` and editors work with a plain `reload`.

### Traps of Compose mode (A)

> **The single-file *bind mount* trap.** In mode A, `nginx.conf` and `mime.types` are mounted as **files**. Editors and `sed -i` create a **new** file (another *inode*): the container still sees the previous one and `reload` does not apply the change, without any error. After editing `nginx.conf` you must **recreate** the container: `docker compose up -d --force-recreate`. Directories (`conf.d`, `sites-enabled`, `snippets`) are refreshed by a `reload`. Mode B avoids the problem.

> **`docker compose exec` in scripts.** Inside a script read through `stdin` (for example `ssh host 'bash -s' < script.sh`), `docker compose exec` consumes the rest of the script as its input. Always use `docker compose exec -T … </dev/null`, or run the script from a file on the server.

## 9. Verification

```bash
nginx -t
curl -sk -D - -o /dev/null --resolve app.example.com:443:127.0.0.1 https://app.example.com/robots.txt
```

| Test (from a machine in the allowed country) | Expected |
|---|---|
| `https://app.example.com/` with a browser User-Agent | `307` to the Anubis challenge |
| `https://api.example.com/api/v1/…` without a token | `401` (reaches the API) |
| `https://api.example.com/.git/config` | No response (444) |
| Unknown SNI | `tlsv1 unrecognized name` |
| `http://…` | `301` to HTTPS |
| Frontend headers | `strict-transport-security`, `content-security-policy`, `permissions-policy` |
| `ps -eo user,args \| grep 'nginx: worker'` | `www-data` |
| `docker logs nginx` and `tail /var/log/nginx/access.log` | The same request in both |

Continue with [08 · WAF](08-waf-modsecurity-crs.md).
