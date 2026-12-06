-- Migration: 000005_day7_labs_discussion.up.sql
-- Day 7 (Usama): CR Panel - lab room booking + class discussion channels.
-- Idempotent (IF NOT EXISTS), so db.EnsureSchema can run it on every start.

CREATE TABLE IF NOT EXISTS lab_bookings (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    lab_id         VARCHAR(20)  NOT NULL CHECK (lab_id IN ('lab-630', 'lab-303', 'lab-304')),
    booking_date   DATE         NOT NULL,
    start_time     VARCHAR(5)   NOT NULL,  -- "HH:MM", e.g. 09:30
    end_time       VARCHAR(5)   NOT NULL,
    batch          VARCHAR(10)  NOT NULL,
    course_code    VARCHAR(30)  NOT NULL DEFAULT '',
    purpose        VARCHAR(100) NOT NULL,
    booked_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    booked_by_name VARCHAR(150) NOT NULL DEFAULT '',
    booked_by_reg  VARCHAR(20)  NOT NULL DEFAULT '',
    booked_by_role VARCHAR(20)  NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CHECK (start_time < end_time)
);
CREATE INDEX IF NOT EXISTS idx_lab_bookings_date ON lab_bookings(booking_date, lab_id);

CREATE TABLE IF NOT EXISTS discussion_messages (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    channel_id  VARCHAR(30)  NOT NULL,
    body        VARCHAR(1000) NOT NULL,
    author_id   UUID REFERENCES users(id) ON DELETE SET NULL,
    author_name VARCHAR(150) NOT NULL DEFAULT '',
    author_role VARCHAR(20)  NOT NULL DEFAULT '',
    author_reg  VARCHAR(20)  NOT NULL DEFAULT '',
    is_cr       BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_discussion_channel_created ON discussion_messages(channel_id, created_at DESC);
