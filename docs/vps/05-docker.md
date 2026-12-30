# 05 · Docker from the official repository

← [04 Hardening](04-endurecimiento-del-sistema.md) · [Index](README.md) · Next: [06 Nginx image](06-imagen-nginx-clang.md)

**Goal:** Docker CE installed **only** from `download.docker.com`, without mixing in Debian packages, with bounded logs and without exposing ports by accident.

## 1. Installation from the official repository

```bash
install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
chmod a+r /etc/apt/keyrings/docker.asc

. /etc/os-release
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] \
https://download.docker.com/linux/debian $VERSION_CODENAME stable" \
  > /etc/apt/sources.list.d/docker.list

apt-get update
apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
systemctl enable --now docker
```

Only the five required packages are installed. `docker-ce-rootless-extras` and `docker-model-plugin` are not (the `get.docker.com` convenience script adds them): they would widen the surface without adding anything to this deployment.

> Avoid `curl … | sh` and `get.docker.com` on servers: it runs a remote script as root and decides for you what to install. The explicit installation above is reproducible and auditable.

## 2. Pin the origin: no Debian Docker packages

Debian publishes its own `docker.io`, `docker-compose`, `containerd` and `runc`, which conflict with the official ones. So that neither an `apt upgrade` nor a dependency ever installs them:

File `/etc/apt/preferences.d/docker-official`:

```
# Docker must come only from download.docker.com. Block the Debian-packaged variants.
Package: docker.io docker-compose docker-doc podman-docker containerd runc
Pin: release o=Debian
Pin-Priority: -1

Package: docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
Pin: origin download.docker.com
Pin-Priority: 900
```

Verify:

```bash
apt-cache policy docker-ce | sed -n '1,3p'     # Candidate from download.docker.com
apt-cache policy docker.io | grep Candidate    # Candidate: (none)
dpkg -l | awk '/^ii/ && /docker|containerd/ {print $2, $3}'
```

Every version must end in `~debian.<N>~<codename>` (Docker's build for Debian) and none must be `docker.io`.

## 3. Updating Docker

```bash
apt-get update
apt-cache policy docker-ce | sed -n '1,3p'          # compare Installed and Candidate
apt-get install -y --only-upgrade docker-ce docker-ce-cli containerd.io \
  docker-buildx-plugin docker-compose-plugin
docker version --format 'server={{.Server.Version}} client={{.Client.Version}}'
docker ps                                           # the containers are still up
```

With `live-restore` (next section) a daemon restart does not stop the containers. Schedule it in a low-traffic window anyway.

## 4. Daemon configuration

File: [`recursos/docker/daemon.json`](recursos/docker/daemon.json) → `/etc/docker/daemon.json`.

```json
{
  "log-driver": "json-file",
  "log-opts": { "max-size": "10m", "max-file": "3" },
  "live-restore": true,
  "no-new-privileges": true
}
```

| Option | Effect |
|---|---|
| `log-opts max-size/max-file` | Each container keeps at most 3 × 10 MB of logs; without this, Docker logs fill the disk |
| `live-restore` | Containers stay alive while `dockerd` restarts or updates |
| `no-new-privileges` | No process in a container can gain privileges (`setuid`) |

Apply with `systemctl restart docker` and **recreate** existing containers: they inherit the logging configuration when created, not when restarted.

```bash
docker inspect <container> --format '{{.HostConfig.LogConfig}}'
```

### Hardened variant (reference server)

[`recursos/docker/daemon-hardened.json`](recursos/docker/daemon-hardened.json) adds:

| Option | Effect | Cost |
|---|---|---|
| `"icc": false` | Containers on the default `bridge` network cannot talk to each other | You must use Compose-defined networks |
| `"userns-remap": "default"` | `root` inside the container is an unprivileged uid on the host | Data moves to `/var/lib/docker/<uid>.<gid>/`; *bind mounts* must be readable by the remapped uid; a container on the `host` network or one that reads root's TLS keys needs `--userns host` (see [10](10-nginx-como-servicio-del-host.md)) |

`userns-remap` was not enabled on the new server to avoid complicating the Nginx *bind mounts*; it is the recommended improvement if there is time to test it.

## 5. The `docker` group equals `root`

Whoever can talk to `/var/run/docker.sock` can mount `/` inside a container and read or modify everything. Therefore:

- No person belongs to the `docker` group; administration is done as `root`.
- The only exception is the CI/CD account ([13](13-usuario-de-despliegue-y-cicd.md)), with a dedicated key, no forwarding and used only by the pipeline.
- Stricter alternatives: *rootless* Docker for the CI user, or *pull*-based deployment (a service on the server that polls the registry and updates itself) instead of SSH.

```bash
getent group docker      # only the CI account
```

## 6. Publishing ports

See [03](03-firewall-ufw.md): **always** `127.0.0.1:<port>:<port>`. Nginx is the only listener on 80/443.

```yaml
ports:
  - "127.0.0.1:18080:8080"   # correct
  # - "8080:8080"            # exposes the port to the Internet, bypassing ufw
```

## 7. Maintenance

```bash
docker system df                 # disk usage
docker image prune -f            # dangling images (the pipeline runs it)
docker image ls                  # review old tags
```

- Tag your own images with the commit SHA; `latest` only as an alias.
- For third-party images use specific version tags (`postgres:18-alpine`), not `latest`, unless you accept the risk of uncontrolled changes.
- Scan images periodically (`docker scout cves <image>` or `trivy image <image>`).

## 8. Verification

| Check | Expected result |
|---|---|
| `docker version` | Client and server on the same version from the official repo |
| `apt-cache policy docker.io` | `Candidate: (none)` |
| `docker info --format '{{.LiveRestoreEnabled}} {{.LoggingDriver}}'` | `true json-file` |
| `getent group docker` | Only the CI account |
| `ss -tlnp \| grep docker-proxy` | Everything on `127.0.0.1` |

Continue with [06 · Compiled Nginx image](06-imagen-nginx-clang.md).
