# `nginx-clang` image changelog

Each image is tagged `nginx-clang:<nginx version>-r<revision>`. The **revision** (`r1`, `r2`, …) goes up when something in the image changes with the same nginx version (dependencies, flags, Dockerfile) and returns to `r1` with each new nginx version. The `Dockerfile` in this folder is always the current one. Earlier revisions are recovered from the git history.

How it is kept up to date: [16 · Image maintenance and versioning](../../16-mantenimiento-y-versionado-de-la-imagen.md).

Each entry is compared with the one immediately before it. Newest first.

---

## 1.31.9-r3 · 2026-11-28 · current (pending deployment)

File: [`Dockerfile`](Dockerfile). Changes from `1.31.9-r2`.

**New functionality**
- **ngx_otel_module 0.1.2** (OpenTelemetry, traces only, OTLP/gRPC), compiled as the dynamic module `/usr/lib/nginx/modules/ngx_otel_module.so` against the sources and `objs/` of the same nginx build (same configure flags). Source pinned by tag and SHA-256 of the archive. Its dependencies (gRPC 1.49.4, protobuf, abseil, re2, OpenTelemetry C++ 1.11.0) are downloaded and compiled by its CMake in a separate stage (`otel-grpc`), so bumping nginx does not recompile them.
- OpenSSL 3.5.9 is compiled a second time **with threads** for the module (gRPC is multithreaded); nginx's one remains without threads and unchanged. The symbols of those libraries stay local to the `.so` (`--exclude-libs,ALL`), so they do not interpose on nginx's OpenSSL.
- Package `libcares2` (c-ares, a gRPC runtime) added to the minimal file system, with its record in `status.d`.

**Unchanged**
- `nginx -V` is identical to `1.31.9-r2` (same modules, flags, `--with-compat`, paths), as are the entry point, the user and the existing modules.
- Only `ngx_otel_module.so`, `libcares` and its dpkg record are added (file system comparison of 2026-11-28).

**Operations and measurements**
- **46.0 MB** image (previously 31.7 MB): +14 MB, of which 9.9 MB is the module (stripped of unused symbols and sections) and 0.24 MB libcares.
- Rebuild with the LLVM and toolchain layer cache: **428 s** (the gRPC/OpenTelemetry dependency stage is the largest). For failed trial builds along the way see [16, section 9](../../16-mantenimiento-y-versionado-de-la-imagen.md).
- Module overhead and memory use: see [tracing](../../../trazabilidad.md).
- Site configuration does not change: the new directive is only active if the module is loaded with `load_module` and `snippets/otel.conf` is included (see [tracing](../../../trazabilidad.md)).

**Tested**
- `run.sh` in `deploy/vps/nginx/test` (production vhosts) passes with `r2` and with `r3` (with the `load_module` lines for the image's modules in the test `nginx.conf`, the same approach as the host).
- Isolated end to end (collector and Jaeger 2.20.0 from `deploy/compose/observability.yml`, echo server, nginx with the snippet): `traceparent` propagation and traces in Jaeger verified; see [tracing](../../../trazabilidad.md).

---

## 1.31.9-r2 · 2026-11-21 · previous (in production on the new server)

File: [`Dockerfile`](Dockerfile). Changes from `1.31.9-r1`.

**Security**
- **zlib 1.3.2 → 1.4.** Fixes an overflow in non-blocking `gzwrite()` (CVE-2026-85091) and two out-of-bounds writes in `inflateGetDictionary()` and `inflateSync()`. It is a minor version jump with incompatible changes that do not affect nginx (CMake/Windows, the `z_off_t` type, `deflateReset()`); checked with the functional test (`gzip`, `gunzip`).
- LLVM/Clang 23.1.3 → 23.1.5. 23.1.6 exists but no longer publishes a GPG signature, which this build verifies; the newest verifiable one is used.
- pkgconf 3.0.8 → 3.0.11; ngx_brotli `a71f931` → `53e0fb5` (only updates its Brotli submodule, which this build already replaces with 1.2.1).

**Faster build**
- Independent stages (OpenSSL, zlib, PCRE2, libmaxminddb, yajl, libxml2, Brotli) that BuildKit runs **in parallel**.
- OpenSSL, PCRE2 and zlib are compiled separately and **statically linked** into nginx: bumping nginx no longer recompiles OpenSSL. The build fails if the binary needs `libssl`, `libcrypto`, `libz` or `libpcre2`; today it only needs `libc.so.6` and `libcrypt.so.1`.
- LLVM is downloaded as `.tar.zst` (1.2 GB against 2.0 GB; the 1 GB window requires `zstd --long=31`) and the download is kept in a BuildKit cache.
- CMake generates for Ninja (Ninja 1.13.2, new, with a pinned SHA-256).
- Measurements (4 CPUs, cached toolchain layer): new nginx **17 s**; new OpenSSL 50 s; new ModSecurity 82 s; all libraries plus nginx 114 s; with no layer cache at all 212 s. The LLVM step went from 118 s to 25 s.

**Operations**
- OCI and `nginx-clang.*` labels with each component's version (`docker image inspect`).
- **31.7 MB** image (previously 33.1 MB).
- New: `build.sh` (builds, verifies, archives), `smoke-test.sh` (15 functional checks), `check-updates.sh` (versions against upstream), `check-docs.sh` (documentation against the Dockerfile) and `repro-clang.sh` (toolchain limitation, document 16).
- Deployed with the "Nginx as a host service" scheme ([10](../../10-nginx-como-servicio-del-host.md)): systemd unit, `/usr/local/sbin/nginx` wrapper, `www-data` workers. Measured outage: 1.5 s.
- **Also deployed on the reference server** (Debian 13, 19 site names) with `upgrade-nginx-image.sh`: the 19 sites, the listening ports, unknown SNI and the attack route answered as before; measured outage **2.4 s**; the real configuration validated with the new image without changes, because it used no directive from the removed modules; `certbot renew --dry-run` passed for the 12 certificates. `1.31.6-r1` remains loaded there for rollback.

**Tested and not adopted:** OpenSSL 3.6.5, 4.0.3 and 4.1.0 compile with nginx 1.31.9 and pass the 15 checks (50–57 s rebuild). The 3.5 LTS branch is kept by policy ([16](../../16-mantenimiento-y-versionado-de-la-imagen.md)); changing it is one line (`OPENSSL_VERSION`).

---

## 1.31.9-r1 · 2026-11-21

Changes from `1.31.6-r1`. First rebuild on the new server; already replaced.

**Security**
- **nginx 1.31.6 → 1.31.9.** 1.31.9 (2026-11-18) fixes several vulnerabilities: a buffer overflow in a worker (CVE-2026-125283), an HTTP/2 flow control window overflow (CVE-2026-123007), *use-after-free* in HTTP/2 and HTTP/3 with few `worker_connections` (CVE-2026-123633, CVE-2026-121810), in `resolver` (CVE-2026-123634), in the mail proxy (CVE-2026-113425) and in `stream`.
- Every downloaded source is **pinned by SHA-256**, in addition to the GPG signatures (LLVM, nginx) and official checksums (OpenSSL, CMake, ModSecurity, libxml2) that were already verified.
- Modules that a proxy-only server does not use are no longer compiled: DAV, FLV, MP4, `random_index`, `addition`, `autoindex`, SSI, FastCGI, SCGI and uwsgi.

**Versions and base**
- Image and file system base: Debian 12 → **Debian 13** (glibc 2.41, GCC 14).
- CMake 4.4.4 → 4.5.1; Brotli 1.2.0 → 1.2.1; headers-more 0.40 → 0.42.
- Same compiler (LLVM 23.1.3) and same serial stage design. 33.1 MB.

---

## 1.31.6-r1 · October 2026

- nginx 1.31.6 on Debian 12, LLVM 23.1.3, OpenSSL 3.5.9, ModSecurity 3.0.17. 46.3 MB.
- Serial build, with OpenSSL, PCRE2 and zlib inside the nginx build itself.
