-- Migration: 000004_day7_classroom.up.sql
-- Day 7 (Afif): Teacher Panel attendance + class updates.
-- Idempotent (IF NOT EXISTS), so db.EnsureSchema can run it on every start.

-- One row per student per class day. The PRIMARY KEY makes it impossible to
-- have two marks for the same student on the same day of the same course.
CREATE TABLE IF NOT EXISTS class_attendance (
    offering_id    VARCHAR(60)  NOT NULL,
    class_date     DATE         NOT NULL,
    reg_no         VARCHAR(20)  NOT NULL,
    present        BOOLEAN      NOT NULL,
    marked_by_name VARCHAR(150) NOT NULL DEFAULT '',
    marked_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (offering_id, class_date, reg_no)
);
CREATE INDEX IF NOT EXISTS idx_class_attendance_reg ON class_attendance(reg_no);

-- Assignments / class tests / vivas a teacher pushes to the whole class.
CREATE TABLE IF NOT EXISTS class_posts (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    offering_id  VARCHAR(60)  NOT NULL,
    course_code  VARCHAR(30)  NOT NULL,
    course_title VARCHAR(150) NOT NULL,
    kind         VARCHAR(30)  NOT NULL,
    title        VARCHAR(150) NOT NULL,
    details      TEXT         NOT NULL,
    due_date     VARCHAR(10)  NOT NULL DEFAULT '',
    author_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    author_name  VARCHAR(150) NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_class_posts_offering ON class_posts(offering_id, created_at DESC);
