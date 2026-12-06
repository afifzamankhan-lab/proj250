-- Student approval (Afif Zaman Khan, 2023331020)
-- A student who signs up is "pending" until the CR of their batch approves them.
-- Existing accounts get the default FALSE, so they keep working. Idempotent.
ALTER TABLE users ADD COLUMN IF NOT EXISTS pending BOOLEAN NOT NULL DEFAULT FALSE;
CREATE INDEX IF NOT EXISTS idx_users_pending ON users(pending) WHERE pending;
