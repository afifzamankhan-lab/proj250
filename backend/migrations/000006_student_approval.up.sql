-- student approval (Afif Zaman Khan, 2023331020)
-- sign up korle student "pending" thake, CR approve korle tarpor login korte pare.
-- purono account gula default FALSE pay, tai egula agher moto i chole.
ALTER TABLE users ADD COLUMN IF NOT EXISTS pending BOOLEAN NOT NULL DEFAULT FALSE;
CREATE INDEX IF NOT EXISTS idx_users_pending ON users(pending) WHERE pending;
