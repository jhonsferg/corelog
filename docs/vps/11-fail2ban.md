# 11 · fail2ban and permanent bans

← [10 Nginx as a host service](10-nginx-as-host-service.md) · [Index](README.md) · Next: [12 DNS and certificates](12-dns-and-tls-certificates.md)

**Goal:** attackers are blocked automatically: temporarily for a mistake or an excess, and **permanently** if they access private resources, use attack tools or reoffend.

## 1. How it fits together

```
Nginx ──writes──► access.log / error.log / attacks.log / geo_blocked.log
                              │
                       fail2ban reads and counts matches (filters) per IP
                              │ exceeds maxretry within findtime
                              ▼
                 banaction = ufw ──► REJECT rule in the firewall (all ports)
```

**Filters** (`filter.d/*.conf`) define which log line counts as an offense; **jails** (`jail.local`) decide which filter to watch, where, how many offenses they tolerate and how long the ban lasts.

## 2. Installation

```bash
apt-get install -y fail2ban
systemctl enable --now fail2ban
```

The `sshd` jail with `backend = systemd` needs `python3-systemd` (installed as a dependency on Debian 13).

## 3. Configuration

Files: [`resources/fail2ban/jail.local`](resources/fail2ban/jail.local) → `/etc/fail2ban/jail.local` and [`resources/fail2ban/filter.d/`](resources/fail2ban/filter.d/) → `/etc/fail2ban/filter.d/`.

### Default values

```ini
[DEFAULT]
ignoreip = 127.0.0.1/8 ::1 <YOUR_PUBLIC_IP>
bantime  = 1h
findtime = 10m
maxretry = 5
banaction = ufw
backend  = auto
```

- **`ignoreip`**: your administration IP must **always** be here (and that of any machine you run attack tests from and do not want banned). Without it, your own security test can lock you out.
- **`banaction = ufw`**: each ban is a ufw rule, with the comment `by Fail2Ban after N attempts against <jail>`, that blocks all ports for that IP.

### Server jails

| Jail | What it watches | Threshold | Duration |
|---|---|---|---|
| `sshd` | Failed attempts or suspicious connections (`mode = aggressive`) | 3 | 24 h |
| `nginx-404` | Excess of 404 responses from one IP (path probing) in `access.log` | 15 in 10 min | 1 h |
| `nginx-limit-req` | IPs exceeding rate limits (`limiting requests` in `error.log`) | 5 | 1 h |
| `nginx-modsec` | WAF blocks (`ModSecurity: Access denied`) | 5 in 10 min | 1 h |
| **`nginx-attack`** | **Access to private paths or scanners** (`attacks.log`) | **3 in 1 h** | **Permanent** |
| `nginx-geoblock` | IPs from disallowed countries that insist (`geo_blocked.log`) | 10 in 10 min | 1 day |
| **`recidive`** | **Any IP banned 3 times in a day** (watches the fail2ban log) | 3 in 1 d | **Permanent** |

`bantime = -1` means a ban with **no end date**.

### Custom filters

`nginx-attack.conf` — by construction, every line in `attacks.log` is already an attack attempt (the `map` in [07](07-nginx-configuration.md) only writes matches there):

```ini
[Definition]
failregex = ^<HOST> \[
ignoreregex =
```

`nginx-modsec.conf`:

```ini
[Definition]
failregex = \[client <HOST>\] ModSecurity: Access denied
ignoreregex =
```

`nginx-geoblock.conf`:

```ini
[Definition]
failregex = BLOCKED ip=<HOST> country=
ignoreregex =
```

`nginx-404.conf` — counts the 404s in `access.log` (`favicon.ico`, `robots.txt`, `apple-touch-icon` and `/.well-known/` are ignored):

```ini
[Definition]
failregex = ^<HOST> [] "(?:GET|POST|HEAD|PUT|DELETE|PATCH) [^"]*" 404 
ignoreregex = ^<HOST> [] "[A-Z]+ /(?:favicon.ico|robots.txt|apple-touch-icon[^ ]*|.well-known/[^ ]*)[ ?]
```

> **fail2ban removes the date before applying the expression.** The line `1.2.3.4 [21/Nov/2026:16:30:00 -0500] "GET /x HTTP/2.0" 404 …` becomes `1.2.3.4 [] "GET /x HTTP/2.0" 404 …`. An expression expecting `[[^]]+]` or the full date **never matches**. `nginx-attack` works because it only requires `^<HOST> [`.

> **Do not use the standard `nginx-botsearch` jail with a custom log format.** Its expression assumes Nginx's default format (`<HOST> - - [date] "GET /… " 404`); with a different `log_format` the jail is active but **inert**. This happened on the documented server and was detected by testing the filter against the real log. General rule: **every filter is tested with `fail2ban-regex` against the real log before being considered valid.**

### References from the previous server

[`filter.d/api-attacks-reference.conf`](resources/fail2ban/filter.d/api-attacks-reference.conf) and [`modsecurity-reference.conf`](resources/fail2ban/filter.d/modsecurity-reference.conf) are the variants used by the reference server (expressions over `error.log` for `/.env`, `phpunit`, `eval-stdin.php`, `owa/auth`…). It also has the jails `nginx-403` (more than 2 403 responses on sensitive paths in 5 min → 12 h), `nginx-4xx` (more than 20 4xx errors in 3 min → 30 min) and `global-attacks` (3 attacks in 5 min → 48 h). **They are not active on the new server**, which gets the same effect with the Nginx `map` and a single permanent jail.

## 4. Why a permanent ban

An IP that requests `/.env` or `/.git/config` or uses `sqlmap` **is not making a mistake**: in an application without those paths, no legitimate user requests them. Waiting an hour and letting it back only lets it keep probing. That is why the `nginx-attack` and `recidive` jails are permanent.

Risks and mitigations:

| Risk | Mitigation |
|---|---|
| A legitimate user requests a mapped path by mistake (e.g. a broken link to `/backup.sql`) | Threshold of **3** offenses in one hour, not 1 |
| Your administration IP gets banned after a test | `ignoreip`; or `fail2ban-client unban <IP>` |
| Shared IP (CGNAT, office) | One person with bad intentions bans everyone; watch bans and lift them if there are complaints |
| ufw rules pile up | Review periodically: `ufw status numbered \| grep -c Fail2Ban`; attacker IPs change over time |

## 5. Everyday commands

```bash
fail2ban-client status                       # active jails
fail2ban-client status nginx-attack          # banned IPs, total failures
fail2ban-client get nginx-attack bantime     # -1 = permanent
fail2ban-client set nginx-attack banip 203.0.113.9      # ban by hand
fail2ban-client unban 203.0.113.9            # lift a ban (in every jail)
fail2ban-client -t                           # validate the configuration before restarting
systemctl restart fail2ban                   # after editing jail.local or filters
```

Test a filter against a log line **without** activating it:

```bash
fail2ban-regex '1.2.3.4 [21/Nov/2026:15:50:17 -0500] "GET /.env HTTP/1.1" 444 host="x" ua="y"' \
  /etc/fail2ban/filter.d/nginx-attack.conf
# Lines: 1 lines, 0 ignored, 1 matched, 0 missed
```

> `fail2ban-regex` expects the **line as an argument** or a **log file**. Piping it through `stdin` with `-` is interpreted as the literal text `-` and gives `0 matched`, which looks like a filter failure and is not.

## 6. End-to-end test

From a machine that is **not in `ignoreip`** and inside the allowed country:

```bash
UA="Mozilla/5.0 Chrome/120"
for p in /.git/config /wp-login.php /backup.sql; do
  curl -s -o /dev/null -m 8 -A "$UA" -w "GET $p -> %{http_code}\n" https://api.example.com$p
done
# 000 000 000 (connection closed without a response)
```

On the server:

```bash
tail -3 /var/log/nginx/attacks.log                         # the three requests, status 444
fail2ban-client status nginx-attack                        # Currently banned: 1
ufw status | grep Fail2Ban                                 # REJECT <IP> # by Fail2Ban after 3 attempts…
```

And from the test machine, the next connection is refused (`connection refused`). **Then lift the test ban:**

```bash
fail2ban-client unban <TEST_MACHINE_IP>
ufw status | grep -c <TEST_MACHINE_IP>                     # 0
```

`nginx-404` was also verified: 18 requests to nonexistent paths from a machine in the allowed country returned 404 and the jail banned the IP (`nginx-404` rule in ufw); after lifting the ban the API answered again.

Verified on the documented server: the three requests were cut, the jail banned the IP permanently (`bantime -1`), the rule appeared in ufw and the IP stopped receiving responses. A `sqlmap` `User-Agent` was also cut and logged.

## 7. Adjustments

- **Stricter**: lower the `maxretry` of `nginx-attack` to 1–2 if the application has no ambiguous paths.
- **More lenient**: raise `findtime`, or change `bantime = -1` to `7d`.
- **New paths to block**: add them to the Nginx `map` ([07](07-nginx-configuration.md)); fail2ban counts them automatically because it reads `attacks.log`.
- **Notifications**: the `%(action_mwl)s` action sends an email with logs; for webhooks, use a custom action that calls `curl`.

## 8. Verification

| Check | Expected result |
|---|---|
| `fail2ban-client -t` | `OK: configuration test is successful` |
| `fail2ban-client status` | The 7 jails listed |
| `fail2ban-client get nginx-attack bantime` | `-1` |
| `fail2ban-client get sshd ignoreip` | Includes your IP |
| Test in section 6 | Ban and ufw rule; then lifted |

Continue with [12 · DNS and certificates](12-dns-and-tls-certificates.md).
