# 10 · Nginx as the host's default service

← [09 Anubis](09-anubis.md) · [Index](README.md) · Next: [11 fail2ban](11-fail2ban.md)

**Goal:** for the operating system and for whoever administers it, the container's Nginx **is** the server's Nginx: `systemctl start|stop|reload|status nginx` and `nginx -t`, `nginx -V`, `nginx -s reload` work on the host just as with an installed package, and it starts on its own with the system.

## 1. Two modes

| | A · Compose (simple alternative) | B · `systemd` service + wrapper (**applied**) |
|---|---|---|
| How it starts | `restart: unless-stopped` in Docker | systemd's `nginx.service` unit |
| `systemctl status nginx` | No (use `docker compose ps`) | Yes |
| `nginx -t` on the host | No (`docker compose exec nginx nginx -t`) | Yes (wrapper in `/usr/local/sbin/nginx`) |
| certbot, logrotate and scripts that call `nginx` | Must be adapted | Work unchanged |
| File layout | `/opt/nginx/…` | `/etc/nginx`, `/etc/letsencrypt`, `/var/www`, `/var/log/nginx` (system paths) |
| Verified on | New server (Debian 13), until the migration | Reference server and new server (both Debian 13), in production |

Both servers use **mode B** today: it is what turns the container into "the host's default Nginx". Mode A (a `docker-compose.yml`, document [07](07-nginx-configuracion.md), section 2) is the simplest starting point and is still valid if system integration is not needed; the new server started that way and was migrated with section 3.

## 2. Mode B: the container as a system service

### 2.1 Components

| Repository file | Destination on the server | Role |
|---|---|---|
| [`recursos/scripts/nginx-container`](recursos/scripts/nginx-container) | `/usr/local/sbin/nginx-container` | Launches the container (`run`) or validates the configuration with the image (`test`) |
| [`recursos/scripts/nginx-wrapper`](recursos/scripts/nginx-wrapper) | `/usr/local/sbin/nginx` | Forwards any `nginx …` call to the container |
| [`recursos/systemd/nginx.service`](recursos/systemd/nginx.service) | `/etc/systemd/system/nginx.service` | Unit that replaces the distribution's |
| [`recursos/logrotate/nginx-host-variant`](recursos/logrotate/nginx-host-variant) | `/etc/logrotate.d/nginx` | Rotation with `create 0640 www-data adm` and reopening through `docker exec` |

### 2.2 `nginx-container`

```sh
#!/bin/sh
# run:  starts the container on the host network with the host's configuration, certificates, WAF rules and logs
# test: validates the host configuration with the image, without touching the service
set -eu
IMAGE="${NGINX_IMAGE:-nginx-clang:1.31.9-r2}"
NAME=nginx

MOUNTS="
  -v /etc/nginx:/etc/nginx:ro
  -v /etc/letsencrypt:/etc/letsencrypt:ro
  -v /etc/modsecurity:/etc/modsecurity:ro
  -v /usr/share/modsecurity-crs:/usr/share/modsecurity-crs:ro
  -v /var/www:/var/www:ro
  -v /var/log/nginx:/var/log/nginx
  -v /var/log/modsecurity:/var/log/modsecurity
  -v /var/log/modsec_audit.log:/var/log/modsec_audit.log
  -v /etc/localtime:/etc/localtime:ro
  -v /etc/timezone:/etc/timezone:ro
"

case "${1:-}" in
  run)  docker rm -f "$NAME" >/dev/null 2>&1 || true
        exec docker run --rm --init --name "$NAME" --network host --userns host --pull never $MOUNTS "$IMAGE" ;;
  test) exec docker run --rm --network host --userns host --pull never $MOUNTS "$IMAGE" nginx -t ;;
  *)    echo "usage: $0 run|test" >&2; exit 2 ;;
esac
```

Details:

- `--rm --init`: the container is removed when stopped and an `init` process reaps zombies.
- `--pull never`: starting never depends on the network or a registry; the image must already be loaded.
- `--userns host`: if the daemon uses `userns-remap` ([05](05-docker.md)), it is mandatory for `--network host` and so the master process can read the TLS keys that only `root` can read (the *workers* still drop privileges). Without remapping it has no effect.
- `NGINX_IMAGE` lets you try a new tag without editing the script (`NGINX_IMAGE=nginx-clang:1.31.7 nginx-container test`).

### 2.3 The `nginx` wrapper

```sh
#!/bin/sh
exec docker exec nginx nginx "$@"
```

`/usr/local/sbin` comes **before** `/usr/sbin` in `PATH`, so the host's `nginx -t`, `nginx -T`, `nginx -V` and `nginx -s reload|reopen` reach the container. This is what keeps `certbot` (Nginx plugin, renewal hooks), `logrotate` and any existing script working without changes.

### 2.4 systemd unit

```ini
[Unit]
Description=nginx (nginx-clang container, host network)
After=network-online.target docker.service
Wants=network-online.target
Requires=docker.service

[Service]
Type=simple
ExecStartPre=/usr/local/sbin/nginx-container test
ExecStart=/usr/local/sbin/nginx-container run
ExecReload=/usr/bin/docker exec nginx nginx -t
ExecReload=/usr/bin/docker exec nginx nginx -s reload
ExecStop=/usr/bin/docker stop -t 30 nginx
Restart=always
RestartSec=3
TimeoutStartSec=120
TimeoutStopSec=40

[Install]
WantedBy=multi-user.target
```

| Line | Effect |
|---|---|
| `ExecStartPre=… test` | **Does not start with a broken configuration**: validates before starting |
| Double `ExecReload=` | Reload validates first and only reloads if `nginx -t` passes |
| `ExecStop=docker stop -t 30` | Orderly stop: `SIGQUIT` (the image's `STOPSIGNAL`) lets in-flight connections finish for up to 30 s |
| `Restart=always`, `RestartSec=3` | Comes back on its own after any crash |
| `After=docker.service` | Correct startup order |

> **Consequence of `Requires=docker.service`.** According to the systemd documentation, stopping or restarting `docker.service` also stops or restarts `nginx.service`, even if the daemon has `live-restore`. Updating Docker would cause a short Nginx outage. If that is not acceptable, use `Wants=docker.service` (ordered startup without coupling the stops). It is a design choice that **was not tested** on the reference server.

### 2.5 Installation

```bash
install -m 755 nginx-container /usr/local/sbin/nginx-container
install -m 755 nginx-wrapper   /usr/local/sbin/nginx
install -m 644 nginx.service   /etc/systemd/system/nginx.service
install -m 644 logrotate-nginx /etc/logrotate.d/nginx
systemctl daemon-reload
systemctl enable --now nginx
```

Beforehand: the configuration must be in the host paths (`/etc/nginx`, `/etc/modsecurity`, …) instead of `/opt/nginx`, or edit the `MOUNTS` list in `nginx-container` to point to `/opt/nginx`. Section 3 automates this step.

### 2.6 Displacing the distribution's Nginx

Two servers cannot listen on the same port. If there is an `nginx` from the Debian package:

```bash
systemctl disable --now nginx            # before installing the new unit
apt-get purge -y 'nginx*'                # or apt-mark hold nginx so it does not come back
```

The unit in `/etc/systemd/system/nginx.service` takes precedence over the one in `/lib/systemd/system/`, so it **replaces** the distribution's without deleting it.

## 3. Migrating to this mode (with automatic rollback)

Script: [`recursos/scripts/migrate-nginx-to-host.sh`](recursos/scripts/migrate-nginx-to-host.sh). It is run as `root` **from a file** (not through `stdin`; see [15](15-verificacion-y-auditoria.md)), and first you must edit the `APP` and `API` variables with the real domains. Preconditions: the image is loaded (`docker images nginx-clang`), the current configuration is in `/opt/nginx` and `/etc/nginx` **does not exist**.

What it does, in order:

1. **Baseline.** Measures the current service: HTTP→HTTPS, frontend, `robots.txt`, API without token, SQLi and XSS (WAF), private path (444), unknown SNI, frontend CSP and API HSTS.
2. **Backup** of `/opt/nginx`, logrotate, the certbot hook and the backup script, into `/root/nginx-pre-systemd-<date>/`.
3. **System layout.** Copies `conf.d`, `sites-enabled`, `snippets`, `geoip`, `nginx.conf` and `mime.types` to `/etc/nginx`; creates `/var/www/{acme,default}`; adds `user www-data;` to `nginx.conf`; gives `www-data` ownership of `/var/log/modsecurity` and `/var/log/modsec_audit.log` (the *workers* are no longer `nobody`).
4. **Installs** `nginx-container`, the wrapper and the unit, and reloads systemd.
5. **Preflight.** `nginx-container test` validates the new configuration with the image. If it fails, it **undoes everything** and exits without touching the service.
6. **Switches**: `docker compose down` of the previous service and `systemctl enable --now nginx`. Measures and prints the outage time.
7. **Compares** the same tests with the baseline. If **any differs**, it rolls back automatically: stops and disables the unit, removes the wrapper and brings the previous container back with its configuration. It also checks that the `nginx` on `PATH` is the wrapper, `nginx -t`, `systemctl reload nginx` and that the site still answers after the reload.
8. **Finishes:** updates the paths of the backup script and the certbot hook (`systemctl reload nginx`), and renames `/opt/nginx` to `/opt/nginx.pre-systemd` (kept for rollback, not deleted).

### Verified result on the new server

| Test | Baseline | After |
|---|---|---|
| `http://app` | 301 | 301 |
| frontend (browser) | 307 | 307 |
| `robots.txt` | 200 | 200 |
| API without token | 401 | 401 |
| SQLi / XSS against the API | 403 / 403 | 403 / 403 |
| `/.git/config` (444) | no response | no response |
| unknown SNI | no response | no response |
| frontend CSP / API HSTS | 1 / 1 | 1 / 1 |

- **Measured outage: 1.5 s.** Responses identical to the baseline; `nginx -t` and `systemctl reload nginx` work from the host.
- Master process as `root` and **4 workers as `www-data`** (uid 33).
- Afterwards: the access log and the console log receive every request, `modsec_audit.log` (owned by `www-data`) records blocks, forced log rotation reopens the files, `certbot renew --dry-run` passes with the new hook, the backup includes `/etc/nginx` and the unit, and fail2ban still reads the same logs.

> **Other `nginx` processes in `ps`.** The web application container (`corelog-ui`) is an official nginx image serving static files; its *workers* run as uid 101, which the host shows with the name of whatever account happens to have that uid (`uuidd`). They are **not** the Nginx of this document. Ours: a `root` master with `nginx: master process /usr/sbin/nginx -g daemon off;` and `www-data` workers.

### Manual rollback

```bash
systemctl stop nginx && systemctl disable nginx
docker rm -f nginx
rm -f /etc/systemd/system/nginx.service /usr/local/sbin/nginx /usr/local/sbin/nginx-container && systemctl daemon-reload
mv /opt/nginx.pre-systemd /opt/nginx && (cd /opt/nginx && docker compose up -d)
```

(The previous image is still loaded: see the tag policy in [16](16-mantenimiento-y-versionado-de-la-imagen.md).)

## 4. Daily operation (mode B)

```bash
systemctl status nginx          # state of the container as a service
systemctl reload nginx          # validates and reloads without dropping
systemctl restart nginx         # orderly stop + start
journalctl -u nginx -f          # service output (includes the container console)
nginx -t                        # validates the configuration from the host
nginx -V                        # modules and version of the container's binary
```

Changing image version: build or load the new tag, run `NGINX_IMAGE=nginx-clang:NEW nginx-container test` and, if it passes, edit `IMAGE` in the script (or export `NGINX_IMAGE` in the unit) and `systemctl restart nginx`. The full procedure, with baseline and rollback, is in [16, section 7](16-mantenimiento-y-versionado-de-la-imagen.md#7-deploying-a-new-revision-and-rolling-back).

> **Editing the configuration.** `/etc/nginx` is mounted `:ro` as a **directory** and the unit runs `nginx -t` before reloading, so `sed -i` and editors work with `systemctl reload nginx`. The single-file *bind mount* problem of mode A no longer exists (see [07](07-nginx-configuracion.md)).

## 5. certbot hook

After renewing a certificate Nginx must be reloaded:

```sh
# /etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh   (chmod 755)
#!/bin/sh
systemctl reload nginx
```

This is the hook the server uses (mode B): it validates the configuration and reloads. Mode A would use `docker exec nginx nginx -s reload`. Verified with `certbot renew --dry-run --no-random-sleep-on-renew`. See [12](12-dns-y-certificados-tls.md).

## 6. Verification

| Check | Expected result |
|---|---|
| `systemctl is-active nginx` (mode B) | `active` |
| `systemctl cat nginx \| head -3` | Path `/etc/systemd/system/nginx.service` |
| `command -v nginx` | `/usr/local/sbin/nginx` |
| `nginx -V 2>&1 \| head -2` | `nginx/1.31.x`, `built by clang` |
| `systemctl is-enabled nginx` | `enabled` (starts with the system) |
| Deliberately broken configuration + `systemctl reload nginx` | **Verified:** the reload fails (code 1), the service stays `active` and the site answers with the previous configuration |
| `systemctl restart nginx` | Comes back and answers in ~1-2 s |
| Full server reboot | The service must start on its own. **Not yet tested** on the new server (it is enabled and depends on `docker.service`); do it in a maintenance window |

Continue with [11 · fail2ban](11-fail2ban.md).
