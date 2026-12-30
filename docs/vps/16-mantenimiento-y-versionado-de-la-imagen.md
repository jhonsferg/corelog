# 16 · Maintenance and versioning of the image

← [15 Verification and audit](15-verificacion-y-auditoria.md) · [Index](README.md)

**Goal:** keep the `nginx-clang` image and this documentation from falling behind: how each revision is versioned, how new dependency versions are detected, how to update and deploy without surprises, how to compile faster and which compiler limitations are worth knowing.

Files: [`recursos/nginx-image/`](recursos/nginx-image/): `Dockerfile` (current), `CHANGELOG.md`, `build.sh`, `smoke-test.sh`, `check-updates.sh`, `check-docs.sh`, `repro-clang.sh`.

## 1. Versioning scheme

Each image is tagged **`nginx-clang:<nginx version>-r<revision>`**:

| Part | Meaning |
|---|---|
| `<nginx version>` | The bundled nginx version (`1.31.9`) |
| `r<N>` | **Image revision**: goes up when something changes (dependencies, flags, modules, Dockerfile) with the **same** nginx version. It goes back to `r1` with each new nginx version |

Real examples: `1.31.6-r1` (original) → `1.31.9-r1` → `1.31.9-r2` → `1.31.9-r3` (current, adds `ngx_otel_module`).

Rules:

- **A published revision is not modified.** If something must change, bump `IMAGE_REVISION`.
- **Each revision is recovered from the git history**, so any published tag can be rebuilt.
- The `Dockerfile` in the folder is always that of the latest revision.
- Test revisions use a suffix (`r2-test`, `r2-ossl3.6.5`) and are neither archived nor deployed.
- The image carries OCI labels and `nginx-clang.revision`, `.nginx`, `.openssl`, `.zlib`, `.pcre2`, `.modsecurity`, `.llvm`: the version of each component of a running container can be queried with `docker image inspect`.
- Old tags are kept on the server **for at least one revision** so you can go back (section 7).

### Each Dockerfile declares its revision

Versions are in a single block of `ARG`s at the top of the Dockerfile (including `IMAGE_REVISION`), together with the SHA-256 of each download. It is the **single source of truth**: `check-updates.sh`, `check-docs.sh`, `build.sh` and the image labels read from there.

## 2. Keeping Dockerfile and documentation in sync

| Tool | What it does | When |
|---|---|---|
| [`check-updates.sh`](recursos/nginx-image/check-updates.sh) | Compares each pinned version with the latest published one (nginx, LLVM, CMake, Ninja, OpenSSL, PCRE2, zlib, libmaxminddb, Brotli, yajl, libxml2, ModSecurity, modules, pkgconf, ngx_brotli) and classifies `ok` / `PATCH` / `MINOR` / `MAJOR` | At least once a month, and whenever there is a security advisory |
| [`build.sh`](recursos/nginx-image/build.sh) | Builds, tags according to the Dockerfile, verifies and runs the functional test | On every change |
| [`smoke-test.sh`](recursos/nginx-image/smoke-test.sh) | 15 functional checks on a test nginx on high ports | Run by `build.sh`; also by hand before deploying |
| [`check-docs.sh`](recursos/nginx-image/check-docs.sh) | **Fails** if the version table of document 06 does not match the Dockerfile, if the `CHANGELOG` entry is missing or if `nginx-container` does not point to the current tag | Before opening the PR; ideally in CI |

```bash
cd docs/vps/recursos/nginx-image
./check-updates.sh                 # what is new?
./check-docs.sh                    # does the documentation match the Dockerfile?
```

`check-updates.sh` output at the time of writing (everything up to date; LLVM 23.1.6 exists but cannot be verified):

```
COMPONENT    PINNED   LATEST   STATUS  NOTE
nginx        1.31.9   1.31.9   ok      mainline (stable line: 1.30.7)
LLVM/Clang   23.1.5   23.1.5   ok      newest with a GPG .sig; 23.1.6 exists but has no .sig, so this build cannot verify it
OpenSSL      3.5.9    3.5.9    ok      newest patch of the 3.5 line; newest per line: … 3.5.9 3.6.5 4.0.3 4.1.0
zlib         1.4      1.4      ok
...
```

## 3. Version policy

| Component | Policy |
|---|---|
| **nginx** | Mainline (`1.31.x`) by default: gets fixes first. If stability is preferred, the stable branch (`1.30.x`) changes the pace of updates, not the security. Bump **as soon as there is a security advisory** |
| **OpenSSL** | Latest version of the **LTS** branch (3.5.x today). See "Why OpenSSL 3.5 and not a newer branch" |
| **zlib, PCRE2, libxml2, Brotli, libmaxminddb** | Latest stable version. A **major or minor** bump is tested with `smoke-test.sh` before adopting it (zlib 1.4 includes incompatible changes and security fixes; it was adopted after the test) |
| **ModSecurity, ModSecurity-nginx, headers-more, geoip2, ngx_brotli** | Latest release; ngx_brotli is pinned by *commit* (it publishes no versions) |
| **ngx_otel_module** | Latest tag of `nginxinc/nginx-otel`. When bumping it, also review the versions pinned in its `CMakeLists.txt` (gRPC, OpenTelemetry SDK): they change with the tag and are compiled in the `otel-grpc` stage |
| **LLVM/Clang** | Latest version **with a published GPG signature**. If a new version does not have one, it is not adopted until it can be verified (see section 6) |
| **CMake, Ninja, pkgconf** | Latest stable (build tools; not in the final image) |
| **Debian base** | The current stable release; the final image only copies glibc, libstdc++ and libgcc from packages fully updated at build time |

### Why OpenSSL 3.5 and not a newer branch

`check-updates.sh` shows the latest version of each OpenSSL branch. At the date of this document:

| Branch | Latest | Date | Builds with nginx 1.31.9 | `smoke-test.sh` | Rebuild |
|---|---|---|---|---|---|
| **3.5 (LTS)** | **3.5.9** | 2026-09-29 | Yes | 15/15 | (default) |
| 3.6 | 3.6.5 | 2026-09-29 | Yes | 15/15 | 52 s |
| 4.0 | 4.0.3 | 2026-09-29 | Yes | 15/15 | 52 s |
| 4.1 | 4.1.0 | 2026-10-23 | Yes | 15/15 | 57 s |

Reading the data:

- **No patch is missing.** 3.5.9 is the latest of its branch and was published the same day as the latest 3.6 and 4.0: that day's security fixes are in all of them.
- The newer branches **do work** with this image (they compiled and passed the full functional test, including TLS 1.3 with HTTP/2 and the TLS 1.0 rejections). Trying them is cheap: `./build.sh --build-arg OPENSSL_VERSION=4.1.0 --build-arg IMAGE_REVISION=r2-test` (~1 minute).
- The **LTS branch** is preferred because it receives fixes for longer and changes less between updates; a new branch (major version) may remove options and legacy behaviors that the functional test does not cover (ciphers, old certificates, old clients). Review the release notes and the capabilities of real clients before going to production.
- The decision belongs to the operator: changing is one line (`ARG OPENSSL_VERSION`), bumping `IMAGE_REVISION` and ~1 minute of compilation. This table must be reviewed every time a new branch appears or the LTS support date changes (check OpenSSL's support policy).

## 4. Update checklist

Follow this order. **Every step that touches the image touches the documentation too.**

1. **Detect.** `./check-updates.sh`. Read the release notes of what changes (security, incompatible changes). Do not apply `MAJOR` ones blindly.
2. **Branch.** `git checkout -b docs/nginx-image-<tag>` from `main`.
3. **Dockerfile.**
   - Change the `ARG` of each component.
   - If the component publishes no verifiable signature/checksum, **recompute and update its `*_SHA256`** (`curl -fsSL URL | sha256sum`).
   - Bump `IMAGE_REVISION` (`r2` → `r3`), or set it to `r1` if the nginx version changes.
4. **Build and test.** `./build.sh`: builds, verifies, runs `smoke-test.sh` (must give 15/15).
5. **Update the documentation.**
   - [`CHANGELOG.md`](recursos/nginx-image/CHANGELOG.md): new entry **on top** with date, tag and what changed from the previous one (separate security, versions, compilation, operation).
   - The version table and the tag in document [06](06-imagen-nginx-clang.md).
   - `recursos/scripts/nginx-container`: default value of `IMAGE`.
   - If flags, modules or stages change: document 06; if operation changes: [10](10-nginx-como-servicio-del-host.md).
6. **Check for drift.** `./check-docs.sh` must finish without `OUT OF DATE`.
7. **PR.** Commit and description in English, repository template, without attributions. Include in the description the `check-updates.sh` output, the `smoke-test.sh` result and the timings.
8. **Deploy** on each server (section 7) and **measure**: responses identical to the baseline and `nginx -V` with the new version. Note in the `CHANGELOG` which servers it was deployed on.

## 5. Building faster: what worked and what did not

Measurements on the production server (4 CPUs, 8 GB, cached toolchain image), comparing the previous design (serial stages, OpenSSL inside nginx) with the current one.

### What did speed things up

| Scenario | Before (r1) | Now (r2) | Improvement |
|---|---|---|---|
| Bump **only nginx** | ~80 s (nginx 74 s + sources) | **17 s** | ~4.7 times |
| Bump **OpenSSL** | ~165 s (invalidates all following layers of the serial stage) | 50 s | ~3.3 times |
| Bump **ModSecurity** | ~140 s | 82 s | ~1.7 times |
| Rebuild **all libraries** + nginx | ~165 s (serial) | **114 s** (parallel) | ~1.4 times |
| No layer cached at all (LLVM downloaded) | — | 212 s | — |
| **LLVM** step | 118 s (`.tar.xz`, 2.0 GB) | 25 s with cached download (`.tar.zst`, 1.2 GB); 52 s of download the first time | ~4.7 times |

(The "before" values are **estimates**: the sum of stage times in the log of the previous build, which was serial, counting the layers a version change invalidates. The "now" values are real wall-clock times measured with `--no-cache-filter` to force those stages to rebuild.)

What explains it, in order of importance:

1. **OpenSSL outside nginx, statically linked.** Previously each new nginx version recompiled OpenSSL. Now OpenSSL, PCRE2 and zlib live in their own stages that the layer cache reuses.
2. **Parallel stages.** `openssl`, `zlib`, `pcre2`, `maxminddb`, `yajl`, `libxml2` and `brotli` do not depend on each other; BuildKit runs them at once. The longest path becomes `modsecurity` (82 s) instead of the sum.
3. **LLVM as `.tar.zst`.** A 40 % smaller file and much faster decompression. Requires `zstd --long=31` (see section 6).
4. **BuildKit cache for the LLVM download** (`RUN --mount=type=cache`): changing an `ARG` no longer downloads 1.2 GB again.

### What barely helped: Ninja and Meson

Configure + compile of libxml2 (the largest CMake dependency) was measured, 4 CPUs, average of 3 runs:

| Tool | Time | Notes |
|---|---|---|
| CMake + Make (`-j4`) | 3.2 s | What was used |
| CMake + **Ninja** | 3.4 s | Difference within measurement noise |
| **Meson** + Ninja | 3.5 s | Requires installing `python3`, `meson` and `git` from `apt` (~8 s and tens of extra MB) just for this measurement |

**Conclusion:** the CMake libraries compile in seconds; the generator is not the bottleneck. The Dockerfile uses Ninja (`-G Ninja`) because it costs nothing and is the standard, **but it is not what speeds up the build**. Meson is not adopted: no other piece uses it (nginx, OpenSSL and ModSecurity have their own build systems) and it would add Python to the toolchain.

The really slow pieces (nginx with LTO ~15 s, OpenSSL ~50 s, libmodsecurity ~80 s) are not shortened by changing generators: they use their own `make`/autotools.

### Other options, not measured

| Option | Expected effect | Cost |
|---|---|---|
| Publish the `toolchain` stage as an image (e.g. on GHCR) and use it as a base | A clean machine or CI saves downloading LLVM and compiling pkgconf (~140 s) | Maintaining another image and its versioning |
| BuildKit cache in the registry (`--cache-to/--cache-from type=registry`) in CI | An ephemeral *runner* reuses layers | Configuring the pipeline |
| `ccache` with a BuildKit cache | Helps when the layer is invalidated but almost nothing changed | Complexity; the staged design already avoids most recompilations |
| Remove `-flto=thin` | Faster linking | Loss of runtime optimization; **not recommended** |

## 6. Known toolchain limitation: Clang without `libgcc-dev`

**Symptom.** With the LLVM downloaded from its project (not the `apt` one) on a Debian with only `libc6-dev`, any link fails even though Clang compiles the objects fine:

```
ld.lld: error: cannot open crtbeginS.o: No such file or directory
ld.lld: error: unable to find library -lgcc
ld.lld: error: unable to find library -lgcc_s
ld.lld: error: cannot open crtendS.o: No such file or directory
clang: error: linker command failed with exit code 1
```

And in C++:

```
/t.cpp:1:10: fatal error: 'iostream' file not found
```

**Cause.** The release LLVM only ships Clang, `lld` and their libraries; it does **not** include GCC's *runtime*, which Clang uses by default on Linux. Clang looks for a GCC installation in `/usr/lib/gcc/x86_64-linux-gnu/<N>/` and takes from there:

- `crtbeginS.o` and `crtendS.o` (startup and shutdown objects),
- `libgcc.a` and **`libgcc_s.so`** (the development symlink for `-lgcc_s`),
- `libstdc++.so` and the C++ headers.

On Debian those files are **not** in `libc6-dev` nor in the runtime packages (`libgcc-s1`, `libstdc++6`, which do ship `libgcc_s.so.1`, but **not** the unversioned link `.so`): they are in **`libgcc-<N>-dev`** and **`libstdc++-<N>-dev`**. That is why "a `.so` is missing": the development `libgcc_s.so`.

**Reproducing it and seeing the fix.** [`recursos/nginx-image/repro-clang.sh`](recursos/nginx-image/repro-clang.sh) starts a container with the `toolchain` stage, uninstalls those two packages, shows the errors, installs them again and checks that C and C++ link (takes about 6 s with the image cached):

```
== state B: remove the two development packages
linker symlink libgcc_s.so (needed by -lgcc_s)      : cannot access '/usr/lib/gcc/x86_64-linux-gnu/14/libgcc_s.so'
crtbeginS.o (startup object)                        : cannot access '/usr/lib/gcc/x86_64-linux-gnu/14/crtbeginS.o'
C   with lld      : ld.lld: error: cannot open crtbeginS.o: No such file or directory
== state C: install them again (the fix)
C   with lld : COMPILED_OK
C++ with lld : hello from libstdc++
files that come from the dev packages:
crtbegin.o crtbeginS.o crtbeginT.o crtend.o crtendS.o libgcc.a libgcc_s.so libstdc++.a libstdc++.so libstdc++exp.a libstdc++fs.a
```

**Adopted solution.** In the `toolchain` stage, only `libc6-dev`, `libgcc-<N>-dev` and `libstdc++-<N>-dev` are installed from `apt` (N = the distro's GCC version: 12 on Debian 12, 14 on Debian 13, parameterized with `ARG GCC_MAJOR`). They are the only use of `apt` in the toolchain because they define the system ABI and **cannot be replaced** by the downloaded LLVM. When changing Debian version, change `GCC_MAJOR` (and `gcc-<N>-base` in the `rootfs`).

**Alternative without GCC** (not adopted): use LLVM's own *runtime* (`compiler-rt`, `libunwind`, `libc++`) with `--rtlib=compiler-rt --unwindlib=libunwind --stdlib=libc++`. It avoids depending on the GCC packages, but forces compiling `libc++` and linking libmodsecurity (C++) against it, and everything else being consistent. More work and more risk of ABI incompatibility with the system libraries.

### Other toolchain peculiarities found while updating

- **`zstd` needs `--long=31` to open LLVM's `.tar.zst`.** Its *frames* use a 1 GB window and `tar --zstd` fails with `Window size larger than maximum: 1073741824 > 134217728`. The Dockerfile uses `zstd -d --long=31 -c … | tar -x`.
- **LLVM 23.1.6 does not publish `.sig`.** Since that version there are only Sigstore attestations (`.jsonl`); the build verifies the detached GPG signature, so it uses the latest one that has it (23.1.5). When a version without `.sig` is wanted, Sigstore verification must be added first (e.g. with `cosign`/`gh attestation verify`); verification must **not** be removed.
- **`set -e` does not stop on a `! command`.** A check written as `! llvm-readelf … | grep …` inside a `RUN set -eux` does **not** fail the build even if `grep` matches; use `if … ; then exit 1; fi`.

## 7. Deploying a new revision and rolling back

With the host service mode ([10](10-nginx-como-servicio-del-host.md)). The procedure was applied on **two servers**: the new one (migrated from Compose) and the reference one (from `1.31.6-r1` to `1.31.9-r2`, with 19 site names).

### Before touching the service

1. **Load the image** on the server (if built on another machine):
   ```bash
   ssh build 'docker save nginx-clang:1.31.10-r1' | ssh server 'docker load'
   ```
2. **Check configuration compatibility.** If the revision removed modules (`r2` does not compile DAV, FLV, MP4, `random_index`, `addition`, `autoindex`, SSI, FastCGI, SCGI or uwsgi), look for their directives in the **effective** configuration:
   ```bash
   nginx -T 2>/dev/null | grep -nE '^\s*(autoindex|ssi|fastcgi_|scgi_|uwsgi_|dav_methods|mp4|flv|random_index|add_before_body|add_after_body)' | grep -v '^\S*\s*#'
   # no output = the configuration uses none of them
   ```
   And check that the configuration's `load_module`s exist in the new image.
3. **Preflight with the real configuration**, without touching the service:
   ```bash
   NGINX_IMAGE=nginx-clang:1.31.10-r1 nginx-container test       # must end in "test is successful"
   ./smoke-test.sh nginx-clang:1.31.10-r1                         # functional test on high ports
   ```

### Switching with a baseline and automatic rollback

[`recursos/scripts/upgrade-nginx-image.sh`](recursos/scripts/upgrade-nginx-image.sh):

```bash
NEW=nginx-clang:1.31.10-r1 ./upgrade-nginx-image.sh
```

1. Reads the `server_name`s from the effective configuration and measures each site **twice** (HTTP, HTTPS and size): what changes between the two samples is dynamic content and only its status code is compared.
2. Saves a backup of the startup script and records listening ports, unknown SNI and an attack path.
3. Changes the tag in `nginx-container` and runs `systemctl restart nginx` (the unit validates the configuration before starting). Prints the outage.
4. **Compares everything with the baseline.** If **any** status code, stable size or extra check differs, it restores the previous script, restarts and ends with an error.
5. Checks that the `nginx` wrapper is first on `PATH`, `nginx -t`, `systemctl reload nginx`, the workers' user and the service status.

### Result on the reference server (`1.31.6-r1` → `1.31.9-r2`)

| Check | Result |
|---|---|
| Configuration with the new image (preflight) | Valid, unchanged (805 ModSecurity rules loaded) |
| 19 site names, HTTP and HTTPS | Identical to the baseline |
| Listening ports, unknown SNI, attack path | Identical |
| Outage | **2.4 s** |
| Workers | `www-data` |
| TLS | TLS 1.3, valid certificate; Brotli and gzip active; the `Server` header stays hidden |
| WAF | Still evaluates and records in the audit log |
| Per-site logs and console | Receive traffic; no new `emerg`/`alert`/`crit` |
| fail2ban, logrotate, `systemctl --failed` | Unchanged; 0 failed units |
| `certbot renew --dry-run` | The 12 simulated renewals pass (several certificates use the `nginx` *plugin*, which calls `nginx -V`, `-t` and `-s reload` through the wrapper) |

> **A `GET /` baseline is not enough.** It covers that the site answers, not each application's behavior. After the deployment a WebSocket, the WAF, TLS and compression were also tested. Two results looked like a regression and **were not**: a WebSocket returned 404 and an SQLi against an API returned 200. It was verified that (1) the backend answers the same **without nginx** (404 on `/ws`, 200 on the SQLi) and (2) that server's CRS uses an anomaly threshold of 10, so a single critical rule (5 points) does not block. Faced with such a difference, before blaming the image separate **what the application answers** from **what the WAF decides** and **what nginx does**.

### Rolling back

```bash
sed -i 's#nginx-clang:1.31.10-r1#nginx-clang:1.31.9-r2#' /usr/local/sbin/nginx-container
systemctl restart nginx
```

That is why **the previous image is not deleted** until the new one is checked and stable.

For a migration from Compose mode or a first start-up, the script [`migrate-nginx-to-host.sh`](recursos/scripts/migrate-nginx-to-host.sh) does the equivalent.

## 8. Verification

| Check | Expected |
|---|---|
| `./check-updates.sh` | Everything `ok` (or known and justified `MAJOR`s) |
| `./check-docs.sh` | No `OUT OF DATE` |
| `./build.sh` | `15 passed, 0 failed` |
| `docker image inspect nginx-clang:<tag> --format '{{json .Config.Labels}}'` | Revision and versions consistent with the table in document 06 |
| `nginx -V` on the server | The expected nginx and OpenSSL versions, `built by clang` |
| Site baseline before and after deploying | Identical |

## 9. Compiling `ngx_otel_module`: incidents and measurements

Revision `1.31.9-r3` (2026-11-28). Measured on a development machine with Docker Desktop (32 logical CPUs, 64 GB of assignable RAM; the build uses `nproc` in each step).

**Incidents found and their fixes** (all in the `otel-grpc` or `otel-module` stage, without touching the rest of the image):

| Symptom | Cause | Fix |
|---|---|---|
| `error: missing template argument list after a name prefixed by the template keyword` when compiling gRPC 1.49.4 | Clang 23 turns that diagnostic into an error by default, and that gRPC version's code violates it | `-Wno-missing-template-arg-list-after-template-kw -Wno-error` only in `CFLAGS`/`CXXFLAGS` of the `otel-*` stages; nginx keeps its flags |
| `'ngx_config.h' file not found` in the module | The `otel-grpc` `configure` runs without nginx and leaves `NGX_OTEL_NGINX_DIR` empty in the CMake cache | Pass `-DNGX_OTEL_NGINX_DIR` explicitly in `otel-module` |
| `'pcre2.h' file not found` | The nginx headers include PCRE2 from `$DEPS` | Copy `/opt/nginx-deps` from the `pcre2` stage and expose the headers with `CPATH` (does not change the flags of the already compiled gRPC) |
| `Shared library: [libcares.so.2]` | Debian's `libc-ares-dev` resolves c-ares as a shared library (`c-ares::cares`) | `libcares2` is added to the minimal file system (with its dpkg record). Forcing the static one would require patching gRPC's CMake |
| `dpkg-query: package 'libc-ares2' is not installed` | Debian 13's runtime package is called `libcares2` (`libc-ares2` is only the development name) | Fixed in `rootfs` |

**Measurements** (build with the LLVM and toolchain cache):

| Step | Time |
|---|---|
| `otel-grpc` stage (gRPC, protobuf, abseil, re2, SDK, OpenSSL with threads) + rest of the build, without that stage's cache | **428 s** wall clock (full rebuild of the module's dependencies) |
| Compilation of `ngx_otel_module.so` itself (`otel-module`) | a few seconds: 12.1 MB before `strip`, 9.9 MB after |

- Image size: **`nginx-clang:1.31.9-r3` 46.0 MB** against `1.31.9-r2` 31.7 MB.
- Maximum CPU usage during the build: not measured accurately; the build has no CPU or memory limit.

What to keep in mind when bumping the gRPC, OpenTelemetry or Clang version: Clang's diagnostic errors change between versions; if `otel-grpc` fails, start with the list above.

← Back to the [index](README.md)
