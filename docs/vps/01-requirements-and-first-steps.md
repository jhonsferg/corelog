# 01 · Requirements and first steps

← [Index](README.md) · Next: [02 Users, permissions and SSH](02-users-permissions-and-ssh.md)

## 1. Requirements

| Item | Recommended minimum |
|---|---|
| VPS | Debian 12 or 13, 2 vCPU, 4 GB RAM, 40 GB disk, public IPv4 |
| Domain | Managed in Cloudflare (its API is used for the wildcard certificate) |
| Local machine | OpenSSH, `git`, access to the provider's web console (rescue) |
| GitHub account | With repository administration permissions (secrets and environments) |

Before starting, write down: the VPS IP, the initial user given by the provider and the access method (key or password).

> **Golden rule.** Never close the open `root` session until you have checked, in a **new session**, that the access you configured works. A badly applied `sshd_config` or `ufw` without a backup session forces you to use the rescue console.

## 2. First access

```bash
ssh root@<VPS_IP>              # or the user given by the provider
cat /etc/os-release | head -3  # confirm the Debian version
```

If the provider provisions with *cloud-init*, there may be a default user (for example `debian`) with passwordless `sudo`. It is neutralized in document [02](02-users-permissions-and-ssh.md).

## 3. Update the system

```bash
apt-get update
apt-get -y full-upgrade
systemctl reboot            # if a new kernel was installed
```

After the reboot, check that the running kernel is the newest one:

```bash
uname -r
dpkg -l 'linux-image-*' | awk '/^ii/ {print $2, $3}'
```

## 4. Time zone and clock

The time zone determines the time shown in logs, `cron` and backups. Setting it from the start avoids confusion when correlating events.

```bash
timedatectl set-timezone America/Lima
timedatectl            # "System clock synchronized: yes" must appear
```

Containers inherit the time by mounting `/etc/localtime` read-only (see [07](07-nginx-configuration.md)).

## 5. Host name

```bash
hostnamectl set-hostname <name>      # optional: the provider already assigns one
```

## 6. Base packages

```bash
apt-get install -y ca-certificates curl gnupg ufw fail2ban logrotate \
  certbot python3-certbot-dns-cloudflare unattended-upgrades htop
```

> **Watch out for `logrotate`.** Minimal Debian cloud images **do not ship it**. Without it, nothing in `/etc/logrotate.d/` runs and logs grow without limit; also, `logrotate -d` fails silently if the error is hidden. Install it explicitly and confirm `systemctl is-active logrotate.timer`.

## 7. Check units that failed at boot

With some providers the first boot leaves *cloud-init* units in error because of a provisioning `bootcmd`. It is unrelated to your own configuration, but you need to know about it so you do not mistake it for a later failure:

```bash
systemctl --failed
cloud-init status --long          # shows the cause
systemctl reset-failed            # clears the state once understood
```

The monitoring script in document [14](14-backups-monitoring-and-alerts.md) alerts when a failed unit appears, so it is best to start from a clean state.

## 8. Verification

| Check | Expected result |
|---|---|
| `uname -r` | Newest installed kernel |
| `timedatectl` | Correct zone and synchronized clock |
| `systemctl is-active logrotate.timer` | `active` |
| `systemctl --failed` | No units (or understood ones) |
| `apt list --upgradable 2>/dev/null \| wc -l` | `1` (header only) |

Continue with [02 · Users, permissions and SSH](02-users-permissions-and-ssh.md).
