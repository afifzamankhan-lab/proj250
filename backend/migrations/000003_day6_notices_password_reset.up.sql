-- Migration 000003: Day 6
-- batch onujayi notice board (Afif) + password reset OTP (Usama).
-- sob jaygay IF NOT EXISTS, tai duibar chalaleo kono somossa nai.
-- (Netlify function protibar start hole eta chalay, db.EnsureSchema dekh)

-- Afif: notice ekta batch ("2023") ba sobar jonno ("all") hoite pare, urgent mark o kora jay.
ALTER TABLE notices ADD COLUMN IF NOT EXISTS target_batch VARCHAR(10) NOT NULL DEFAULT 'all';
ALTER TABLE notices ADD COLUMN IF NOT EXISTS is_urgent BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE notices ADD COLUMN IF NOT EXISTS author_name VARCHAR(150) NOT NULL DEFAULT '';
ALTER TABLE notices ADD COLUMN IF NOT EXISTS author_reg_no VARCHAR(20) NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_notices_batch_created ON notices(target_batch, created_at DESC);

-- Usama: ekjon user er ekta i active reset OTP. OTP er 6 digit save kori na,
-- shudhu HMAC-SHA256 hash rakhi. database leak holeo OTP pawa jabe na.
CREATE TABLE IF NOT EXISTS password_reset_otps (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    otp_hash VARCHAR(64) NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
