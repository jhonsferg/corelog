# 08 · WAF: ModSecurity + OWASP CRS

← [07 Nginx configuration](07-nginx-configuration.md) · [Index](README.md) · Next: [09 Anubis](09-anubis.md)

**Goal:** an active *Web Application Firewall* that inspects every request with the OWASP Core Rule Set rules, blocks attacks (SQL injection, XSS, traversal…) and leaves an auditable record.

## 1. Components

| Component | Where it lives | Who provides it |
|---|---|---|
| `libmodsecurity` 3.0.17 and the `ngx_http_modsecurity_module.so` connector | **Inside the image** | Compiled in [06](06-nginx-clang-image.md) |
| `modsecurity.conf` | `/etc/modsecurity/` on the host | [`resources/modsecurity/modsecurity.conf`](resources/modsecurity/modsecurity.conf) |
| OWASP CRS rules | `/usr/share/modsecurity-crs/` on the host | Downloaded from the CRS project (section 2) |
| Logs | `/var/log/modsec_audit.log`, `/var/log/modsecurity/` | Written by Nginx |

The image ships the engine, **not** the rules: they are mounted from the host and updated without rebuilding the image.

## 2. Install the CRS rules

Always use a **published release** (not a development branch):

```bash
CRS=v4.30.0     # see the latest at https://github.com/coreruleset/coreruleset/releases
cd /tmp && curl -fsSL "https://github.com/coreruleset/coreruleset/archive/refs/tags/$CRS.tar.gz" -o crs.tgz
tar xzf crs.tgz
mkdir -p /usr/share/modsecurity-crs
cp -a coreruleset-${CRS#v}/rules /usr/share/modsecurity-crs/rules
cp coreruleset-${CRS#v}/crs-setup.conf.example /usr/share/modsecurity-crs/crs-setup.conf
ls /usr/share/modsecurity-crs/rules | wc -l       # ~49 .conf/.data files
```

## 3. `modsecurity.conf`

```
SecRuleEngine On
SecAuditEngine RelevantOnly
SecAuditLogRelevantStatus "^(?:5|4(?!04))"
SecAuditLogParts ABCEFHZ
SecAuditLogType Concurrent
SecAuditLog "/var/log/modsec_audit.log"
SecAuditLogStorageDir "/var/log/modsecurity"
SecRequestBodyAccess On
SecRequestBodyLimit 13107200
SecRequestBodyNoFilesLimit 131072
SecRequestBodyLimitAction Reject
SecPcreMatchLimit 100000
SecPcreMatchLimitRecursion 100000
SecResponseBodyAccess Off
SecUploadDir /tmp
SecUploadKeepFiles Off
SecWebAppId "corelog-vps"
SecArgumentSeparator "&"
SecTmpDir /tmp
SecDataDir /tmp
Include /usr/share/modsecurity-crs/crs-setup.conf
Include /usr/share/modsecurity-crs/rules/*.conf
```

| Directive | Why |
|---|---|
| `SecRuleEngine On` | **Blocks**. `DetectionOnly` only logs (useful when deploying a new site) |
| `SecAuditEngine RelevantOnly` + `SecAuditLogRelevantStatus` | Audits only 5xx and 4xx responses (except 404): the log does not fill with normal traffic |
| `SecAuditLogParts ABCEFHZ` | Headers, request body, triggered rules… without the response body |
| `SecAuditLogType Concurrent` | One file per event in `/var/log/modsecurity/YYYYMMDD/` plus an index in `modsec_audit.log` |
| `SecRequestBodyLimit` 12.5 MB, `…NoFilesLimit` 128 KB | Cap on the inspected body; for uploads it must be ≥ Nginx's `client_max_body_size` |
| `SecResponseBodyAccess Off` | Responses are not inspected: less CPU and memory |
| `SecPcreMatchLimit*` | Keeps a pathological regular expression from consuming the CPU (ReDoS) |

> **Permissions.** Nginx *workers* run as `www-data` (`user www-data;` in `nginx.conf`): `modsec_audit.log` and `/var/log/modsecurity/` must belong to `www-data` (`640` and `750`). If they belong to `root`, the audit log stays silently empty. Without the `user` directive, workers are `nobody` and the owner must be `nobody:nogroup`. See [07](07-nginx-configuration.md).

## 4. How the CRS decides (anomaly scoring)

Each matching rule **adds points** to the request (critical 5, error 4, warning 3, notice 2). At the end of the request phase, if the total exceeds the threshold (`inbound_anomaly_score_threshold`, 5 by default), it is blocked with 403:

```
ModSecurity: Access denied with code 403 (phase 2). Matched "Operator `Ge' with parameter `5'
against variable `TX:BLOCKING_INBOUND_ANOMALY_SCORE' (Value: `20')
```

A single critical rule (for example, SQL injection) is enough; several minor matches can also reach the threshold.

### Paranoia level

In `crs-setup.conf`, `tx.blocking_paranoia_level` (1–4). **1** is used (the default): few false positives. Raising it to 2 widens detection at the cost of more false positives; only with testing and a period in `DetectionOnly`. The reference server uses level 2 in its alternative image.

## 5. Test that it blocks

From a machine in the allowed country (the server answers 403 before reaching the application):

```bash
UA="Mozilla/5.0 Chrome/120"
curl -s -o /dev/null -A "$UA" -w "%{http_code}\n" "https://api.example.com/?id=1%27%20OR%201=1--"      # 403 (SQLi)
curl -s -o /dev/null -A "$UA" -w "%{http_code}\n" "https://api.example.com/?q=%3Cscript%3Ealert(1)%3C/script%3E"  # 403 (XSS)
curl -s -o /dev/null -A "$UA" -w "%{http_code}\n" "https://api.example.com/api/v1/health"               # passes the WAF
```

See the event:

```bash
grep "ModSecurity" /var/log/nginx/error.log | tail -2          # also in `docker logs nginx`
tail -1 /var/log/modsec_audit.log                              # event index
ls /var/log/modsecurity/$(date +%Y%m%d)/                       # full detail
```

Verified on the server: 845 rules loaded (`rules loaded inline/local/remote: 0/845/0` at startup) and SQLi and XSS blocked with 403.

## 6. False positives: how to tune

After deploying a real application there will be legitimate requests that get blocked (forms with text, JSON with special characters, uploads…). Procedure:

1. **Reproduce** and find the event in the audit log: part `H` lists the rules (`[id "942100"]`).
2. **Choose the narrowest scope**: a specific path, a specific parameter; never disable the whole WAF.
3. **Write the exclusion** in your own file, with identifiers `1000000+` (reserved for users), and include it **after** the CRS rules:

```
# /etc/modsecurity/custom_exclusions.conf
# Remove rule 942100 only for the "q" parameter of the user search
SecRule REQUEST_URI "@beginsWith /api/v1/users/search" \
    "id:1000001,phase:1,pass,nolog,\
    ctl:ruleRemoveTargetById=942100;ARGS:q"

# Turn the engine off for one specific, trusted endpoint (last resort)
SecRule REQUEST_URI "@streq /api/v1/set-policy" \
    "id:1000002,phase:1,pass,nolog,ctl:ruleEngine=Off"
```

```
# at the end of modsecurity.conf
Include /etc/modsecurity/custom_exclusions.conf
```

> These examples are **templates**: the documented server has not needed any exclusion yet (there is no real traffic requiring one). Always validate with `nginx -t` and repeat the attack test in section 5.

4. Validate and reload: `nginx -t && systemctl reload nginx` (the unit already validates before reloading).
5. Repeat the request and confirm it passes **and that the attack in section 5 is still blocked**.
6. Leave a comment with the reason and date of each exclusion.

> `/etc/modsecurity` is mounted `:ro` and read at startup/reload. A new exclusion requires a `reload`.

## 7. Gradual rollout of a new site

1. `SecRuleEngine DetectionOnly` and `reload`.
2. Use the application normally for one or two weeks and review the rules that fire.
3. Exclude what is legitimate (section 6).
4. Switch to `SecRuleEngine On`.

## 8. Updating the CRS

```bash
# new version into a separate directory, compare and replace
mv /usr/share/modsecurity-crs /usr/share/modsecurity-crs.old
# …repeat section 2 with the new version…
nginx -t && systemctl reload nginx
# run the attacks in section 5; if anything fails: go back to .old and reload
```

Read the release notes: rule identifiers change and may invalidate your exclusions.

## 9. Integration with fail2ban

Every WAF block leaves a `ModSecurity: Access denied` line in `error.log`. The `nginx-modsec` jail bans for one hour anyone who accumulates 5 in 10 minutes, and `recidive` makes it permanent for repeat offenders ([11](11-fail2ban.md)).

## 10. Verification

| Check | Expected result |
|---|---|
| `docker logs nginx 2>&1 \| grep "rules loaded"` | `…0/845/0` (or the rule count of the version) |
| Test SQLi and XSS | `403` |
| Normal request | Passes (200/401/404 from the application, not 403) |
| `wc -l /var/log/modsec_audit.log` after a block | Grows |
| `ls -l /var/log/modsec_audit.log` | Owner `www-data` |

Continue with [09 · Anubis](09-anubis.md).
