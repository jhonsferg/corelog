# 15 · Verification, audit and lessons learned

← [14 Backups and monitoring](14-backups-monitoreo-y-alertas.md) · [Index](README.md)

**Goal:** check in one pass that the server really is hardened, know what to review and how often, and not repeat the mistakes that already cost time.

## 1. Final checklist

Run from the server (`root`) and from an external machine. Each row refers to the document where it is configured.

### Access and users ([02](02-usuarios-permisos-y-ssh.md))

| Check | Expected |
|---|---|
| `sshd -T \| grep -E '^(passwordauthentication\|authenticationmethods\|permitrootlogin\|allowusers)'` | `no`, `publickey`, `without-password`, allow list |
| `ssh -o PubkeyAuthentication=no -o PreferredAuthentications=password user@IP` | `Permission denied (publickey)` |
| `getent group sudo` | Empty |
| `getent group docker` | Only the CI account |
| `sudo -l -U <person>` | `not allowed to run sudo` |
| `awk -F: '$3>=1000 && $3<65000 {print $1}' /etc/passwd` | Only known accounts |
| `cat /root/.ssh/authorized_keys` | Only your key |
| `passwd -S <user>` | `L` (locked) |

### Network and firewall ([03](03-firewall-ufw.md))

| Check | Expected |
|---|---|
| `ufw status verbose` | `active`, `deny (incoming)`, only 22/80/443 |
| `ss -tlnpH` | Public: 22, 80, 443; the rest on `127.0.0.1` |
| `nmap -Pn -p- <IP>` (from outside) | 22, 80, 443 |

### System ([04](04-endurecimiento-del-sistema.md), [05](05-docker.md))

| Check | Expected |
|---|---|
| `sysctl net.ipv4.conf.all.rp_filter kernel.kptr_restrict` | `1`, `2` |
| `systemctl is-active unattended-upgrades logrotate.timer fail2ban docker` | All `active` |
| `systemctl --failed` | None |
| `apt-cache policy docker.io \| grep Candidate` | `(none)` |
| `docker info --format '{{.LiveRestoreEnabled}}'` | `true` |

### Nginx, WAF and Anubis ([06](06-imagen-nginx-clang.md)–[09](09-anubis.md))

| Check | Expected |
|---|---|
| `nginx -V 2>&1 \| head -2` | `nginx/1.31.x`, `built by clang` |
| `docker image inspect nginx-clang:<tag> --format '{{json .Config.Labels}}'` | Revision and versions consistent with document 06 |
| `ps -eo user,args \| grep 'nginx: worker'` | Workers as `www-data` (master `root`) |
| `systemctl is-active nginx` and `command -v nginx` | `active`, `/usr/local/sbin/nginx` |
| `./check-docs.sh` (in `recursos/nginx-image`) | No `OUT OF DATE`: the documentation matches the Dockerfile |
| `docker logs nginx 2>&1 \| grep "rules loaded"` | `0/845/0` (or the total of the CRS version) |
| `docker logs --tail 5 nginx` and `tail -3 /var/log/nginx/access.log` | The same request in both |
| `ls -l /var/log/nginx /var/log/modsec_audit.log` | Files present; ModSecurity's owned by `www-data` |
| `logrotate -d /etc/logrotate.d/nginx-docker` | Considers the 5 logs, without errors |
| `docker ps --filter name=anubis` | `Up` |

### TLS and DNS ([12](12-dns-y-certificados-tls.md))

| Check | Expected |
|---|---|
| `certbot certificates` | One certificate with the 3 names, > 14 days |
| `certbot renew --dry-run --no-random-sleep-on-renew` | Success |
| `openssl s_client … -servername unknown.example.com` | `unrecognized name` |

### Response ([11](11-fail2ban.md)), backup and monitoring ([14](14-backups-monitoreo-y-alertas.md))

| Check | Expected |
|---|---|
| `fail2ban-client status` | 7 jails |
| `fail2ban-client get nginx-attack bantime` | `-1` |
| `ls -lh /var/backups/vps` | Backup from the last 24 h |
| `cat /var/lib/vps-monitor/last` | Empty |

## 2. Attack test matrix

From a machine **in the allowed country** and **outside `ignoreip`** (afterwards lift each ban with `fail2ban-client unban <IP>`):

| Test | Expected | Layer that acts |
|---|---|---|
| `curl https://app.example.com/` (browser UA) | 307 → challenge | Anubis |
| `curl -A sqlmap https://app.example.com/` | 403 | Anubis (policy) |
| `curl -A "" https://app.example.com/` | 403 | Anubis (no UA) |
| `curl "https://api.example.com/?id=1' OR 1=1--"` | 403 | ModSecurity |
| `curl "https://api.example.com/?q=<script>alert(1)</script>"` | 403 | ModSecurity |
| `curl https://api.example.com/.git/config` (×3) | No response, then IP banned | `block-attacks` + fail2ban |
| `curl -A sqlmap https://api.example.com/api/v1/…` | No response | `block-attacks` (User-Agent) |
| 25 × `POST /api/v1/auth/login` in a row | 401 then 429, then ban | `limit_req` + fail2ban |
| 18 × `GET /nonexistent-path-N` | 404 then ban | `nginx-404` |
| Request from a disallowed country | No response | GeoIP |
| TLS to a host without a vhost | `unrecognized name` | `ssl_reject_handshake` |
| `ssh` with a password | `Permission denied (publickey)` | `sshd` |
| `curl` of a protected endpoint without a token | 401 | Application |

After the matrix: `fail2ban-client unban <TEST_IP>` and `ufw status | grep -c <TEST_IP>` → `0`.

## 3. Periodic maintenance

| Frequency | Task |
|---|---|
| Daily (automatic) | Backup at 03:00, monitoring every 5 min, log rotation, security updates |
| Weekly | Review `journalctl -t vps-monitor`, fail2ban bans, `attacks.log`, `modsec_audit.log` (false positives), `docker system df` |
| Monthly | `apt list --upgradable`, reboot if there is a new kernel, update the GeoLite2 database, check Docker and Anubis image versions, review accumulated ufw rules |
| Quarterly | **Test restore** of the database, `lynis audit system`, review users/groups/keys, run the attack matrix |
| Half-yearly | Rotate the deployment key and the Cloudflare token; rebuild `nginx-clang` with patches (or earlier if there is an Nginx/OpenSSL/PCRE2 CVE) |
| When someone leaves the team | Remove their key from `authorized_keys`, rotate the secrets they had access to, audit as in [02](02-usuarios-permisos-y-ssh.md) |

## 4. Quick incident response

| Situation | Immediate action |
|---|---|
| Attacking IP still active | `fail2ban-client set nginx-attack banip <IP>` (permanent) |
| False positive / your own IP banned | `fail2ban-client unban <IP>` and add it to `ignoreip` |
| CI key leaked | Rotate it (13, section 7), audit the server, check `docker ps -a`, images and `authorized_keys` |
| Cloudflare token leaked | Revoke it and create another (12, section 3); check DNS records |
| `.env` leaked | Change `DB_PASSWORD` (in the database and in `.env`) and `JWT_SECRET` (closes sessions) and recreate containers |
| Server compromised | Isolate it (provider firewall), preserve evidence (`journalctl`, `docker logs`), rebuild from scratch and restore **only data** from a backup taken before the incident; rotate **all** secrets |
| Site down after a change | Revert the configuration, `nginx -t && systemctl reload nginx`; if it was the image, go back to the previous tag in `nginx-container` and `systemctl restart nginx` ([16](16-mantenimiento-y-versionado-de-la-imagen.md)); the previous image is still loaded |

## 5. Lessons learned (real problems and their fix)

| Problem | Cause | Fix |
|---|---|---|
| I edited `nginx.conf`, ran `reload` and nothing changed | *Bind mount* of a **file**: `sed -i` creates a new file and the container still sees the old one | `docker compose up -d --force-recreate` after editing mounted files ([07](07-nginx-configuracion.md)) |
| A remote script stopped halfway without error | `docker compose exec` consumed the rest of the script as `stdin` | `docker compose exec -T … </dev/null` in scripts |
| `curl https://127.0.0.1/` fails at the TLS *handshake* (`unrecognized name` alert) | The `default_server` rejects the handshake without SNI (intended behavior) | Test with `--resolve host:443:127.0.0.1` |
| The ModSecurity audit log was empty | The *workers* run as `nobody` and the file belonged to `root` | `chown nobody:nogroup` and `chmod 640/750` ([08](08-waf-modsecurity-crs.md)) |
| `logrotate` never rotated anything | It is not installed on the Debian cloud image; the test failed silently | Install it, enable the timer and test with `logrotate -f` ([04](04-endurecimiento-del-sistema.md)) |
| After rotating, Nginx kept writing to the old file | `nginx -s reopen` was missing / the ModSecurity log needs `copytruncate` | Own `postrotate` and `copytruncate` blocks ([07](07-nginx-configuracion.md)) |
| Anubis restarted endlessly with `permission denied` | `umask 077` left `politica.yaml` at `600` and the container is not root | `chmod 644` ([09](09-anubis.md)) |
| The `nginx-botsearch` jail was active but **did nothing** | Its expression expects the standard log format; mine is custom | Own `nginx-404` filter, tested with `fail2ban-regex` against the real log ([11](11-fail2ban.md)) |
| A fail2ban filter "did not match" | fail2ban **removes the date** before applying the expression (leaving `[]`) | Write the expression against the line without the date |
| `fail2ban-regex -` gave 0 matches | `-` is taken as literal text | Pass the line as an argument or a file |
| My own test banned the test server's IP | I reached the jail threshold | `ignoreip` for administration and `fail2ban-client unban` after tests |
| A Docker-published port reachable from the Internet | Docker bypasses ufw | Always publish `127.0.0.1:port` ([03](03-firewall-ufw.md)) |
| `sshd` ignored my configuration | `sshd_config.d` is read alphabetically and the first value wins; the provider's file (`50-…`) came first | Name your own `10-…` ([02](02-usuarios-permisos-y-ssh.md)) |
| A collaborator with temporary `sudo` left unrequested changes | Full privileges without a later audit | Mandatory audit on revocation ([02](02-usuarios-permisos-y-ssh.md)) |
| Deployment verification always failed | GeoIP blocks GitHub *runners* (outside the country) | Verify from inside the server over SSH ([13](13-usuario-de-despliegue-y-cicd.md)) |
| `pinned-actions` failed on the PR | The repository requires actions pinned by SHA, not by tag | Pin `uses: org/action@<sha> # vX.Y.Z` ([13](13-usuario-de-despliegue-y-cicd.md)) |
| `certbot renew --dry-run` looked hung | Random wait of up to 8 min in non-interactive mode | `--no-random-sleep-on-renew` ([12](12-dns-y-certificados-tls.md)) |
| Monitoring showed `● ●` as failed units | `systemctl --failed` prints a `●` symbol that counted as a name | `--plain --no-legend --no-pager` ([14](14-backups-monitoreo-y-alertas.md)) |
| `cloud-init` showed as failed without anything having been touched | The provider's provisioning `bootcmd` on first boot | Understand it with `cloud-init status --long` and `systemctl reset-failed` ([01](01-requisitos-y-primeros-pasos.md)) |
| The office network "blocked" the new domain | Web filter that does not categorize newly created domains | Test from another network; ask for recategorization ([12](12-dns-y-certificados-tls.md)) |
| `docker` installed with `get.docker.com` brought extra packages | The script installs `rootless-extras` and `model-plugin` | Explicit installation from the repository and an apt *pin* ([05](05-docker.md)) |
| Clang compiles but **every link fails** (`crtbeginS.o`, `-lgcc_s`) | The downloaded LLVM does not ship GCC's *runtime*; `libgcc-N-dev` is missing | Install `libgcc-N-dev` and `libstdc++-N-dev` in the toolchain; reproducible with `repro-clang.sh` ([16](16-mantenimiento-y-versionado-de-la-imagen.md)) |
| `tar --zstd` fails with `Window size larger than maximum` when opening LLVM | LLVM's `.tar.zst` files use a 1 GB window | `zstd -d --long=31 | tar -x` ([16](16-mantenimiento-y-versionado-de-la-imagen.md)) |
| A `! command` inside `set -e` did not stop the build | `set -e` ignores commands negated with `!` | `if command; then exit 1; fi` ([16](16-mantenimiento-y-versionado-de-la-imagen.md)) |
| `docker build -q --progress=plain` does nothing | The two options are incompatible (immediate error, measured time 0 s) | Use only one; always check that a benchmark **really ran** |
| The script copied over SSH ended up empty | `cat > f && … &` in the background loses `stdin` (background processes read from `/dev/null`) | Copy first, synchronously, and launch afterwards |
| `pkill -f name` killed my own SSH session | The pattern matches the command line of the `ssh`/shell itself | Use the PID or a pattern that does not appear in the command running it |
| After updating the image, a WebSocket returned 404 and an SQLi returned 200: regression? | No: the backend answers the same **without nginx**, and that server's CRS uses an anomaly threshold of 10 (a critical rule adds 5) | Separate what the application answers, what the WAF decides and what nginx does before blaming the image ([16](16-mantenimiento-y-versionado-de-la-imagen.md)) |
| Four `nginx` processes as `uuidd` next to mine | It is the web application's official container (uid 101); the host shows the name of the account with that uid | Identify them by their master process and command line ([10](10-nginx-como-servicio-del-host.md)) |
| A Meson benchmark failed in 0.2 s | Options that do not exist in that project (`lzma`, `programs`, `tests`) and missing `git` | List the real options (`meson configure`) and validate that the measurement really runs |

## 6. Verification status of each document

| Document | Where it was verified |
|---|---|
| 01–05, 08, 09, 11–14 | New server (Debian 13) with real traffic and simulated attacks |
| 06 (image) | **Built and tested on the new server** (`nginx-clang:1.31.9-r2`): 16 integrity checks, 2 GPG signatures, `smoke-test.sh` 15/15, static linking verified, real timing measurements |
| 07 (configuration) | New server, already with the system layout (`/etc/nginx`, `www-data` workers) |
| 10, mode A (Compose) | New server, until the migration |
| 10, mode B (systemd + wrapper) | **New server (migrated, 1.5 s outage) and reference server**, both in production |
| Deployment of `1.31.9-r2` on the reference server | 19 sites identical to the baseline, 2.4 s outage, `certbot renew --dry-run` with 12 certificates (chapter 16, section 7) |
| 16 (maintenance) | Scripts run on the new server: `check-updates.sh`, `check-docs.sh` (including a negative test of drift), `build.sh`/`smoke-test.sh`, `repro-clang.sh` and the speed measurements |
| Optional variants (`userns-remap`, SSH over WireGuard, restricted SSH cryptography, `nginx-403/4xx/global-attacks` jails) | Only on the reference server |

What could **not** be checked and must be done by hand: the full flow in a **real browser** (Anubis challenge, registration and sign-in), a **restore** of a backup in a clean environment and a **full server reboot** with Nginx as a systemd service (it is enabled, but the machine was not rebooted).

← Back to the [index](README.md)
