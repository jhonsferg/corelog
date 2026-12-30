# 14 · Backups, monitoring and alerts

← [13 Deployment user and CI/CD](13-usuario-de-despliegue-y-cicd.md) · [Index](README.md) · Next: [15 Verification and audit](15-verificacion-y-auditoria.md)

**Goal:** be able to recover the server and the database, and learn about problems **before** a user reports them.

## 1. Backups

Script: [`recursos/scripts/backup-vps.sh`](recursos/scripts/backup-vps.sh) → `/usr/local/sbin/backup-vps.sh` (mode 750).

### What it backs up

| Contents | File | Purpose |
|---|---|---|
| `/etc/nginx`, `/var/www`, the `nginx.service` unit and the `nginx`/`nginx-container` scripts, `/opt/anubis`, `/opt/<app>` | `config-YYYYMMDD-HHMMSS.tgz` | Nginx configuration, `.env`, Anubis policy, compose and the systemd integration |
| `/etc/letsencrypt`, `/etc/modsecurity` | same | TLS certificates and keys, WAF |
| `/etc/ssh/sshd_config.d`, `/etc/fail2ban/jail.local`, `/etc/sysctl.d`, `/etc/docker`, `/etc/ufw`, `/etc/cron.d`, logrotate | same | System configuration |
| `/usr/local/sbin/{backup-vps,vps-monitor}.sh`, `/etc/vps-monitor.env`, `/root/.secrets` | same | The scripts themselves and secrets |
| PostgreSQL database | `corelog-db-YYYYMMDD-HHMMSS.sql.gz` | `pg_dump --clean --if-exists`, only if the `*-db` container exists |

Destination `/var/backups/vps/` with mode **700** and files **600**: they contain secrets and private keys.

### How it runs

[`recursos/cron/vps-ops`](recursos/cron/vps-ops) → `/etc/cron.d/vps-ops`:

```
0 3 * * * root /usr/local/sbin/backup-vps.sh
*/5 * * * * root /usr/local/sbin/vps-monitor.sh
```

Daily at 03:00 (server local time, see [01](01-requisitos-y-primeros-pasos.md)) with **14 days** of retention (`find … -mtime +14 -delete`).

```bash
install -m 750 backup-vps.sh /usr/local/sbin/backup-vps.sh
install -d -m 700 /var/backups/vps
/usr/local/sbin/backup-vps.sh && ls -lh /var/backups/vps
tar -tzf /var/backups/vps/config-*.tgz | grep -E 'opt/<app>/.env|letsencrypt/live|opt/nginx/nginx.conf'
zcat /var/backups/vps/corelog-db-*.sql.gz | grep -c 'CREATE TABLE'
```

> Adapt the script to the application: the database container name (`corelog-db`), the `.env` path and the `DB_USER`/`DB_NAME`/`DB_PASSWORD` variables.

### Restoring

**Database:**

```bash
docker exec -i <db-container> sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"' \
  < <(zcat /var/backups/vps/corelog-db-YYYYMMDD-HHMMSS.sql.gz)
```

**Configuration** (on a new server or after a disaster): extract onto `/` only what is needed, e.g. `tar -xzf config-….tgz -C / etc/nginx etc/letsencrypt`, check permissions (section 6 of [04](04-endurecimiento-del-sistema.md)) and run `docker compose up -d`.

> **A backup that has never been restored is not a backup.** Test the database restore in a separate container (not in production) after the first deployment and then every quarter.

### Off the server (mandatory in production)

These backups are **on the same disk**: they do not protect against losing the server or the disk, or against malicious deletion. Send them elsewhere, **encrypted** (they contain private keys and secrets):

| Tool | Idea |
|---|---|
| `restic` or `borg` | Encrypted, deduplicated copies with retention, to an S3/R2 bucket or an SFTP server |
| `rclone` | Sync `/var/backups/vps` with cloud storage (encrypt first with `age` or `rclone crypt`) |
| Provider storage | VPS snapshots (complementary, not a substitute for logical backups) |

## 2. Monitoring

Script: [`recursos/scripts/vps-monitor.sh`](recursos/scripts/vps-monitor.sh) → `/usr/local/sbin/vps-monitor.sh`. It runs from cron every 5 minutes.

| Check | Threshold / condition |
|---|---|
| Disk `/` | ≥ 85% (`DISK_LIMIT` variable) |
| Available memory | < 10% |
| Containers in `exited`, `restarting`, `dead` or `created` state | Any, **except** `migrate` (one-shot job) |
| Expected containers (`nginx`, `anubis-corelog`) | Must be running |
| Certificate expiry | < 14 days |
| Nginx answers on 443 locally | HTTP response other than `000` |
| Recent backup | A `config-*.tgz` from the last 26 h exists |
| Failed `systemd` units | None |

> Edit in the script the domain of the 443 check (`app.example.com`) and the expected container names.

### Alerts on **state changes**

The script stores the last state in `/var/lib/vps-monitor/last` and only notifies when it **changes**:

- a problem appears → `PROBLEM: <detail>` (priority `user.err`);
- everything is resolved → `RECOVERED: all checks OK`.

It does not repeat the same notice every five minutes (which avoids alert fatigue).

### Alert destinations

1. **Always**: to the journal with the `vps-monitor` tag:
   ```bash
   journalctl -t vps-monitor --no-pager -n 20
   ```
2. **Optional**: a *webhook* compatible with Slack, Discord or Teams. In `/etc/vps-monitor.env` (mode 600, template [`vps-monitor.env.example`](recursos/scripts/vps-monitor.env.example)):
   ```
   ALERT_WEBHOOK_URL=https://hooks.example.com/…
   DISK_LIMIT=85
   ```
   The script POSTs `{"text":"…","content":"…"}`; this covers Slack/Teams (`text`) and Discord (`content`).

### Testing the alerts

```bash
docker stop anubis-corelog
/usr/local/sbin/vps-monitor.sh
journalctl -t vps-monitor -n 2 --no-pager         # PROBLEM: containers down: anubis-corelog …
docker start anubis-corelog && sleep 3
/usr/local/sbin/vps-monitor.sh
journalctl -t vps-monitor -n 1 --no-pager         # RECOVERED: all checks OK
```

Verified on the documented server, including detection of a failed `systemd` unit (the provider's cloud-init) that forced a fix to the parsing of `systemctl --failed`: always use `--plain --no-legend --no-pager`, or the `●` symbol is mistaken for the unit name.

## 3. What this monitoring does **not** cover

| Gap | Recommended complement |
|---|---|
| Server completely down (the script runs *on* the server) | External uptime monitoring (UptimeRobot, Better Stack, Uptime Kuma) on `https://app.example.com` |
| Application latency and errors | Metrics (Prometheus + Grafana) or an APM |
| Intrusion attempts | Review the fail2ban jails ([11](11-fail2ban.md)) and `attacks.log`; alert on each permanent ban |
| System file changes | `aide` or `auditd` ([04](04-endurecimiento-del-sistema.md)) |

## 4. Verification

| Check | Expected result |
|---|---|
| `ls -lh /var/backups/vps` | A recent `config-*.tgz` and `*-db-*.sql.gz`, mode 600 |
| `stat -c '%a %U' /var/backups/vps` | `700 root` |
| `cat /etc/cron.d/vps-ops` | Backup and monitoring scheduled |
| `cat /var/lib/vps-monitor/last` | Empty (no problems) |
| Alert test (above) | `PROBLEM` and then `RECOVERED` |
| Test restore of the database | The expected tables and rows |

Continue with [15 · Verification, audit and lessons learned](15-verificacion-y-auditoria.md).
