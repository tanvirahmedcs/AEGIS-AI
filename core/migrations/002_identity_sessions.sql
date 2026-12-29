-- No public self-registration; provisioning requires a future authenticated admin workflow.
CREATE TABLE IF NOT EXISTS aegis_users (
 id UUID PRIMARY KEY,
 email TEXT NOT NULL,
 password_hash TEXT NOT NULL,
 disabled BOOLEAN NOT NULL DEFAULT FALSE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CONSTRAINT aegis_users_email_nonempty CHECK(length(trim(email))>0),
 CONSTRAINT aegis_users_password_hash_nonempty CHECK(length(password_hash)>0)
);
CREATE UNIQUE INDEX IF NOT EXISTS aegis_users_email_lower_uq ON aegis_users(lower(email));
CREATE TABLE IF NOT EXISTS aegis_sessions (
 id TEXT PRIMARY KEY,
 user_id UUID NOT NULL REFERENCES aegis_users(id) ON DELETE CASCADE,
 token_hash BYTEA NOT NULL UNIQUE,
 expires_at TIMESTAMPTZ NOT NULL,
 revoked_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CONSTRAINT aegis_sessions_token_hash_len CHECK(octet_length(token_hash)=32),
 CONSTRAINT aegis_sessions_expiry CHECK(expires_at>created_at)
);
CREATE INDEX IF NOT EXISTS aegis_sessions_user_active_idx ON aegis_sessions(user_id,expires_at DESC) WHERE revoked_at IS NULL;
