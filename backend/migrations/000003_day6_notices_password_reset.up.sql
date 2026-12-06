-- Migration: 000003_day6_notices_password_reset.up.sql
-- Day 6: Batch-targeted notice board (Afif) + password reset OTPs (Usama).
-- Every statement uses IF NOT EXISTS, so running this file twice is safe.
-- (The Netlify function runs it on every cold start; see db.EnsureSchema.)

-- Afif: notices can target one batch ("2023") or everyone ("all") and can be marked urgent.
ALTER TABLE notices ADD COLUMN IF NOT EXISTS target_batch VARCHAR(10) NOT NULL DEFAULT 'all';
ALTER TABLE notices ADD COLUMN IF NOT EXISTS is_urgent BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE notices ADD COLUMN IF NOT EXISTS author_name VARCHAR(150) NOT NULL DEFAULT '';
ALTER TABLE notices ADD COLUMN IF NOT EXISTS author_reg_no VARCHAR(20) NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_notices_batch_created ON notices(target_batch, created_at DESC);

-- Usama: one active reset OTP per user. Only an HMAC-SHA256 hash of the OTP is stored,
-- never the 6 digits themselves, so a database leak does not reveal valid OTPs.
CREATE TABLE IF NOT EXISTS password_reset_otps (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    otp_hash VARCHAR(64) NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
