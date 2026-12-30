# Host nginx templates for the gateway (Traefik)

Versioned templates for the new vhost layout of the host's nginx (the `nginx` container with ModSecurity/CRS, Anubis, GeoIP and fail2ban described in `docs/vps/`). **They do not apply themselves**: this directory is the desired state; copying it to the server is a manual, reversible step. Full explanation of the architecture: [docs/gateway.md](../../../docs/gateway.md).

| File | Destination on the VPS (`/opt/nginx/...`) | What it does |
| --- | --- | --- |
| `sites-enabled/00-default.conf` | `sites-enabled/00-default.conf` | Unchanged: an unknown domain or direct IP answers 444 and the TLS handshake with unknown SNI is rejected |
| `sites-enabled/20-corelog-api.conf` | `sites-enabled/` | `api.corelog.utpdevs.dev`: TLS, GeoIP, `block-attacks`, `api_limit`, `auth_limit`, unbuffered SSE (1 h); forwards to `127.0.0.1:18000` |
| `sites-enabled/30-corelog-web.conf` | `sites-enabled/` | `corelog.utpdevs.dev`: the same plus the Anubis gate; forwards to Traefik instead of the `ui` container |
| `sites-enabled/10-corelog-modules.conf` | `sites-enabled/` | A single vhost for `<module>.corelog.utpdevs.dev`: TLS, `block-attacks`, `api_limit`, headers, optional Anubis |
| `conf.d/corelog-modules.conf` | `conf.d/` | Maps: reserved names (they return 444) and modules that use Anubis |
| `snippets/anubis-gate-module.conf` | `snippets/` | The same gate as `anubis-gate.conf`, but the decision to skip it depends on the module |
| `snippets/proxy-params-stream.conf` | `snippets/` | `proxy-params.conf` for SSE streams: unbuffered and 1 h reads (nginx does not allow repeating `proxy_read_timeout` in a `location`) |
| `test/run.sh` | (not copied) | Validates with `nginx -t` in a container and, optionally, tests the real chaining against a Traefik |

Everything else is reused as is from the server: `ssl-params.conf`, `block-attacks.conf`, `proxy-params.conf`, `anubis-gate.conf`, `security-headers-app.conf`, `security-headers-anubis.conf`, `conf.d/anubis-map.conf`, `conf.d/security-maps.conf` and the zones in `nginx.conf` (`api_limit`, `auth_limit`, `req_limit_per_ip`, `$connection_upgrade`, `$is_blocked_country`).

## Assumptions you must check on the server

The server's real snippets are not in the repository: `docs/vps/resources/nginx/` contains the reference version with `example.com`, and it is the one used for the tests. Before applying:

1. The wildcard certificate is in `/etc/letsencrypt/live/utpdevs.dev/` (change the two `ssl_certificate*` lines of each vhost if the lineage has another name: `ls /etc/letsencrypt/live/`).
2. The server's snippets are named and behave like those in `docs/vps/resources/nginx/snippets/` (especially `proxy-params.conf` with `proxy_read_timeout 60s` and `Connection $connection_upgrade`, and `security-headers-app.conf` with the real CSP).
3. The real nginx has the `brotli` and `headers-more` modules (the vhosts use `brotli off;`). The standard nginx image does not ship them: `test/run.sh` removes them from a temporary copy.
4. Anubis listens on `127.0.0.1:10020` as in `anubis-gate.conf`.

## Testing without touching anything

From the repository root (on a machine with Docker; the VPS is not needed):

```bash
sh deploy/vps/nginx/test/run.sh                              # only nginx -t with self-signed certificates
TRAEFIK_CONTAINER=<traefik-container> sh deploy/vps/nginx/test/run.sh   # also tests nginx -> Traefik
sh deploy/vps/nginx/test/headers-dedup.sh               # each security header appears only once (starts hdr-*)
```

`headers-dedup.sh` starts three temporary containers (`hdr-api`, `hdr-ui`, `hdr-host`) on their own network, publishes 443 on port 18200 and removes them when done. With `HDR_REF=HEAD` it tests the original files and must fail. Details of the rule in [docs/vps/07-nginx-configuration.md](../../../docs/vps/07-nginx-configuration.md#one-copy-of-each-header).

On the server, with the templates already copied to a test folder (not the active one):

```bash
nginx -t                                        # host wrapper (docs/vps/10)
curl -sk --resolve api.corelog.utpdevs.dev:443:127.0.0.1 https://api.corelog.utpdevs.dev/health
curl -sk --resolve corelog.utpdevs.dev:443:127.0.0.1 -o /dev/null -w '%{http_code}\n' https://corelog.utpdevs.dev/
curl -sk --resolve sample.corelog.utpdevs.dev:443:127.0.0.1 https://sample.corelog.utpdevs.dev/
curl -s -H 'Host: api.corelog.utpdevs.dev' http://127.0.0.1:18000/health      # Traefik directly, without nginx
```

## Deployment order (one vhost at a time)

Never change all three at once. Each step ends with `nginx -t` and a check; if something fails, apply the rollback in the next section.

0. **Backup** (mandatory, it is what makes a one-command rollback possible):
   ```bash
   B=/opt/nginx/backup-$(date +%Y%m%d-%H%M%S)
   mkdir -p "$B" && cp -a /opt/nginx/sites-enabled /opt/nginx/conf.d /opt/nginx/snippets "$B"/
   echo "$B" > /opt/nginx/.last-backup
   ```
1. **Traefik first**: add the gateway with `docker compose ... -f deploy/compose/gateway.yml up -d` and check that `curl -H 'Host: api.corelog.utpdevs.dev' http://127.0.0.1:18000/health` answers and the container is `healthy`. Nginx does not use it yet: nothing changes for users.
2. **Add the new files that clash with nothing**: `conf.d/corelog-modules.conf`, `snippets/anubis-gate-module.conf`, `snippets/proxy-params-stream.conf` and `sites-enabled/10-corelog-modules.conf` (names `<module>.corelog.utpdevs.dev`, which have no vhost today). `nginx -t && systemctl reload nginx`. Test with the sample service (`--profile sample`).
3. **API**: in the old file remove `api.corelog.utpdevs.dev` from the `server_name` of the port 80 block and delete its 443 block; copy `20-corelog-api.conf`. `nginx -t && systemctl reload nginx`. Check sign-in, a read and the notification stream (events arrive every few seconds, 20 s heartbeat). Wait a few minutes and look at Traefik's `docker logs` and `/var/log/nginx/error.log`.
4. **Web**: the same with `corelog.utpdevs.dev` and `30-corelog-web.conf`. Check that the Anubis challenge shows the first time, that the application loads and that calls to `/api` still work on the same origin.
5. Once it has been stable for at least a week, archive the old file (do not delete it from the backup).

If a name appears in the `server_name` of two blocks, nginx warns (`conflicting server name ... ignored`) but does not fail: the warning means you forgot to remove the old block.

## One-command rollback

```bash
B=$(cat /opt/nginx/.last-backup) && rm -rf /opt/nginx/sites-enabled /opt/nginx/conf.d /opt/nginx/snippets \
  && cp -a "$B"/sites-enabled "$B"/conf.d "$B"/snippets /opt/nginx/ && nginx -t && systemctl reload nginx
```

It works because ports `127.0.0.1:18080` (API) and `127.0.0.1:18081` (UI) of the production compose **remain published** with the gateway; the old nginx talks to them directly. If only one vhost is rolled back, restore just that file from the backup and remove the new one. The gateway can stay on: without traffic it consumes nothing relevant.

## What was not tested

- ModSecurity, real GeoIP, `brotli`, `headers-more` and the server's real snippets (only the reference version in `docs/vps/`).
- Real Anubis (the test checked that, if Anubis does not answer, the gate fails open as before).
- The real wildcard certificate and HTTP/3 (the test image uses self-signed certificates).
