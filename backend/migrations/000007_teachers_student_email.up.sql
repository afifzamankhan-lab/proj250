-- Migration 000007 (Afif Zaman Khan, 2023331020)
-- 1. course allocation: kon teacher kon course nibe developer thik kore
-- (protibochor teacher bodlay).
-- 2. student der email shudhu SUST student mail: <reg_no>@student.sust.edu.
-- IF NOT EXISTS, tai protibar start e chalano jay.

CREATE TABLE IF NOT EXISTS course_assignments (
    offering_id   VARCHAR(50)  PRIMARY KEY,
    teacher_email VARCHAR(255) NOT NULL,
    teacher_name  VARCHAR(150) NOT NULL,
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- sob student account e SUST student email boshai (ekbar hoye gele r kichu kore na).
UPDATE users u
SET email = s.reg_no || '@student.sust.edu', updated_at = NOW()
FROM students s
WHERE s.user_id = u.id AND u.role = 'student'
  AND LOWER(u.email) <> s.reg_no || '@student.sust.edu'
  -- oi address onno account e thakle skip (start jeno kokhono na atke)
  AND NOT EXISTS (SELECT 1 FROM users x WHERE LOWER(x.email) = s.reg_no || '@student.sust.edu' AND x.id <> u.id);
