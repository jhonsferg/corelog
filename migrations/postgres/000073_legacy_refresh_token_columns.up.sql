-- Databases that ran the former auth service already had an auth_refresh_tokens table with mandatory columns
-- the monolith does not write, so 000062 kept it and every sign-in failed. Relax those columns where they exist.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'auth_refresh_tokens'
                 AND column_name = 'family_id') THEN
        ALTER TABLE auth_refresh_tokens
            ALTER COLUMN family_id DROP NOT NULL,
            ALTER COLUMN user_id DROP NOT NULL,
            ALTER COLUMN absolute_expires_at DROP NOT NULL;
    END IF;
END $$;
