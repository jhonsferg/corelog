# 04 · System hardening

← [03 Firewall](03-firewall-ufw.md) · [Index](README.md) · Next: [05 Docker](05-docker.md)

**Goal:** reduce the attack surface of the operating system itself: kernel and network parameters, automatic updates, unnecessary services, memory and log rotation.

## 1. Kernel and network parameters (`sysctl`)

File: [`resources/sysctl/99-hardening.conf`](resources/sysctl/99-hardening.conf) → `/etc/sysctl.d/99-hardening.conf`.

```bash
install -m 644 99-hardening.conf /etc/sysctl.d/99-hardening.conf
sysctl --system
```

| Parameter | Value | Effect |
|---|---|---|
| `net.ipv4.tcp_syncookies` | 1 | Protects against SYN floods |
| `net.ipv4.conf.*.rp_filter` | 1 | Drops packets with a spoofed source IP |
| `net.ipv4/6.conf.*.accept_redirects`, `send_redirects` | 0 | Ignores ICMP redirects (traffic diversion) |
| `net.ipv4/6.conf.*.accept_source_route` | 0 | Rejects source routing |
| `net.ipv4.conf.all.log_martians` | 1 | Logs packets with impossible addresses |
| `net.ipv4.icmp_echo_ignore_broadcasts`, `icmp_ignore_bogus_error_responses` | 1 | Avoids ICMP amplification and noise |
| `net.ipv4.tcp_rfc1337` | 1 | Protects `TIME_WAIT` connections from assassination |
| `kernel.kptr_restrict` | 2 | Hides kernel addresses |
| `kernel.dmesg_restrict` | 1 | Only root reads `dmesg` |
| `kernel.yama.ptrace_scope` | 1 | A process can only debug its children |
| `kernel.unprivileged_bpf_disabled`, `net.core.bpf_jit_harden` | 1 / 2 | Reduces the eBPF surface |
| `fs.protected_hardlinks`, `protected_symlinks` | 1 | Mitigates attacks in `/tmp` |
| `fs.suid_dumpable` | 0 | No memory dumps of SUID binaries |
| `vm.swappiness` | 10 | Prefers RAM; swap stays as a cushion |

**`net.ipv4.ip_forward` is left alone:** Docker needs it to route container traffic.

The reference server adds `fs.protected_fifos=2`, `fs.protected_regular=2` and `net.ipv6.conf.*.accept_ra=0` (the last one only when IPv6 autoconfiguration is not used).

## 2. Automatic security updates

```bash
apt-get install -y unattended-upgrades
cat /etc/apt/apt.conf.d/20auto-upgrades
# APT::Periodic::Update-Package-Lists "1";
# APT::Periodic::Unattended-Upgrade "1";
systemctl is-active unattended-upgrades
```

It installs security patches without intervention. Two considerations:

- **Kernel:** a kernel update requires a reboot. Schedule it in a known window, or enable `Unattended-Upgrade::Automatic-Reboot "true"` with `Automatic-Reboot-Time "04:00"` if the service tolerates a short outage. With `live-restore` and `restart: unless-stopped` the containers come back on their own.
- **Docker:** packages from the official repository are updated by hand with `apt` (see [05](05-docker.md)) to control when the daemon restarts.

After a reboot, check that the running kernel is the newest one (`uname -r` against `dpkg -l 'linux-image-*'`). The reference server automates that check with a boot verification script.

## 3. Swap

With 8 GB of RAM it is not necessary, but a cushion keeps the OOM killer from killing a container during a spike:

```bash
fallocate -l 2G /swapfile
chmod 600 /swapfile
mkswap /swapfile
swapon /swapfile
echo '/swapfile none swap sw 0 0' >> /etc/fstab
swapon --show
```

## 4. Unnecessary services

```bash
systemctl list-unit-files --state=enabled --no-legend | awk '{print $1}'
ss -tlnp
```

Every listening service is attack surface. The Debian image used had `exim4` (local mail) listening on `127.0.0.1:25`; being loopback only it is not exposed, but if it is not needed:

```bash
systemctl disable --now exim4
```

`systemd-resolved` listens on `5355` (LLMNR) on all interfaces; ufw blocks it, but it can be turned off with `LLMNR=no` in `/etc/systemd/resolved.conf` to remove it completely.

## 5. Log rotation

`logrotate` must be installed and its timer active (see [01](01-requirements-and-first-steps.md)):

```bash
systemctl enable --now logrotate.timer
logrotate -d /etc/logrotate.d/nginx-docker      # dry run; show the full output
```

The Nginx log configuration is in [07](07-nginx-configuration.md) and [`resources/logrotate/nginx-docker`](resources/logrotate/nginx-docker).

## 6. Permissions of sensitive files

| Path | Permissions | Contents |
|---|---|---|
| `/root/.secrets/` | `700` | Cloudflare token |
| `/root/.secrets/cloudflare.ini` | `600` | Token |
| `/opt/anubis/.env` | `600` | Anubis private key |
| `/opt/<app>/.env` | `600`, owned by the CI user | Application credentials |
| `/var/backups/vps/` | `700` | Backups (they contain secrets and TLS keys) |
| `/home/<user>` | `700` | Each account's data |

> **Beware of `umask`.** A `umask 077` active in the session (for example after creating a secret file) makes the files created **afterwards** `600` too. An unprivileged container will not be able to read its own policy, and the symptom is a hard-to-spot `permission denied`. After creating configuration files that another process must read, check `ls -l` and fix with `chmod 644`.

## 7. Audit tools (optional)

| Tool | Use | Status |
|---|---|---|
| `lynis audit system` | Hardening index and suggestions | Not installed on the documented server |
| `auditd` | System call logging on critical files | Not installed |
| `aide` | File change detection | Not installed |
| `rkhunter` | Rootkit scanning | Not installed |

At least `lynis` is recommended periodically (quarterly) and after major changes.

## 8. Verification

| Check | Expected result |
|---|---|
| `sysctl net.ipv4.conf.all.rp_filter kernel.kptr_restrict` | `1` and `2` |
| `systemctl is-active unattended-upgrades` | `active` |
| `swapon --show` | `/swapfile 2G` |
| `systemctl is-active logrotate.timer` | `active` |
| `ss -tlnp` | No unexpected services |

Continue with [05 · Docker](05-docker.md).
