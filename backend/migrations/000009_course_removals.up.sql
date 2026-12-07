-- Migration 000009 (Afif Zaman Khan, 2023331020)
-- je student course e register kore nai, teacher take course theke soraite pare.
-- IF NOT EXISTS, tai protibar start e chalano jay.

CREATE TABLE IF NOT EXISTS course_removals (
    offering_id VARCHAR(50) NOT NULL,
    reg_no      VARCHAR(20) NOT NULL,
    removed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (offering_id, reg_no)
);
