# 12 · DNS, Cloudflare and TLS certificates

← [11 fail2ban](11-fail2ban.md) · [Index](README.md) · Next: [13 Deployment user and CI/CD](13-usuario-de-despliegue-y-cicd.md)

**Goal:** point the domain and all its subdomains to the VPS with *wildcard* records, and get a **single wildcard certificate** from Let's Encrypt with automatic renewal, so new subdomains can be created without issuing anything else.

## 1. Cloudflare CLI (`cf`)

Cloudflare's official CLI (in beta when this was written), covering DNS, zones and tokens.

```bash
npm install --global cf@latest
cf --version
cf auth login          # opens the browser: a person authenticates, not a script
cf zones list          # confirms the domain appears
```

Commands are discovered by describing the task (`cf cli search "create a DNS record"`); do not include domains or identifiers in those searches.

## 2. DNS records

For `app.example.com` and `api.app.example.com` (two levels) you need **two** wildcards: a `*` covers only **one** level.

| Record | Type | Content | Covers |
|---|---|---|---|
| `example.com` | A | `<VPS_IP>` | The root domain |
| `*.example.com` | A | `<VPS_IP>` | `app.example.com`, `other.example.com`… |
| `*.app.example.com` | A | `<VPS_IP>` | `api.app.example.com`, `x.app.example.com`… |

```bash
for n in "example.com" "*.example.com" "*.app.example.com"; do
  cf dns records create --zone example.com --body \
    "{\"type\":\"A\",\"name\":\"$n\",\"content\":\"<VPS_IP>\",\"ttl\":300,\"proxied\":false,\"comment\":\"VPS\"}"
done
cf dns records list --zone example.com
```

If there is global IPv6, add equivalent `AAAA` records **only** if Nginx and the firewall have been tested with IPv6 (Nginx already listens on `[::]`).

### Cloudflare proxy (orange cloud) or DNS only (grey)?

| | DNS only (`proxied: false`) — used | With proxy |
|---|---|---|
| Server IP | Public | Hidden behind Cloudflare |
| Certificate | The server's (Let's Encrypt) | Cloudflare terminates TLS; the server can keep its certificate |
| Visitor's real IP | `$remote_addr` directly | `real_ip` must be configured with Cloudflare's ranges, or GeoIP and fail2ban will see Cloudflare IPs |
| Second-level subdomains | Covered by your own certificate | Cloudflare's free universal certificate does not cover `*.app.example.com` |

We started with DNS only for simplicity. Moving to the proxy is a decision to take together with `real_ip` and a ufw that accepts only Cloudflare's ranges.

## 3. Least-privilege API token

Certbot needs to create and delete `TXT` records (`_acme-challenge`). Do **not** use the global key: create a token limited to **one zone** with two permissions.

```bash
cf user tokens permission-groups list | grep -B1 -A1 -E '"name": "(DNS Write|Zone Read)"'   # get the IDs

ZID=<ZONE_ID>      # cf zones list --name example.com
cf user tokens create --body "{
  \"name\": \"certbot-vps\",
  \"policies\": [{
    \"effect\": \"allow\",
    \"resources\": {\"com.cloudflare.api.account.zone.$ZID\": \"*\"},
    \"permission_groups\": [{\"id\": \"<DNS_WRITE_ID>\"}, {\"id\": \"<ZONE_READ_ID>\"}]
  }]
}"
```

The response contains the token **only once**. Send it straight to the server without leaving it in the history or displaying it:

```bash
install -d -m 700 /root/.secrets
umask 077
cat > /root/.secrets/cloudflare.ini <<'EOF'
dns_cloudflare_api_token = <CLOUDFLARE_TOKEN>
EOF
chmod 600 /root/.secrets/cloudflare.ini
```

Template: [`recursos/certbot/cloudflare.ini.example`](recursos/certbot/cloudflare.ini.example). The token does not expire by default: write down a rotation date and, if possible, set `expires_on` when creating it. If compromised, it can be revoked from the dashboard or with `cf` without affecting anything else.

## 4. Wildcard certificate

```bash
apt-get install -y certbot python3-certbot-dns-cloudflare

certbot certonly --dns-cloudflare \
  --dns-cloudflare-credentials /root/.secrets/cloudflare.ini \
  --dns-cloudflare-propagation-seconds 30 \
  --non-interactive --agree-tos --register-unsafely-without-email \
  --cert-name example.com \
  -d example.com -d "*.example.com" -d "*.app.example.com"

certbot certificates
```

Result: a single `example.com` certificate with the three names, in `/etc/letsencrypt/live/example.com/`. Every vhost points to it ([07](07-nginx-configuracion.md)):

```nginx
ssl_certificate     /etc/letsencrypt/live/example.com/fullchain.pem;
ssl_certificate_key /etc/letsencrypt/live/example.com/privkey.pem;
```

A **new subdomain** at the same level needs no DNS or certificate: a `server` block in Nginx is enough. A different third level (`x.other.example.com`) requires adding `*.other.example.com` to the certificate (`certbot certonly … --expand` with the full list).

> **No email.** `--register-unsafely-without-email` avoids asking for one, but then Let's Encrypt **will not warn** you if renewal fails. Compensate with expiry monitoring ([14](14-backups-monitoreo-y-alertas.md): alert below 14 days).

## 5. Renewal and Nginx reload

`certbot` installs a systemd timer (`certbot.timer`) that renews at 60 days. Nginx needs to **reload** the new certificate:

```bash
install -d /etc/letsencrypt/renewal-hooks/deploy
cat > /etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh <<'EOF'
#!/bin/sh
systemctl reload nginx
EOF
chmod 755 /etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh
```

Template: [`recursos/certbot/reload-nginx.sh`](recursos/certbot/reload-nginx.sh).

### Testing the renewal

```bash
certbot renew --dry-run --no-random-sleep-on-renew --cert-name example.com
# Congratulations, all simulated renewals succeeded
```

> **`--no-random-sleep-on-renew`.** In non-interactive mode certbot waits a **random time of up to 8 minutes** before renewing. Without this option the dry run looks hung (and a `timeout` kills it with code 124). It is not a failure.

## 6. Nginx TLS parameters

[`snippets/ssl-params.conf`](recursos/nginx/snippets/ssl-params.conf): TLS 1.2 and 1.3; ECDHE suites with AES-GCM and ChaCha20; one-year HSTS with `includeSubDomains`; no *session tickets*. `ssl_stapling` is not configured: Let's Encrypt stopped publishing OCSP, and Nginx would only log `"ssl_stapling" ignored, no OCSP responder URL`.

Check from outside:

```bash
echo | openssl s_client -connect api.app.example.com:443 -servername api.app.example.com 2>/dev/null \
  | openssl x509 -noout -subject -issuer -dates -ext subjectAltName
# issuer Let's Encrypt, SAN: example.com, *.example.com, *.app.example.com
```

A host without a vhost must be rejected at the handshake ([07](07-nginx-configuracion.md)):

```bash
echo | openssl s_client -connect <VPS_IP>:443 -servername unknown.example.com 2>&1 | grep -i alert
# tlsv1 unrecognized name
```

## 7. Common problems

| Symptom | Cause | Solution |
|---|---|---|
| `curl` from the office network shows "Fortiguard … Blocked Page" or `SEC_E_UNTRUSTED_ROOT` | The network's web filter classifies **new domains** as uncategorized and intercepts them | Test from another network/server; ask the network administrator to recategorize the domain |
| `DNS_PROBE` / does not resolve | Propagation or a mistyped record | `nslookup name 1.1.1.1`; check `cf dns records list` |
| Certbot fails with `Unable to determine zone_id` | Token without `Zone Read` or for another zone | Recreate the token with both permissions |
| The certificate does not cover `api.app.example.com` | `*.app.example.com` is missing | Add it with `--expand` |
| The site shows the old certificate after renewal | The reload hook is missing | Create `reload-nginx.sh` |

## 8. Verification

| Check | Expected result |
|---|---|
| `cf dns records list --zone example.com` | The 3 records |
| `certbot certificates` | One certificate, 3 names, ~89 days of validity when issued |
| `certbot renew --dry-run --no-random-sleep-on-renew` | Success |
| `openssl s_client` to a subdomain | Valid Let's Encrypt chain |
| Unknown SNI | `unrecognized name` |

Continue with [13 · Deployment user and CI/CD](13-usuario-de-despliegue-y-cicd.md).
