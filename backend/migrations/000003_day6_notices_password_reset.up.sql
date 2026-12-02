-- Migration: 000003_day6_notices_password_reset.up.sql
-- Day 6: Batch-targeted notice board (Afif).
-- Every statement uses IF NOT EXISTS, so running this file twice is safe.
-- (The Netlify function runs it on every cold start; see db.EnsureSchema.)

-- Afif: notices can target one batch ("2023") or everyone ("all") and can be marked urgent.
ALTER TABLE notices ADD COLUMN IF NOT EXISTS target_batch VARCHAR(10) NOT NULL DEFAULT 'all';
ALTER TABLE notices ADD COLUMN IF NOT EXISTS is_urgent BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE notices ADD COLUMN IF NOT EXISTS author_name VARCHAR(150) NOT NULL DEFAULT '';
ALTER TABLE notices ADD COLUMN IF NOT EXISTS author_reg_no VARCHAR(20) NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_notices_batch_created ON notices(target_batch, created_at DESC);

