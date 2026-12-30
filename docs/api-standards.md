# REST API conventions and standards (CoreLog)

This document defines the mandatory design guidelines, conventions and patterns for the endpoints of CoreLog's REST API (`/api/v1`). Every new module, HTTP adapter or use case must follow these standards.

---

## 1. General principles

1. **Protocol**: HTTP/1.1 or HTTP/2 over TLS.
2. **Format**: JSON (`application/json; charset=utf-8`) for both request bodies and responses.
3. **Identifiers**: always UUID v4 as canonical strings (e.g. `550e8400-e29b-41d4-a716-446655440000`).
4. **Dates and times**: ISO 8601 / RFC 3339 in UTC (e.g. `2026-11-21T18:30:00Z`).
5. **JSON naming**: `snake_case` for every JSON object key.
6. **URLs**:
   - Global prefix: `/api/v1` (except `/health`, which lives at the root).
   - Lowercase paths and **plural** resource names (e.g. `/teams`, `/users`, `/projects`, `/issues`).
   - Resource identifiers as path parameters: `/{resource}/{id}` (e.g. `/issues/{id}/status`).

---

## 2. Response envelopes

Every API response uses a single standard envelope handled by `internal/platform/httpresponse`:

### 2.1 Successful responses (`200 OK`, `201 Created`)

A successful result is wrapped in the `data` property:

```json
{
  "data": {
    "id": "11111111-1111-4111-8111-111111111111",
    "title": "Production API returns 500s",
    "status": "open",
    "created_at": "2026-09-10T09:30:00Z"
  }
}
```

For paginated lists:

```json
{
  "data": [
    { "id": "...", "name": "Team A" },
    { "id": "...", "name": "Team B" }
  ]
}
```

### 2.2 Error responses (`4xx`, `5xx`)

Errors are wrapped in the `error` property with a readable `message` and, optionally, `details`:

```json
{
  "error": {
    "message": "title is required"
  }
}
```

---

## 3. Error handling and mapping (`apperror`)

The backend decouples domain and application errors from HTTP through `internal/platform/apperror`. The HTTP layer (`httpresponse.Error`) maps each `apperror.Kind` to its HTTP status:

| `apperror.Kind` | HTTP Status | Meaning / use |
| --- | --- | --- |
| `KindValidation` | `422 Unprocessable Entity` | Invalid JSON, missing required data or failed input rule validation |
| `KindUnauthorized` | `401 Unauthorized` | Missing, expired or malformed JWT, or invalid credentials |
| `KindForbidden` | `403 Forbidden` | The user is authenticated but lacks permission for the action (insufficient role or protected resource) |
| `KindNotFound` | `404 Not Found` | The requested resource does not exist or is not visible to the actor |
| `KindConflict` | `409 Conflict` | State conflict (e.g. email already registered, duplicate team name or illegal status transition) |
| `KindInternal` | `500 Internal Server Error` | Unhandled server or database failures; traces and secrets must never leak to the client |
| `KindRateLimited` | `429 Too Many Requests` | Rate limit exceeded |

### 3.1 The `code` and `details` error fields

Besides `message`, the error body may include:

- `code`: stable, machine-readable identifier (for example `issue_not_found`, `team_name_taken`). Clients must base their logic on `code`, not on `message`, which may change.
- `details`: list of per-field errors, each with `field` (the field name in snake_case) and `message` (human-readable description). Used when several fields fail validation at once.

Both fields are **omitted** when empty. Example of a validation error:

```json
{
  "error": {
    "message": "invalid input data",
    "code": "issue_invalid",
    "details": [
      { "field": "title", "message": "is required" },
      { "field": "priority", "message": "must be low, medium, high or critical" }
    ]
  }
}
```

---

## 4. Pagination and filtering

Every endpoint that returns resource lists must support consistent pagination:

1. **Query parameters**:
   - `page`: page number, positive integer (minimum `1`, default: `1`).
   - `page_size`: page size, positive integer (minimum `1`, default: `20`, maximum: `100`).
2. **Filters**:
   - Passed as snake_case query params (e.g. `status`, `priority`, `project_id`, `q`).
   - The backend ignores empty filters or treats them as their default value.

---

## 5. Authentication and authorization

1. **Authentication**:
   - Required header on protected routes: `Authorization: Bearer <jwt_token>`.
   - The token is issued by `POST /api/v1/auth/login`.
   - Standard claims: `sub` (user UUID), `role` (role string: `admin`, `agent`, `requester`), expiry (`exp`), issued at (`iat`).
2. **Global role authorization**:
   - The `middleware.RequireRole("admin")` middleware restricts global administrative endpoints.
3. **Per-resource authorization**:
   - Business rules about access to a resource (for example, assigning issues only to members of the same team or project) are evaluated in the use case and return `KindForbidden` (403), or `KindNotFound` (404 if the resource's existence must be hidden).

---

## 5.1 Short-lived access tokens and renewal

The authentication service issues access tokens signed with ES256 that are short-lived (5 minutes). Renewal uses a refresh token carried in a `corelog_refresh` cookie (HttpOnly, Secure, SameSite=Strict, path `/api/v1/auth`), which the server rotates on every use.

**API contract**

| Endpoint | Input | Response |
|---|---|---|
| `POST /api/v1/auth/login` and 2FA | credentials | The usual fields plus `expires_in` (seconds). Without `expires_in` the token is long-lived, as before |
| `POST /api/v1/auth/refresh` | no body, with the cookie | The same shape as login, with a new token and the rotated cookie. `401` error with code `auth.refresh_invalid` if the cookie is missing, expired or reused |
| `POST /api/v1/auth/logout` | access token and cookie | Closes the session and deletes the cookie |

A request with an expired token answers `401` with code `auth.token_expired`. Only that code triggers renewal in the client; any other `401` still ends the session.

**Verification in the monolith**

The monolith's routes accept ES256 tokens with one of these environment variables, and still accept HS256 with `JWT_SECRET`:

- `JWT_JWKS_URL`: URL of the authentication service's JWKS (https, or http on loopback only). Keys are cached for 5 minutes, reloaded when an unknown `kid` is found (at most every 30 seconds) and used for up to 1 hour if the JWKS stops answering.
- `JWT_JWKS_HTTP_ALLOWED_HOSTS`: optional. Exact host names (comma-separated) that `JWT_JWKS_URL` may reach over `http`, for the internal container network (for example `corelog-service-auth`). Without a value, only `https` or loopback. The other checks remain: no credentials in the URL, no redirects (never followed), maximum document size and timeouts.
- `JWT_PUBLIC_KEYS_PEM`: fixed list of P-256 public keys in PEM, for tests or bootstrapping. Each key's `kid` is the hexadecimal SHA-256 of its DER.

Setting both at once prevents startup. With neither, behavior is as before. The algorithm is fixed by the key: an HS256 token is never verified with the public key, and `alg: none` is rejected. 30 seconds of clock skew are allowed on `exp`.

**Web client behavior**

- When a request answers `401 auth.token_expired`, the token is renewed only once (concurrent requests wait for the same renewal) and the request is retried once with the new token.
- If renewal answers `401`, the session ends as with any `401`: state is cleared and the user is taken to the sign-in screen, keeping the return URL.
- If sign-in returns `expires_in`, the token is renewed 60 seconds before expiring. The live notification stream reconnects with the new token, without extra waits.
- A transient renewal failure (network, `5xx` error or timeout) does not end the session: the original request fails, state is kept and the next attempt renews again with increasing delay (1 s, doubling up to 30 s). Only `401 auth.refresh_invalid` ends the session.
- Requests to `/auth/login`, `/auth/refresh` and `/auth/logout` never trigger a renewal. Tokens without `expires_in` are not renewed.

**Deployment order**

Do not change the order. Each step tolerates the previous one.

1. Monolith with `JWT_JWKS_URL` (or `JWT_PUBLIC_KEYS_PEM`): accepts ES256 and keeps issuing HS256.
2. Web client with renewal: tolerates tokens without `expires_in`.
3. Authentication service: issues 5-minute ES256 and the refresh token.
4. Route `login`, `refresh` and `logout` to the authentication service.
5. Retire HS256 when the transition window ends.

## 6. Keeping the OpenAPI contract in sync

- The OpenAPI specification (`openapi.yaml`) at the repository root is the API's living contract.
- **Strict rule**: every commit or PR that adds or changes an HTTP endpoint must update `openapi.yaml` at the same time.

---

## 7. Environment configuration

Every new environment variable must be documented in `.env.example` and in the API environment variables section of `docs/despliegue.md`, with its default value, purpose and production recommendation. Sensitive variables (keys, passwords, tokens) are never written to the repository or to logs.

## 8. Authentication with API tokens

Besides the session JWT, protected routes accept a personal API token in the same header: `Authorization: Bearer cl_pat_...`. The token has scopes (`read`, `write`, `admin`): `read` only allows queries, `write` also allows changes and `admin` is reserved for platform administrators. An insufficient scope answers 403 `api_token.scope_insufficient`. Each token has a per-minute request limit (`API_TOKEN_RATE_LIMIT_PER_MIN`) and gets 429 when it is exceeded.

## 9. Common limits and protections

- JSON bodies are limited to `MAX_JSON_BODY_BYTES` (1 MiB by default) and unknown fields are rejected.
- Sign-ins, registrations, password recoveries and phone verifications are rate limited per address; exceeding the limit answers 429.
- After several failed attempts the account is temporarily locked (`LOCKOUT_*`).
- Bulk actions accept up to 200 issues; CSV imports, up to 20,000 rows and 10 MiB.
