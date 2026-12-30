# VPS setup and hardening guide

A complete roadmap to take a Debian VPS from "just created" to a **hardened** server that publishes containerized applications behind a custom-compiled Nginx, with a WAF, an anti-bot challenge, firewall, fail2ban, wildcard certificates, continuous deployment, backups and monitoring.

Everything documented here was applied and verified on a real server (Debian 13 "trixie") to publish Corelog. When something comes from another reference server, or could not be verified on the new one, the document says so explicitly.

> **Conventions.** `<VPS_IP>` and `<YOUR_PUBLIC_IP>` are values to replace; `example.com`, `app.example.com` and `api.example.com` stand for the real domain. The paths under `recursos/` are ready-to-copy configuration files. No file in this folder contains secrets.

## Target architecture

```
                        Internet
                           │  80 / 443            22 (SSH keys only)
                           ▼                          ▼
        ┌──────────────── ufw (deny incoming) ───────────────┐
        │                                                    │
        │   Nginx 1.31 (container, host network, own image)  │
        │   ├─ GeoIP (allowed country only)                  │
        │   ├─ Path/scanner blocking       → attacks.log ──┐ │
        │   ├─ ModSecurity + OWASP CRS (WAF)               │ │
        │   ├─ Anubis (auth_request, frontend only)        │ │
        │   └─ Wildcard TLS (Let's Encrypt, DNS-01)        │ │
        │            │                                     ▼ │
        │            ▼ 127.0.0.1:port          fail2ban ──► ufw (bans)
        │   Application containers (ui, api, db)             │
        └────────────────────────────────────────────────────┘
        System: users without sudo · key-only SSH · sysctl · automatic updates
        Operations: logrotate · daily backups · monitoring every 5 min · CI/CD over SSH
```

## Roadmap

Follow the numeric order: each document assumes the previous ones and ends with a **verification** that must pass before continuing.

| # | Document | What you get |
|---|---|---|
| 01 | [Requirements and first steps](01-requisitos-y-primeros-pasos.md) | Updated system, correct time, base packages |
| 02 | [Users, permissions and SSH](02-usuarios-permisos-y-ssh.md) | Only `root` is privileged, key-only access |
| 03 | [Firewall (ufw)](03-firewall-ufw.md) | Everything blocked except 22/80/443; the Docker and ufw trap |
| 04 | [System hardening](04-endurecimiento-del-sistema.md) | sysctl, automatic updates, swap, log rotation |
| 05 | [Docker from the official repository](05-docker.md) | Docker CE pinned to the official repo, bounded logs |
| 06 | [Compiled Nginx image (`nginx-clang`)](06-imagen-nginx-clang.md) | Minimal ~32 MB image: Clang, OpenSSL, ModSecurity, GeoIP2, Brotli; versioned `1.31.9-r2` |
| 07 | [Nginx configuration](07-nginx-configuracion.md) | Layout, vhosts, headers, limits, console and file logs |
| 08 | [WAF: ModSecurity + OWASP CRS](08-waf-modsecurity-crs.md) | Active WAF, false-positive tuning |
| 09 | [Anubis (anti-bot challenge)](09-anubis.md) | Frontend protection against bots and scrapers |
| 10 | [Nginx as the host's default service](10-nginx-como-servicio-del-host.md) | The host's `systemctl`/`nginx -t` operate the container |
| 11 | [fail2ban and permanent bans](11-fail2ban.md) | Automatic banning, permanent for attacks |
| 12 | [DNS, Cloudflare and TLS certificates](12-dns-y-certificados-tls.md) | `*.example.com` wildcard with automatic renewal |
| 13 | [Deployment user and CI/CD](13-usuario-de-despliegue-y-cicd.md) | GitHub Actions deploys without excess access |
| 14 | [Backups, monitoring and alerts](14-backups-monitoreo-y-alertas.md) | Daily copies, alerts on state changes |
| 15 | [Verification, audit and lessons learned](15-verificacion-y-auditoria.md) | Final checklist, maintenance, known issues |
| 16 | [Image maintenance and versioning](16-mantenimiento-y-versionado-de-la-imagen.md) | Versioned Dockerfile, current dependencies, fast builds, toolchain limitations |

Configuration files: [`recursos/`](recursos/README.md) (with each file's destination on the server).

## Final configuration summary

| Layer | Measure |
|---|---|
| Access | Key-only SSH (`AuthenticationMethods publickey`), root without a password, `AllowUsers`, 3 attempts |
| Privileges | Only `root`; no user with `sudo`; CI user limited to Docker |
| Network | ufw `deny incoming`; container ports only on `127.0.0.1` |
| Application | WAF (845 CRS rules), GeoIP, private path blocking, login rate limit, Anubis; unprivileged Nginx workers (`www-data`) |
| Supply chain | Image compiled from source with every download pinned by SHA-256 (and GPG signature where one exists); dependencies audited against upstream by a script; documentation checked against the Dockerfile |
| Response | fail2ban: 7 jails, permanent ban for attacks and repeat offenders |
| Transport | TLS 1.2/1.3, HSTS, wildcard certificate, unknown SNI rejected |
| Data | Daily backup (config + `pg_dump`), 14 days of retention |
| Operations | Monitoring every 5 min with alerts on state changes, logrotate, automatic security updates |

## How it was verified

- **New server** (Debian 13): everything marked as "verified" was tested with real traffic and attack simulations from another server inside the allowed country.
- **Reference server** (Debian 13, earlier production, with 19 site names): origin of the first version of the `nginx-clang` image, of the `systemd` unit that turns the container into the host's Nginx, and of some optional variants (`userns-remap`, SSH over WireGuard). Each use is pointed out.
- The current image (`1.31.9-r2`) was **rebuilt on the new server**, and its system integration (host service mode) is applied and verified there. It was later **also deployed to the reference server**, replacing `1.31.6-r1`.
