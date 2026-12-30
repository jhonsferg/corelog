# 06 · Compiled Nginx image (`nginx-clang`)

← [05 Docker](05-docker.md) · [Index](README.md) · Next: [07 Nginx configuration](07-nginx-configuracion.md)

**Goal:** build a **minimal, reproducible and verifiable** Nginx image that includes the security modules (ModSecurity, GeoIP2, headers-more, Brotli) compiled from the original sources with Clang/LLVM.

- Current Dockerfile: [`recursos/nginx-image/Dockerfile`](recursos/nginx-image/Dockerfile). Published revisions are kept in the git history and described in the [`CHANGELOG`](recursos/nginx-image/CHANGELOG.md).
- Current tag: **`nginx-clang:1.31.9-r3`** (includes `ngx_otel_module`, see [section 12](#12-opentelemetry-module-ngx_otel_module)) (`<nginx version>-r<revision>`; the versioning scheme is in [16](16-mantenimiento-y-versionado-de-la-imagen.md)).
- Origin: the first version (`1.31.6-r1`) comes from the `warlay` project (`tools/nginx-image/`) and ran on the reference server. The current revision was **rebuilt on the new server** (Debian 13), with updated dependencies and a faster build design, and **was deployed on both servers** (the new one and the reference one).

## 1. Why compile it

| Official `nginx` image | This image |
|---|---|
| No ModSecurity, GeoIP2 or headers-more | All included as dynamic modules |
| Based on a full distro (shell, apt, utilities) | No shell, no package manager: what is not there cannot be exploited |
| The distro's OpenSSL, PCRE and zlib | Recent versions, downloaded from their projects, verified and statically linked |
| Compiled with GCC and generic flags | Clang with LTO, `FORTIFY_SOURCE=3`, `RELRO`/`now`, stack protector |
| All of nginx's modules | Without those a proxy-only server does not use (DAV, FLV, MP4, autoindex, SSI, FastCGI…) |
| ~190 MB | **~32 MB** (`1.31.9-r2`); **~46 MB** with the OpenTelemetry module (`1.31.9-r3`) |

The cost: it has to be rebuilt for every security patch of Nginx, OpenSSL, zlib or its dependencies. See [16](16-mantenimiento-y-versionado-de-la-imagen.md).

## 2. Build architecture

The Dockerfile is a **graph of stages** that BuildKit runs in parallel when they do not depend on each other:

```
                        ┌─► openssl ─────────┐
                        ├─► zlib ────────────┤
                        ├─► pcre2 ───────────┼──────────────┐
 debian:13 ─► toolchain ├─► maxminddb ───────┤              ▼
 (LLVM, CMake,          ├─► yajl ────────────┼─► modsecurity ─► nginx ─► /out
  Ninja, pkgconf)       ├─► libxml2 ─────────┘                   ▲        │
                        ├─► brotli (ngx_brotli) ─────────────────┤        ▼
                        └─► srcs (nginx + modules) ──────────────┘     runtime
 debian:13 ─► rootfs (glibc, libstdc++, dpkg status) ────────────────► (scratch)
```

| Stage | Contents |
|---|---|
| `toolchain` | LLVM/Clang, CMake and Ninja downloaded from their projects (not from `apt`); `pkgconf` compiled. Only the glibc headers and GCC development libraries (`libgcc-14-dev`, `libstdc++-14-dev`) come from `apt`: Clang links against them by default. **Do not remove them**: see [16, section 6](16-mantenimiento-y-versionado-de-la-imagen.md#6-known-toolchain-limitation-clang-without-libgcc-dev) |
| `openssl`, `zlib`, `pcre2`, `maxminddb`, `yajl`, `libxml2` | Each library in its own stage, installed only in `/opt/nginx-deps` |
| `brotli` | `ngx_brotli` with Brotli recompiled from the pinned version |
| `srcs` | Sources of nginx and third-party modules, downloaded and verified |
| `modsecurity` | `libmodsecurity` as a shared library with its dependencies static |
| `otel-grpc` | Dependencies of `ngx_otel_module`: gRPC, protobuf, abseil, re2 and the OpenTelemetry SDK (downloaded and compiled with the module's CMake), OpenSSL **with threads** and c-ares. It does not depend on nginx: its own cache |
| `nginx` | Gathers everything, compiles nginx and its modules, **checks static linking** |
| `otel-module` | Compiles `ngx_otel_module.so` against the tree and `objs/` of the `nginx` stage (same configure flags) |
| `rootfs` | Minimal file system with only the libraries the binaries load |
| `runtime` | `FROM scratch`: copies `rootfs` + the compiled binaries |

Measured advantages (4 CPUs, see [16, section 5](16-mantenimiento-y-versionado-de-la-imagen.md#5-building-faster-what-worked-and-what-did-not)): bumping **only nginx** takes **17 s** (previously ~80 s, because OpenSSL was recompiled inside nginx), bumping OpenSSL 50 s, ModSecurity 82 s, and all libraries together 114 s.

## 3. Versions

The **Dockerfile is the single source of truth**: every version is an `ARG` in its header. This table is checked against it with [`check-docs.sh`](recursos/nginx-image/check-docs.sh) (it fails if it drifts) and compared with published versions with [`check-updates.sh`](recursos/nginx-image/check-updates.sh).

| Component | Version | How it is verified |
|---|---|---|
| Nginx | 1.31.9 | GPG signature (`.asc`) with the nginx.org maintainers' keys, and SHA-256 |
| LLVM/Clang | 23.1.5 | GPG signature with the `releases.llvm.org` keys (`.tar.zst` file) |
| CMake | 4.5.1 | SHA-256 published by Kitware |
| Ninja | 1.13.2 | Pinned SHA-256 |
| pkgconf | 3.0.11 | Pinned SHA-256 |
| OpenSSL | 3.5.9 | SHA-256 published in the release (3.5 LTS branch) |
| PCRE2 | 10.49 | Pinned SHA-256 |
| zlib | 1.4 | Pinned SHA-256 |
| libmaxminddb | 1.14.1 | Pinned SHA-256 |
| Brotli | 1.2.1 | Pinned SHA-256 |
| yajl | 2.1.0 | Pinned SHA-256 |
| libxml2 | 2.15.4 | SHA-256 published by GNOME |
| ModSecurity (libmodsecurity) | 3.0.17 | SHA-256 of the release |
| ModSecurity-nginx | 1.0.4 | Pinned SHA-256 |
| headers-more-nginx-module | 0.42 | Pinned SHA-256 |
| ngx_http_geoip2_module | 3.4 | Pinned SHA-256 |
| ngx_brotli | 53e0fb5 (commit) | Pinned SHA-256 |
| ngx_otel_module (OpenTelemetry) | 0.1.2 | Tag of the `nginxinc/nginx-otel` repository and SHA-256 of the file; gRPC 1.49.4 and SDK 1.11.0 pinned by commit in its CMake |

**Two levels of verification.** GPG signature or checksum published by the project itself (authenticity) where it exists; SHA-256 pinned in the Dockerfile for the rest (immutability: if the file changes upstream, the build fails). A pinned hash does **not** prove the file was legitimate when pinned; it proves it did not change afterwards.

The image's OCI and `nginx-clang.*` labels carry the version of each main component:

```bash
docker image inspect nginx-clang:1.31.9-r3 --format '{{range $k,$v := .Config.Labels}}{{$k}}={{$v}}{{println}}{{end}}'
```

## 4. Compile flags

```
--with-cc=clang
--with-cc-opt="-O2 -flto=thin -fstack-protector-strong -D_FORTIFY_SOURCE=3 -fPIC -Wformat -Werror=format-security -I$DEPS/include"
--with-ld-opt="-fuse-ld=lld -flto=thin -Wl,-z,relro -Wl,-z,now -fPIC -L$DEPS/lib -Wl,-rpath,/opt/modsecurity/lib"
--with-pcre-jit
```

| Flag | Purpose |
|---|---|
| `-flto=thin` | Cross-module optimization with less link time |
| `-fstack-protector-strong` | Detects stack overflows |
| `-D_FORTIFY_SOURCE=3` | Runtime checks of memory/string functions |
| `-Wformat -Werror=format-security` | Turns format errors into build failures |
| `-Wl,-z,relro -Wl,-z,now` | GOT table read-only after startup (anti-overwrite) |
| `-fPIC` | Required for dynamic modules |
| `-I/-L $DEPS` | Nginx finds OpenSSL, PCRE2 and zlib **already compiled** (static) in `/opt/nginx-deps` |
| No `-march=native` | The image runs on any x86-64 CPU |

OpenSSL is compiled with `no-shared no-threads no-tests no-docs no-ssl3 no-weak-ssl-ciphers` (the same options nginx would use with its bundled OpenSSL), PCRE2 with JIT, and all three are **statically linked**. The build **fails** if the binary needed any shared library other than glibc's:

```
Shared library: [libc.so.6]
Shared library: [libcrypt.so.1]
```

### Nginx modules

Built in: `http_ssl`, `http_v2`, `http_realip`, `http_stub_status`, `http_auth_request` (needed for Anubis), `gzip_static`, `gunzip`, `sub`, `slice`, `secure_link`, `stream_ssl`, `stream_ssl_preread`, `stream_realip`, with `--with-threads --with-file-aio --with-pcre-jit`.

**Not compiled**, on purpose: `http_dav`, `http_flv`, `http_mp4`, `http_random_index`, `http_addition`, `autoindex`, `ssi`, `fastcgi`, `scgi` and `uwsgi`. A proxy-only server does not use them and each one is attack surface. **If an application needs them, add them to `configure` and bump the revision.**

Dynamic (in `/usr/lib/nginx/modules/`):

| `.so` file | Role |
|---|---|
| `ngx_http_modsecurity_module.so` | WAF (ModSecurity v3) |
| `ngx_http_geoip2_module.so` | Country by IP (GeoLite2 database) |
| `ngx_stream_geoip2_module.so` | The same for TCP/UDP traffic |
| `ngx_http_headers_more_filter_module.so` | Remove/write headers (e.g. hide `Server`) |
| `ngx_http_brotli_filter_module.so`, `ngx_http_brotli_static_module.so` | Brotli compression |
| `ngx_stream_module.so` | TCP/UDP proxy |
| `ngx_otel_module.so` | OpenTelemetry traces (OTLP/gRPC, traces only). See [section 12](#12-opentelemetry-module-ngx_otel_module) and [traceability](../trazabilidad.md) |

Paths fixed in the binary: `--conf-path=/etc/nginx/nginx.conf`, `--http-log-path=/var/log/nginx/access.log`, `--error-log-path=stderr`, `--pid-path=/run/nginx.pid`, `--modules-path=/usr/lib/nginx/modules`, temporary files in `/var/lib/nginx/*`.

`--error-log-path=stderr` means that, **without** an explicit `error_log` directive, errors go to the console. In [07](07-nginx-configuracion.md) they are written to a file **and** to the console.

## 5. libmodsecurity

It is compiled as a shared library with its dependencies statically linked (PCRE2, yajl, libxml2), so the runtime only needs `libstdc++`:

```
./configure --prefix=/opt/modsecurity --with-pcre2 --with-yajl --with-libxml \
  --without-lua --without-curl --without-geoip --without-maxmind --without-lmdb --without-ssdeep
```

- Lua, curl, ssdeep and LMDB are left out: features the CRS rules do not need and that are extra surface.
- `-Wl,-rpath,/opt/modsecurity/lib` in Nginx makes it find the library without touching `LD_LIBRARY_PATH`.
- `unicode.mapping` is copied to `/opt/modsecurity/`.

## 6. Minimal file system (`rootfs` stage)

The final image is `FROM scratch`. A `rootfs` is built with:

- The libraries the binaries actually load: `libc6`, `libcrypt1`, `libgcc-s1`, `libstdc++6`, `gcc-14-base`, `libcares2` (c-ares runtime for `ngx_otel_module`), copied from **fully updated** Debian 13 packages (prior `apt-get upgrade`).
- A record per package in `/var/lib/dpkg/status.d/` (as *distroless* images do): vulnerability scanners (Trivy, Grype, Scout) keep seeing and reporting those libraries even though there is no `apt`.
- Minimal `passwd`/`group` (`root`, `www-data`, `nobody`) with shell `/sbin/nologin`.
- Working directories `/var/lib/nginx/*` owned by `www-data` (uid 33).
- **No** shell, package manager, system OpenSSL or `tzdata`: the time is inherited by mounting the host's `/etc/localtime`.
- **No glibc `gconv` modules**, on purpose: `libxml2` handles UTF-8/16, Latin-1 and ASCII natively, and removing `iconv` eliminates denial-of-service paths reachable with exotic encodings declared in XML bodies.

Operational consequences:

| You want to… | Do this |
|---|---|
| Get into the container | There is no shell. Use `nginx -t`, `nginx -s reload`, `nginx -V` (host wrapper, [10](10-nginx-como-servicio-del-host.md)) or `docker exec nginx nginx …` |
| See modules and version | `nginx -V` |
| Validate a new configuration | `nginx-container test` (with the service's image) or `NGINX_IMAGE=nginx-clang:NEW nginx-container test` |
| Use CRS, the GeoIP database, `mime.types`, certificates | Mount them from the host (they are not in the image) |
| Unprivileged workers | `user www-data;` in `nginx.conf` (uid 33, same as in the image and on the Debian host) |

## 7. Building

Build machine requirements: Docker with BuildKit, Internet access and several free GB. The first time it downloads LLVM (1.2 GB); afterwards it stays in a BuildKit cache.

```bash
cd docs/vps/recursos/nginx-image
./build.sh                                  # builds, tags, verifies, tests and archives
./build.sh --build-arg OPENSSL_VERSION=3.6.5 --build-arg IMAGE_REVISION=r2-test    # test variant
```

`build.sh` derives the tag from the Dockerfile itself (`nginx-clang:<NGINX_VERSION>-<IMAGE_REVISION>`), saves the log in `build-<tag>.log`, **verifies** the image and runs the **functional test**.

Manual equivalent: `docker build -t nginx-clang:1.31.9-r3 .`

### Verifying the image

```bash
docker run --rm --entrypoint /usr/sbin/nginx nginx-clang:1.31.9-r3 -V
#  nginx version: nginx/1.31.9
#  built by clang 23.1.5 (...)
#  built with OpenSSL 3.5.9 ...

c=$(docker create nginx-clang:1.31.9-r3)
docker export "$c" | tar -t | grep -E 'usr/lib/nginx/modules/|opt/modsecurity/lib|usr/sbin/nginx'
docker export "$c" | tar -t | grep -cE '^(bin|usr/bin)/(sh|bash)$'     # 0: no shell
docker rm "$c"
```

Verified result for `1.31.9-r2`: seven `.so` modules, `libmodsecurity.so.3.0.17`, no `sh`, 31.7 MB. For `1.31.9-r3`: eight `.so` modules (adds `ngx_otel_module.so`), the same `libmodsecurity` and `libcares.so.2`, no `sh`, 46.0 MB.

### Functional test (`smoke-test.sh`)

[`recursos/nginx-image/smoke-test.sh`](recursos/nginx-image/smoke-test.sh) starts a **test** nginx on high loopback ports (18998 and 18999), with its own minimal configuration, so it can run next to the production service without touching it:

```bash
./smoke-test.sh nginx-clang:1.31.9-r3 /etc/nginx/geoip/GeoLite2-Country.mmdb
```

| Check | What it exercises |
|---|---|
| Startup and HTTP response | Minimal configuration and loaded modules |
| `Server` rewritten | headers-more |
| `gzip` response and body | zlib (compression) |
| `br` response | Brotli |
| `.gz` stored on disk served decompressed | `gunzip` + `gzip_static` (zlib, decompression) |
| Request matching an own rule → 403 / normal request → 200 | ModSecurity |
| TLS 1.3 + HTTP/2, TLS 1.2 accepted, TLS 1.0 rejected | OpenSSL |
| Workers as `www-data` | Privileges |
| Country header present | GeoIP2 database |
| No `emerg`/`alert`/`crit` in the log; no shell | Stability and surface |

Result of the current revision: **15 of 15**.

## 8. Moving the image between servers (without recompiling)

The image is self-contained (it ships its own glibc), so it **does not depend on the host operating system**: `1.31.6-r1` (built on Debian 12) ran on a Debian 13 server, and `1.31.9-r2` (Debian 13) runs on two Debian 13 servers. Running a Debian 13 image on a Debian 12 host has not been tested.

```bash
ssh source 'docker save nginx-clang:1.31.9-r3' | ssh target 'docker load'
```

Also with a file (`docker save -o nginx.tar` / `docker load -i nginx.tar`) or a private registry (GHCR). After loading it, **verify by content, not by ID**: the ID may differ depending on each Docker's image store; what is reliable is `nginx -V`, the labels and the size.

## 9. Keeping the image up to date

Full procedure, version policy and checklist in **[16 · Maintenance and versioning of the image](16-mantenimiento-y-versionado-de-la-imagen.md)**. Summary:

1. `./check-updates.sh` compares each component with upstream.
2. Change the `ARG`s (and their SHA-256), bump `IMAGE_REVISION`.
3. `./build.sh` builds, tests and archives.
4. Update `CHANGELOG.md` and the table in section 3; `./check-docs.sh` confirms they match.
5. Deploy with `NGINX_IMAGE=… nginx-container test` and `systemctl restart nginx` ([10](10-nginx-como-servicio-del-host.md)).

## 10. Alternative image of the same family (`nginx-template`)

The source project has another, older image, `tools/nginx-template/`, **which is not the one in this document**:

| | `nginx-clang` (this guide) | `nginx-template` |
|---|---|---|
| Base | `scratch` (minimal Debian rootfs) | Alpine 3.20 |
| Nginx / OpenSSL / ModSecurity | 1.31.9 / 3.5.9 / 3.0.17 | 1.30.3 / 3.6.1 / 3.0.14 |
| Compiler | Clang + LTO | GCC, `-march=native` |
| CRS rules | From the host (mounted) | Inside the image (CRS 4.23 *minimal*) |
| Configuration | Mounted from the host | Templates + `envsubst` at startup (`MODSEC_*`, `GEOIP_*` variables) |
| Extras | — | OpenTelemetry module, `tini`, `HEALTHCHECK` |
| Size | Much smaller | Larger (dozens of `apk` packages) |
| Recommended use | Server with several sites, configuration and rules managed on the host | Self-contained container parameterized by environment variables |

This repository uses `nginx-clang` because of size, attack surface and because rules and configuration are updated without rebuilding the image.

## 12. OpenTelemetry module (`ngx_otel_module`)

Since `1.31.9-r3` the image ships nginx's official tracing module (`nginxinc/nginx-otel`, release v0.1.2, Apache-2.0): it exports over OTLP/gRPC and propagates W3C `traceparent`. Traces only: no metrics or logs. Full path, headers, sampling and measurements in [traceability](../trazabilidad.md).

- **Compilation.** Done with the same sources and configure flags as the nginx binary (the `otel-module` stage uses its `objs/`). Its dependencies (gRPC 1.49.4, protobuf, abseil, re2, OpenTelemetry C++ 1.11.0) are the ones pinned by the module's CMake; the `otel-grpc` stage compiles them in its own cache. OpenSSL is compiled **again with threads** only for the module, because gRPC is multithreaded and nginx carries OpenSSL without threads; the symbols of those libraries stay local to the `.so`, so they do not interpose with nginx's OpenSSL.
- **Runtime dependencies.** `ldd`-equivalent on the `.so`: `libc.so.6`, `libm.so.6`, `libgcc_s.so.1`, `libstdc++.so.6` and `libcares.so.2`. The first three were already in the image; `libcares2` (Debian) is added to the minimal file system. The build fails if the `.so` needs shared OpenSSL, zlib, PCRE2, gRPC, protobuf, abseil or re2.
- **Size.** `ngx_otel_module.so` weighs 9.9 MB once stripped (12.1 MB before `strip`). The image goes from 31.7 MB to 46.0 MB.
- **Activation.** Nothing changes until the module is loaded and `deploy/vps/nginx/snippets/otel.conf` is included in the `http` block. `nginx -V` of `r3` is identical to that of `r2`.
- **Subrequests.** `auth_request` subrequests (Anubis) **do not create their own spans**: checked with an `auth_request` reaching the same upstream (a single trace per client request).
- **Not verified**: ModSecurity with real rules, real Anubis, and the build Windows' HTTP/2 and TLS (see [traceability](../trazabilidad.md#7-what-is-not-verified)).

## 11. Known limitations

- No shell: debugging is done with `nginx -t`/`-V`, logs and mounts.
- No `HEALTHCHECK` (there is no `wget`/`curl`); it is supervised from outside ([14](14-backups-monitoreo-y-alertas.md)).
- For components without a published signature, the pinned SHA-256 detects later changes but does not prove original authenticity (section 3).
- LLVM 23.1.6 and later do not publish the GPG signature this build verifies: the most recent one that has it is used (see [16](16-mantenimiento-y-versionado-de-la-imagen.md)).
- Rebuilding is your own responsibility: there is no automatic update; plan periodic reviews.
- Modules not compiled (section 4) must be added by hand if an application needs them.
- `ngx_otel_module` drags gRPC in: it is the largest and slowest component to compile (section 12). If an application does not need traces, the module can be removed without touching anything else (it is not loaded).

Continue with [07 · Nginx configuration](07-nginx-configuracion.md).
