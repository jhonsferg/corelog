# Sessions and token renewal

A sign-in opens a row in `user_sessions` and returns two credentials:

| Credential | Where it lives | Lifetime |
|---|---|---|
| Access token (JWT) | `Authorization` header | `JWT_EXPIRATION` (24h by default) |
| Refresh token | `corelog_refresh` cookie: HttpOnly, SameSite=Strict, path `/api/v1/auth` | `REFRESH_IDLE_TTL` (7 days) between renewals, `REFRESH_ABSOLUTE_TTL` (30 days) since sign-in |

The web client renews the access token shortly before it expires, or when a request answers `auth.token_expired`.

## Renewal

```mermaid
sequenceDiagram
    participant W as Web
    participant A as API
    participant D as PostgreSQL
    W->>A: POST /auth/login
    A->>D: insert session and refresh token (digest only)
    A-->>W: access token, expires_in, cookie
    W->>A: POST /auth/refresh (cookie)
    A->>D: find token, check session, mark used, insert successor
    A-->>W: new access token and cookie
```

## Rules

- A refresh token works once. Only its SHA-256 digest is stored, in `auth_refresh_tokens`.
- A token presented again within 10 seconds answers `409 auth.refresh_in_progress`: two tabs renewed at the same moment, and the client retries with the new cookie.
- A token presented again later was copied: the session is closed and every token of it stops working.
- Logout, revoking a session, a password reset and account deactivation close sessions, so their tokens stop working too.
- Every other refusal answers `401 auth.refresh_invalid`.

## Structure

```mermaid
classDiagram
    class Handler {
      +Login()
      +Refresh()
      +Logout()
    }
    class RefreshService {
      +Issue(sessionID, expiresAt)
      +Rotate(raw)
    }
    class RefreshTokenRepository {
      <<interface>>
    }
    class SessionRepository {
      <<interface>>
    }
    Handler --> RefreshService
    RefreshService --> RefreshTokenRepository
    RefreshService --> SessionRepository
```
