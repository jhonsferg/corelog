-- Optional sign-in with GitHub, Google, Microsoft and GitLab. Accounts created by a provider have no local password
-- until one is set through the password reset, so password_hash becomes nullable.
ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;

-- One row per provider identity. The key is the provider plus its subject (Microsoft: tid and oid), never the email.
CREATE TABLE IF NOT EXISTS auth_identities (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id   UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider  VARCHAR(20) NOT NULL CHECK (provider IN ('github', 'google', 'microsoft', 'gitlab')),
    subject   VARCHAR(255) NOT NULL,
    email     VARCHAR(255) NOT NULL,
    linked_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT auth_identities_provider_subject_uniq UNIQUE (provider, subject),
    CONSTRAINT auth_identities_user_provider_uniq UNIQUE (user_id, provider)
);

-- Single-use records of a federated sign-in: the state of an authorization request, a sign-up waiting for the
-- profile, and a second factor challenge. Only the SHA-256 digest of the token is stored; a record is deleted
-- when it is used and swept when it expires.
CREATE TABLE IF NOT EXISTS auth_pending (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kind       VARCHAR(20) NOT NULL CHECK (kind IN ('state', 'signup', 'challenge')),
    token_hash CHAR(64) NOT NULL,
    payload    JSONB NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT auth_pending_kind_token_uniq UNIQUE (kind, token_hash)
);

CREATE INDEX IF NOT EXISTS auth_pending_expires_idx ON auth_pending (expires_at);

-- Consents given while signing up through a provider carry their own source.
ALTER TABLE user_consents DROP CONSTRAINT IF EXISTS user_consents_source_check;
ALTER TABLE user_consents ADD CONSTRAINT user_consents_source_check
    CHECK (source IN ('register', 'invite', 'login_reprompt', 'profile', 'federated_signup'));
