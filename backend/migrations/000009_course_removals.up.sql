-- Migration: 000009_course_removals.up.sql (Afif Zaman Khan, 2023331020)
-- A teacher can remove a student who did not register for their course.
-- Idempotent, so db.EnsureSchema can run it on every start.

CREATE TABLE IF NOT EXISTS course_removals (
    offering_id VARCHAR(50) NOT NULL,
    reg_no      VARCHAR(20) NOT NULL,
    removed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (offering_id, reg_no)
);
