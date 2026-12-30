# 13 · Deployment user and CI/CD

← [12 DNS and certificates](12-dns-and-tls-certificates.md) · [Index](README.md) · Next: [14 Backups and monitoring](14-backups-monitoring-and-alerts.md)

**Goal:** GitHub Actions builds, publishes and deploys the application to the VPS without giving the automation more access than necessary. The pipeline flow itself is in [`../deployment.md`](../deployment.md); this chapter documents **the server side and security**.

## 1. Model

```
push to main ─► GitHub Actions
                 ├─ build-and-push: builds images and pushes them to GHCR (tag = commit SHA)
                 └─ deploy ("production" environment):
                      SSH (dedicated key, pinned fingerprint) ──► `github` user on the VPS
                      docker compose pull && up -d in /opt/<app>
                      verification from INSIDE the server
```

The `github` user **has no `sudo`**, cannot open tunnels and its only power is running Docker. That power equals `root` (see the risk in section 5): limit what can be limited and accept the rest.

## 2. Prepare the user on the server

```bash
useradd -m -s /bin/bash github
passwd -l github
usermod -aG docker github                 # the only user in this group
install -d -m 750 -o github -g github /opt/corelog
```

Application data (`/opt/corelog/.env`, readable only by its owner; **never** in git):

```bash
umask 077
cat > /opt/corelog/.env <<EOF
DB_USER=corelog
DB_NAME=corelog
DB_PASSWORD=$(openssl rand -hex 24)
JWT_SECRET=$(openssl rand -hex 48)
CORS_ALLOWED_ORIGIN=https://app.example.com
EOF
chown github:github /opt/corelog/.env && chmod 600 /opt/corelog/.env
```

Passwords and the JWT secret are generated randomly on the server itself and never go through the repository.

## 3. Deployment key

The key is generated **in a local temporary directory**, the public half is installed on the server, the private half is stored **only** as a GitHub secret and is deleted from the machine:

```bash
D=$(mktemp -d)
ssh-keygen -t ed25519 -C "github-actions-app" -f "$D/deploy" -N ""

# public → server
ssh root@<VPS_IP> "install -d -m 700 -o github -g github /home/github/.ssh && \
  cat > /home/github/.ssh/authorized_keys && chown github:github /home/github/.ssh/authorized_keys && \
  chmod 600 /home/github/.ssh/authorized_keys" < "$D/deploy.pub"

# server fingerprint (so the pipeline detects an impersonated server)
ssh-keyscan -t ed25519 -p 22 <VPS_IP> > "$D/known_hosts"
```

It is already restricted in `sshd` ([02](02-users-permissions-and-ssh.md)):

```
Match User github
    AllowTcpForwarding no
    X11Forwarding no
    AllowAgentForwarding no
```

## 4. Secrets and variables in GitHub

With `gh` authenticated and administration permissions on the repository:

```bash
R=<owner>/<repo>
gh api -X PUT repos/$R/environments/production --silent          # creates the environment

gh secret set VPS_SSH_KEY     --env production -R $R < "$D/deploy"
gh secret set VPS_KNOWN_HOSTS --env production -R $R < "$D/known_hosts"
gh secret set VPS_HOST        --env production -R $R --body "<VPS_IP>"
gh secret set VPS_USER        --env production -R $R --body "github"
gh variable set WEB_BUILD_CONFIGURATION -R $R --body "production"

shred -u "$D/deploy" "$D/deploy.pub" 2>/dev/null || rm -f "$D/deploy" "$D/deploy.pub"
rm -rf "$D"
gh secret list --env production -R $R
```

| Name | Type | Use |
|---|---|---|
| `VPS_HOST`, `VPS_USER` | Secret (`production` environment) | SSH destination |
| `VPS_SSH_KEY` | Secret (`production` environment) | Private deployment key |
| `VPS_KNOWN_HOSTS` | Secret (`production` environment) | Server fingerprint (`StrictHostKeyChecking yes`) |
| `WEB_BUILD_CONFIGURATION` | Repository variable | Angular environment configuration at build time (`production` by default) |

**Environment** secrets are only visible to jobs that declare `environment: production`; and the environment supports required reviewers (section 6).

## 5. The risk: `docker` equals `root`

Whoever controls the `github` key controls the server. Measures applied and pending:

| Measure | Status |
|---|---|
| Key exclusive to CI, never reused | Applied |
| No `sudo`, no tunnels or agent forwarding | Applied |
| Server fingerprint pinned in the pipeline | Applied |
| Secrets limited to the `production` environment | Applied |
| The workflow only runs on `main` (protected branch: PR + review + checks) | Applied |
| Third-party actions pinned by SHA (the repository enforces it with a check) | Applied |
| Required reviewers on the `production` environment | **Recommended**, pending |
| *Pull*-based deployment (the server polls the registry) or *rootless* Docker | Stricter alternative, not applied |
| Restricted `command="…"` in `authorized_keys` | Not applied (the pipeline uses `scp` and several commands) |

If the key leaks: rotate it immediately (section 7) and audit the server as in [02](02-users-permissions-and-ssh.md), section 6.

> **Public repositories.** The workflows and the deployment model are visible. The secrets are not, but anyone can read *how* it is deployed: that is why branch protection and required reviewers matter.

## 6. Pipeline points that depend on the server

1. **Verification from inside the server.** The GeoIP filter ([07](07-nginx-configuration.md)) blocks GitHub *runners* (outside the allowed country). The "Verify deployment" step queries `http://127.0.0.1:18080/` **over SSH** instead of the public URL.
2. **Pinned fingerprint**, not `ssh-keyscan` on every run: the pipeline uses `VPS_KNOWN_HOSTS`.
3. **Passwords through *stdin*.** The GHCR login passes the token with `--password-stdin` and runs `docker logout` when done.
4. **Ports.** The production compose publishes `api` and `ui` only on `127.0.0.1` ([03](03-firewall-ufw.md)).
5. **Migrations.** The `migrate` service runs before the API and must be a one-shot job (it exits with code 0); monitoring excludes it from "container down" alerts.
6. **`production` environment with manual approval.** In *Settings → Environments → production → Required reviewers*: a merge to `main` builds, but the deployment waits for someone to approve it.
7. **Branch protection.** `main` requires a PR, approval and passing checks (backend, frontend, CodeQL, gitleaks, dependency-review, pinned-actions…).

## 7. Rotating the deployment key

```bash
D=$(mktemp -d)
ssh-keygen -t ed25519 -C "github-actions-app" -f "$D/deploy" -N ""
ssh root@<VPS_IP> "cat > /home/github/.ssh/authorized_keys" < "$D/deploy.pub"     # replaces the previous one
gh secret set VPS_SSH_KEY --env production -R <owner>/<repo> < "$D/deploy"
shred -u "$D/deploy" "$D/deploy.pub"; rm -rf "$D"
```

Trigger a test deployment (*workflow_dispatch*) to confirm the new key gets in. Do this every 6–12 months and after anyone with access to the secrets leaves.

## 8. Rolling back a deployment

See [`../deployment.md`](../deployment.md#rollback): each image is tagged with its SHA; `IMAGE_TAG=<sha> docker compose up -d` returns to a previous version.

## 9. Verification

| Check | Expected result |
|---|---|
| `id github` | Only the `github` and `docker` groups |
| `sudo -l -U github` | `not allowed to run sudo` |
| `ls -l /opt/corelog/.env` | `-rw------- github github` |
| `gh secret list --env production -R <owner>/<repo>` | The four secrets |
| Run the workflow | `build-and-push` and `deploy` green |
| `docker compose -f /opt/corelog/docker-compose.yml ps` | `api`, `ui`, `db` up; `migrate` finished (0) |
| Private key on the local machine | Does not exist |

Continue with [14 · Backups, monitoring and alerts](14-backups-monitoring-and-alerts.md).
