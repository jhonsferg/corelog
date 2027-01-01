# Federated sign-in (GitHub, Google, Microsoft, GitLab)

Sign-in with a provider is optional. Password sign-in stays on by default, and every provider is off by default, so a
deployment that sets none of the variables below behaves as before.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `AUTH_PASSWORD_ENABLED` | `true` | `false` turns off register, login, forgot and reset (403 `auth.password_disabled`). |
| `AUTH_<P>_ENABLED` | `false` | Turns the provider on. `<P>` is `GITHUB`, `GOOGLE`, `MICROSOFT` or `GITLAB`. |
| `AUTH_<P>_CLIENT_ID`, `AUTH_<P>_CLIENT_SECRET` | empty | OAuth client credentials. Required when the provider is enabled. |
| `AUTH_MICROSOFT_TENANT` | empty | Directory (tenant) ID, a GUID. Required when Microsoft is enabled. `common`, `organizations` and `consumers` are refused. |
| `AUTH_GITLAB_BASE_URL` | `https://gitlab.com` | GitLab instance. Must be `https`, without query or fragment. |
| `AUTH_OAUTH_REDIRECT_BASE` | `APP_PUBLIC_URL` | Public base of the callback URLs. Must be an absolute `http(s)` URL. |

The server refuses to start when a provider is enabled without its credentials, when Microsoft has no valid tenant,
or when no sign-in method is enabled (password off and no provider on). The message names the variable.

## Callback URLs to register

The callback is `<AUTH_OAUTH_REDIRECT_BASE>/api/v1/auth/oauth/<provider>/callback`. With the default base
(`APP_PUBLIC_URL=https://app.example.com`):

| Provider | Register this redirect URI | Scopes and permissions |
| --- | --- | --- |
| GitHub | `https://app.example.com/api/v1/auth/oauth/github/callback` | OAuth app; scopes `read:user user:email` |
| Google | `https://app.example.com/api/v1/auth/oauth/google/callback` | Web client; scopes `openid email profile` |
| Microsoft | `https://app.example.com/api/v1/auth/oauth/microsoft/callback` | Web platform in Entra ID; scopes `openid email profile`; single tenant |
| GitLab | `https://app.example.com/api/v1/auth/oauth/gitlab/callback` | Application with scopes `openid email profile`; confidential |

For GitLab self-managed, register the same path on that instance. Google and GitLab require the provider to report
the address as verified. GitHub uses only the primary email, and only when GitHub marks it verified.

## Flow

1. `GET /api/v1/meta/auth-providers` lists the password flag and the enabled providers.
2. `GET /api/v1/auth/oauth/{provider}/start?redirect_to=/path` redirects to the provider. `redirect_to` must be a path
   inside the application: a single leading slash, no `//`, no backslash, no scheme, no host, no encoded slash.
3. The provider calls back `.../callback`. The answer is always a redirect into the web application:
   - linked account: refresh cookie set, then `/auth/callback?redirect_to=...`;
   - new person: signup cookie set, then `/auth/complete-profile`; the form posts to `POST /api/v1/auth/oauth/signup`
     with names, optional phone, locale and the legal consents. This creates the account, the identity, the consents and
     the session in one transaction;
   - email already registered: `/auth/login?error=account_exists`. Nothing is linked automatically;
   - second factor: challenge cookie set, then `/auth/login?step=two_factor`; the code goes to `POST /api/v1/auth/oauth/2fa`;
   - failure: `/auth/login?error=provider_denied|email_unverified|account_disabled|sign_in_failed`.
4. A signed-in user links a provider with `POST /api/v1/users/me/identities/{provider}/link`, which returns the provider
   URL. The callback then redirects to `/profile?linked=<provider>`, or `/profile?error=link_failed`.
5. `GET /api/v1/users/me/identities` lists the links and `password_set`. `DELETE /api/v1/users/me/identities/{provider}`
   unlinks; it answers 409 `auth.last_sign_in_method` when that would leave no way in.

## Security rules

- The state is 256 random bits, stored only as its SHA-256 digest, single use, and expires after 10 minutes.
- A browser binding cookie (`corelog_oauth_state`, HttpOnly, SameSite=Lax, path `/api/v1/auth/oauth`, Secure outside
  development) must match the state. A callback without it is refused, and the state is spent either way.
- PKCE with S256 on every authorization. The nonce is checked in every ID token.
- ID tokens of Google, Microsoft and GitLab are verified for signature, issuer, audience, expiry and nonce.
  Microsoft tokens must carry the configured tenant in `tid`.
- Identity key: provider plus subject (Microsoft: `tid/oid`). The email is never a key.
- Sign-up, second-factor and state records are single use, hashed, and expire after 10 minutes. Expired rows are purged
  by the hourly security cleanup job.
- Rate limits: start, callback, second factor and linking use the login limit per minute; sign-up uses the
  registration limit per hour.
- No token or code appears in a redirect or a log line. Cookies are HttpOnly and Secure like the refresh cookie.
- A deactivated account is refused. An account with a second factor must pass it before a session opens.
- A link is bound to the signed-in user who started it. A provider account already linked elsewhere cannot be linked.

## Microsoft note

Microsoft ID tokens carry no `email_verified` claim, so the federated sign-in accepts the address the tenant provides
and requires only that it is present. Limit Microsoft to the tenant that manages the addresses.

## Accounts without a password

An account created through a provider has no local password. It cannot use the password flows until it sets one with
the password reset, which is allowed only while password sign-in is on. Closing such an account requires a session
opened in the last 10 minutes. Changing the password answers 409 `auth.password_not_set`. Disabling the second factor
needs the TOTP or recovery code alone.

## Migration

`000072_federated_login` makes `users.password_hash` nullable and adds `auth_identities`, `auth_pending` and the
`federated_signup` consent source. Its down migration keeps the consent evidence under `register` and sets empty
hashes for accounts without one, so it never deletes a user.

## Linking needs a recent sign-in

Linking a provider from the profile works only within 10 minutes of signing in; later it answers 403
`auth.reauth_required` and the person signs in again.
