-- Migration: 000007_teachers_student_email.up.sql (Afif Zaman Khan, 2023331020)
-- 1. Course allocation: the developer decides which teacher teaches which course
--    (course teachers change every year).
-- 2. Students use only their SUST student email: <reg_no>@student.sust.edu.
-- Idempotent, so db.EnsureSchema can run it on every start.

CREATE TABLE IF NOT EXISTS course_assignments (
    offering_id   VARCHAR(50)  PRIMARY KEY,
    teacher_email VARCHAR(255) NOT NULL,
    teacher_name  VARCHAR(150) NOT NULL,
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Every student account uses its SUST student email (no-op once done).
UPDATE users u
SET email = s.reg_no || '@student.sust.edu', updated_at = NOW()
FROM students s
WHERE s.user_id = u.id AND u.role = 'student'
  AND LOWER(u.email) <> s.reg_no || '@student.sust.edu'
  -- skip if another account already holds that address (never break startup)
  AND NOT EXISTS (SELECT 1 FROM users x WHERE LOWER(x.email) = s.reg_no || '@student.sust.edu' AND x.id <> u.id);
