# 03 · Firewall (ufw)

← [02 Users and SSH](02-usuarios-permisos-y-ssh.md) · [Index](README.md) · Next: [04 System hardening](04-endurecimiento-del-sistema.md)

**Goal:** the server only answers on SSH, HTTP and HTTPS, and no container is exposed by accident.

## 1. Base configuration

Script: [`recursos/scripts/ufw-setup.sh`](recursos/scripts/ufw-setup.sh).

```bash
ufw default deny incoming
ufw default allow outgoing

ufw allow 22/tcp  comment 'SSH'
ufw allow 80/tcp  comment 'HTTP'
ufw allow 443/tcp comment 'HTTPS'

ufw --force enable
ufw status verbose
```

> **Open SSH before enabling.** `ufw enable` with the `deny incoming` policy and no rule for port 22 cuts the current session and forces you to use the rescue console. Always verify with a **new connection** before closing the working session.

Expected result:

```
Status: active
Default: deny (incoming), allow (outgoing), deny (routed)

22/tcp   ALLOW IN  Anywhere   # SSH
80/tcp   ALLOW IN  Anywhere   # HTTP
443/tcp  ALLOW IN  Anywhere   # HTTPS
(+ the same rules for IPv6)
```

Port 80 is only used to redirect to HTTPS and for the ACME challenge if `http-01` is used; with the DNS wildcard certificate (document [12](12-dns-y-certificados-tls.md)) it is still needed for the redirect.

## 2. The trap: Docker bypasses ufw

Docker inserts its own `iptables` rules **before** the ufw ones. A container published with `-p 8080:80` is open to the Internet even though `ufw status` does not show that port.

Rules to prevent it:

1. **Always publish on loopback**: `127.0.0.1:18080:8080`, never `8080:8080`.
2. The only component listening on public interfaces is Nginx (`host` network, ports 80/443).
3. Databases **publish no ports**; they are only reachable through the internal Compose network.

Verification (it must list only 22, 80 and 443 on `0.0.0.0`, and everything else on `127.0.0.1`):

```bash
ss -tlnpH | awk '{print $4, $6}' | sort -u
```

Example from the documented server:

```
0.0.0.0:22         sshd
0.0.0.0:80         nginx
0.0.0.0:443        nginx
127.0.0.1:18080    docker-proxy   (API)
127.0.0.1:18081    docker-proxy   (frontend)
127.0.0.1:10020    docker-proxy   (Anubis)
127.0.0.1:25       exim4          (local mail, see document 04)
```

## 3. Integration with fail2ban

fail2ban uses `banaction = ufw`: each ban becomes a ufw `REJECT` rule with the comment `by Fail2Ban after N attempts against <jail>`. See [11](11-fail2ban.md). Permanent bans accumulate: review the list from time to time with `ufw status numbered | grep -c Fail2Ban`.

## 4. Optional measures

| Measure | When | How |
|---|---|---|
| Limit SSH attempts | If ufw is preferred over fail2ban | `ufw limit 22/tcp` |
| SSH over VPN only (WireGuard) | Critical servers | `ufw allow in on wg0 to any port 2222 proto tcp` and do not open public port 22. **This is the reference server's configuration; it was not applied on the new one** |
| Accept only Cloudflare IPs on 80/443 | If the Cloudflare proxy is enabled | Allow only the ranges published by Cloudflare and configure `real_ip` in Nginx (document [12](12-dns-y-certificados-tls.md)) |
| Provider firewall | Whenever available | Equivalent rules in the panel: a second barrier against a ufw mistake |
| Logging | Diagnostics | `ufw logging low` (default) |

## 5. Verification

| Check | Expected result |
|---|---|
| `ufw status verbose` | `active`, `deny (incoming)` |
| `ss -tlnpH` | Only 22/80/443 public |
| `nmap -Pn -p- <VPS_IP>` (from another machine) | Only 22, 80 and 443 open |
| New SSH connection | Gets in |

Continue with [04 · System hardening](04-endurecimiento-del-sistema.md).
