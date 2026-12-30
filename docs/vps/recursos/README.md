# Resources: configuration files

Files ready to copy to the server. They come from the real server (with domains, IPs and user names replaced by example values) and from the reference projects. **They contain no secrets**: sensitive values appear as `<…>` or in `*.example` files.

Before using them: replace `example.com` / `app.example.com` / `api.example.com` with the real domain, `<VPS_IP>` and `<YOUR_PUBLIC_IP>`, and check the container names (`corelog-db`, `anubis-corelog`).

← [Guide index](../README.md)

| Resource | Destination on the server | Document |
|---|---|---|
| `scripts/ufw-setup.sh` | Run once | [03](../03-firewall-ufw.md) |
| `ssh/10-hardening.conf` | `/etc/ssh/sshd_config.d/10-hardening.conf` | [02](../02-usuarios-permisos-y-ssh.md) |
| `ssh/crypto-optional.conf` | `/etc/ssh/sshd_config.d/20-crypto.conf` (optional) | [02](../02-usuarios-permisos-y-ssh.md) |
| `sysctl/99-hardening.conf` | `/etc/sysctl.d/99-hardening.conf` | [04](../04-endurecimiento-del-sistema.md) |
| `docker/daemon.json` | `/etc/docker/daemon.json` | [05](../05-docker.md) |
| `docker/daemon-hardened.json` | `/etc/docker/daemon.json` (variant with `userns-remap`) | [05](../05-docker.md) |
| `nginx-image/Dockerfile` | Build machine: `./build.sh` (tag `nginx-clang:1.31.9-r2`). It is always the current revision | [06](../06-imagen-nginx-clang.md) |
| `nginx-image/CHANGELOG.md` | What changed in each revision, compared with the previous one | [16](../16-mantenimiento-y-versionado-de-la-imagen.md) |
| `nginx-image/build.sh` | Builds, tags, verifies and tests | [06](../06-imagen-nginx-clang.md), [16](../16-mantenimiento-y-versionado-de-la-imagen.md) |
| `nginx-image/smoke-test.sh` | Functional test with 15 checks against a test nginx on high ports | [06](../06-imagen-nginx-clang.md) |
| `nginx-image/check-updates.sh` | Compares the pinned versions with the latest published ones | [16](../16-mantenimiento-y-versionado-de-la-imagen.md) |
| `nginx-image/check-docs.sh` | Fails if the documentation does not match the Dockerfile | [16](../16-mantenimiento-y-versionado-de-la-imagen.md) |
| `nginx-image/repro-clang.sh` | Reproduces the toolchain limitation (Clang without `libgcc-dev`) and its fix | [16](../16-mantenimiento-y-versionado-de-la-imagen.md) |
| `nginx/docker-compose.yml` | `/opt/nginx/docker-compose.yml` (mode A, simple alternative; the server uses mode B) | [07](../07-nginx-configuracion.md) |
| `nginx/nginx.conf` | `/etc/nginx/nginx.conf` (with `user www-data;`) | [07](../07-nginx-configuracion.md) |
| `nginx/conf.d/security-maps.conf` | `/etc/nginx/conf.d/` | [07](../07-nginx-configuracion.md) |
| `nginx/conf.d/anubis-map.conf` | `/etc/nginx/conf.d/` | [09](../09-anubis.md) |
| `nginx/snippets/*.conf` | `/etc/nginx/snippets/` | [07](../07-nginx-configuracion.md), [09](../09-anubis.md) |
| `nginx/sites-enabled/00-default.conf` | `/etc/nginx/sites-enabled/` | [07](../07-nginx-configuracion.md) |
| `nginx/sites-enabled/app.conf` | `/etc/nginx/sites-enabled/<app>.conf` | [07](../07-nginx-configuracion.md) |
| `modsecurity/modsecurity.conf` | `/etc/modsecurity/modsecurity.conf` | [08](../08-waf-modsecurity-crs.md) |
| `anubis/docker-compose.yml` | `/opt/anubis/docker-compose.yml` | [09](../09-anubis.md) |
| `anubis/politica.yaml` | `/opt/anubis/politica.yaml` (mode 644) | [09](../09-anubis.md) |
| `anubis/env.example` | `/opt/anubis/.env` (mode 600, with your key) | [09](../09-anubis.md) |
| `scripts/nginx-container`, `scripts/nginx-wrapper`, `systemd/nginx.service` | `/usr/local/sbin/nginx-container`, `/usr/local/sbin/nginx`, `/etc/systemd/system/nginx.service` (mode B, applied) | [10](../10-nginx-como-servicio-del-host.md) |
| `scripts/upgrade-nginx-image.sh` | Moves a server already in mode B to a new image: baseline of every `server_name`, switch, comparison and automatic rollback (`NEW=nginx-clang:<tag> ./upgrade-nginx-image.sh`) | [16](../16-mantenimiento-y-versionado-de-la-imagen.md) |
| `scripts/migrate-nginx-to-host.sh` | Migrates from Compose to mode B with a baseline and automatic rollback (edit `APP` and `API`) | [10](../10-nginx-como-servicio-del-host.md) |
| `logrotate/nginx-host-variant` | `/etc/logrotate.d/nginx` (reference server variant; the new server uses `nginx-docker`) | [10](../10-nginx-como-servicio-del-host.md) |
| `fail2ban/jail.local` | `/etc/fail2ban/jail.local` | [11](../11-fail2ban.md) |
| `fail2ban/filter.d/nginx-attack.conf`, `nginx-404.conf`, `nginx-geoblock.conf`, `nginx-modsec.conf` | `/etc/fail2ban/filter.d/` | [11](../11-fail2ban.md) |
| `fail2ban/filter.d/*-reference.conf` | Reference from the previous server (not active) | [11](../11-fail2ban.md) |
| `certbot/cloudflare.ini.example` | `/root/.secrets/cloudflare.ini` (mode 600, with your token) | [12](../12-dns-y-certificados-tls.md) |
| `certbot/reload-nginx.sh` | `/etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh` (mode 755; `systemctl reload nginx`) | [12](../12-dns-y-certificados-tls.md) |
| `logrotate/nginx-docker` | `/etc/logrotate.d/nginx-docker` | [07](../07-nginx-configuracion.md) |
| `scripts/backup-vps.sh` | `/usr/local/sbin/backup-vps.sh` (mode 750) | [14](../14-backups-monitoreo-y-alertas.md) |
| `scripts/vps-monitor.sh` | `/usr/local/sbin/vps-monitor.sh` (mode 750) | [14](../14-backups-monitoreo-y-alertas.md) |
| `scripts/vps-monitor.env.example` | `/etc/vps-monitor.env` (mode 600) | [14](../14-backups-monitoreo-y-alertas.md) |
| `cron/vps-ops` | `/etc/cron.d/vps-ops` | [14](../14-backups-monitoreo-y-alertas.md) |

## Resources that are **not** included (and why)

| Resource | Reason |
|---|---|
| `GeoLite2-Country.mmdb` database | MaxMind license: each operator downloads their own with their account |
| OWASP CRS rules | Downloaded from the official release (document 08) |
| Application `.env`, SSH keys, Cloudflare token | Secrets: generated on each server |
| `mime.types` | Standard Nginx file (`/etc/nginx/mime.types` of any installation) |
