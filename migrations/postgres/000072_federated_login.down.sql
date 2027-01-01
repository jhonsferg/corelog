-- Consents of federated sign-ups keep their evidence under the register source.
ALTER TABLE user_consents DROP CONSTRAINT IF EXISTS user_consents_source_check;
UPDATE user_consents SET source = 'register' WHERE source = 'federated_signup';
ALTER TABLE user_consents ADD CONSTRAINT user_consents_source_check
    CHECK (source IN ('register', 'invite', 'login_reprompt', 'profile'));

DROP TABLE IF EXISTS auth_pending;
DROP TABLE IF EXISTS auth_identities;

-- Accounts created by a provider keep their row: an empty hash can never match a password, so they simply
-- cannot sign in with one until a password is set again.
UPDATE users SET password_hash = '' WHERE password_hash IS NULL;
ALTER TABLE users ALTER COLUMN password_hash SET NOT NULL;
