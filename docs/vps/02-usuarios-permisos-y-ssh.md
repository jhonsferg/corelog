# 02 · Users, permissions and SSH

← [01 First steps](01-requisitos-y-primeros-pasos.md) · [Index](README.md) · Next: [03 Firewall](03-firewall-ufw.md)

**Goal:** only `root` has privileges, each person has their own account without `sudo`, and the only access method is an SSH key.

## 1. Privilege model

| Account | Privileges | SSH access |
|---|---|---|
| `root` | Full | Key only (`prohibit-password`) |
| People (`admin1`, `admin2`…) | None: own group, no `sudo`, no `docker` | Key only |
| `github` (CI/CD) | Only run Docker in `/opt/<app>` (see [13](13-usuario-de-despliegue-y-cicd.md)) | Dedicated key only, no forwarding |
| Provider account (`debian`) | None (neutralized) | Blocked |

Principle: **a new user must look freshly created**: its own `uid`, a single group (its own), home at `700`, no ACLs, no SUID, no cron.

```bash
useradd -m -s /bin/bash admin1
passwd -l admin1                 # no usable password: key access only
id admin1                        # uid=…(admin1) gid=…(admin1) groups=…(admin1)
ls -ld /home/admin1              # drwx------
```

## 2. Generate the keys (on your local machine)

One key **per server and per user**, with a descriptive name and never reused:

```bash
ssh-keygen -t ed25519 -C "vps_root" -f ~/.ssh/vps/vps_root -N ""
# With a passphrase (recommended on personal machines): drop -N "" and type it when generating
```

Entry in the local machine's `~/.ssh/config`:

```
Host vps-root
    HostName <VPS_IP>
    User root
    IdentityFile ~/.ssh/vps/vps_root
    PreferredAuthentications publickey
    IdentitiesOnly yes
    Port 22
```

Upload the **public** key to the server with the exact permissions `sshd` requires:

```bash
install -d -m 700 -o admin1 -g admin1 /home/admin1/.ssh
echo "ssh-ed25519 AAAA… comment" >> /home/admin1/.ssh/authorized_keys
chown admin1:admin1 /home/admin1/.ssh/authorized_keys
chmod 600 /home/admin1/.ssh/authorized_keys
```

The private key never leaves its owner's machine and is never pasted into chats or tickets.

## 3. Harden `sshd`

File: [`recursos/ssh/10-hardening.conf`](recursos/ssh/10-hardening.conf) → `/etc/ssh/sshd_config.d/10-hardening.conf`.

```
AuthenticationMethods publickey
PermitRootLogin prohibit-password
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitEmptyPasswords no
PubkeyAuthentication yes
MaxAuthTries 3
LoginGraceTime 30
MaxStartups 10:30:60
X11Forwarding no
AllowAgentForwarding no
ClientAliveInterval 300
ClientAliveCountMax 2
AllowUsers root admin1 admin2 github

Match User github
    AllowTcpForwarding no
    X11Forwarding no
    AllowAgentForwarding no
```

| Directive | Why |
|---|---|
| `AuthenticationMethods publickey` | Closes every other path, even if a directive were re-enabled by mistake |
| `PasswordAuthentication no` / `KbdInteractiveAuthentication no` | No passwords over SSH |
| `PermitRootLogin prohibit-password` | `root` with a key only |
| `MaxAuthTries 3`, `LoginGraceTime 30` | Narrows the brute-force window |
| `MaxStartups 10:30:60` | Limits simultaneous unauthenticated connections |
| `AllowUsers` | Allow list: no other account (including `debian`) can get in |
| `Match User github` | The CI account cannot tunnel or forward the agent |

> **Read order.** `sshd` processes `sshd_config.d/*.conf` in alphabetical order and **the first value read wins**. The provider's file (`50-cloud-init.conf`) usually sets `PasswordAuthentication yes`; that is why your own file must be named `10-…` and not `99-…`, or its settings are silently ignored.

Apply **without closing the current session**:

```bash
sshd -t && systemctl reload ssh      # validate before reloading
sshd -T | grep -E '^(passwordauthentication|authenticationmethods|permitrootlogin|allowusers)'
```

### Optional variant: restricted cryptography

[`recursos/ssh/crypto-optional.conf`](recursos/ssh/crypto-optional.conf) pins modern key exchange, cipher and MAC algorithms (it comes from the reference server). Test with your real clients first: a very old OpenSSH could lose access. **It was not applied on the new server.**

## 4. The provider account

Providers with *cloud-init* create a user (`debian`) with passwordless `sudo`. Even if it has no keys, "only `root` is privileged" requires neutralizing it:

```bash
gpasswd -d debian sudo
sed -i 's/^debian ALL=(ALL) NOPASSWD:ALL/# disabled: only root has privileges\n# debian ALL=(ALL) NOPASSWD:ALL/' /etc/sudoers.d/90-cloud-init-users
visudo -c
passwd -l debian
```

And leave it out of `AllowUsers`.

## 5. Locked passwords and the rescue console

```bash
for u in admin1 admin2 github debian; do passwd -l "$u"; done
passwd -S root      # "P" = has a local password; see the note
```

`root` keeps its password **only** for the provider's rescue console: it cannot be used over SSH. Locking it (`passwd -l root`) removes that recovery path; decide knowing whether the provider offers an alternative rescue mode.

## 6. Temporary privileges (when someone needs to install something)

If someone must administer for a limited time, do not add them to the `sudo` group: grant a rule that **expires on its own** with a systemd timer.

```bash
# Grant (4 hours)
cat > /etc/sudoers.d/90-admin1-temporary <<'EOF'
admin1 ALL=(ALL:ALL) NOPASSWD: ALL
EOF
visudo -cf /etc/sudoers.d/90-admin1-temporary
systemd-run --unit=revoke-admin1-sudo --on-active=4h \
  /bin/sh -c 'rm -f /etc/sudoers.d/90-admin1-temporary'

# Revoke early
rm -f /etc/sudoers.d/90-admin1-temporary && systemctl stop revoke-admin1-sudo.timer
```

`NOPASSWD` is needed because the accounts have no password. A `sudo -i` opened before revocation **stays root** until it is closed.

### Mandatory audit afterwards

With full privileges someone can create users, add groups or install software. Always check:

```bash
journalctl _COMM=sudo --no-pager -o short-iso | grep COMMAND     # what was run
grep -E '^(Start-Date|Commandline|Requested-By)' /var/log/apt/history.log | tail -30
getent group sudo docker adm                                      # privileged memberships
awk -F: '$3>=1000 && $3<65000 {print $1}' /etc/passwd            # new users
cat /root/.ssh/authorized_keys                                    # foreign keys on root
ls /etc/sudoers.d; ls /etc/cron.d /var/spool/cron/crontabs
ss -tlnp                                                          # new ports
```

**The real case behind this list:** during a temporary sudo window, a collaborator installed Docker with a script, added themselves to the `docker` group (equivalent to `root`), created an extra user, also in `docker`, and built a test image. None of it was malicious, but none of those changes had been requested: they were detected and reverted **only** thanks to this audit.

To undo: remove the groups (`gpasswd -d user docker`), delete foreign users (`userdel -r`), purge extra packages (`apt-get purge`), remove images (`docker rmi`) and check that the collaborator's files keep no privileged groups (`find / -xdev -user admin1 \( -group docker -o -group sudo \)`; fix with `chgrp -R admin1 /home/admin1`).

## 7. Verification

| Check | Expected result |
|---|---|
| `getent group sudo` | Empty |
| `getent group docker` | Only the CI account |
| `sudo -l -U admin1` | `not allowed to run sudo` |
| `ssh -o PubkeyAuthentication=no -o PreferredAuthentications=password user@IP` | `Permission denied (publickey)` |
| New connection with each account's key | Gets in |
| `sshd -T \| grep authenticationmethods` | `publickey` |

Continue with [03 · Firewall](03-firewall-ufw.md).
