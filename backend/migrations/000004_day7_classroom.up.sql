-- Migration 000004: Day 7 (Afif)
-- teacher panel er attendance ar class update.
-- IF NOT EXISTS, tai db.EnsureSchema protibar start e chalate pare.

-- protita student er protidin er class e ekta row. PRIMARY KEY er karone
-- same course e same din e ekjon student er duita mark hote pare na.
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

-- assignment / class test / viva ja teacher puro class ke pathay.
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
