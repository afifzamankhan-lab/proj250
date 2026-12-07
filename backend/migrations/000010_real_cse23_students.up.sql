-- Migration: 000010_real_cse23_students.up.sql (Afif Zaman Khan, 2023331020)
-- Earlier demo data used six real CSE 23 roll numbers with made-up names and the
-- shared demo password. Those roll numbers belong to real classmates now, so the
-- demo password is switched off: the account keeps working only after the real
-- student sets a password with "Forgot password" (code sent to their SUST email).
-- Only rows that still have the made-up demo name are touched, so this is a
-- no-op once the CR has corrected the name. Idempotent.

UPDATE users u
SET password_hash = '!unclaimed', failed_login_attempts = 0, locked_until = NULL
FROM students s
WHERE s.user_id = u.id
  AND (s.reg_no, s.full_name) IN (
      ('2023331004', 'Maliha Chowdhury'),
      ('2023331012', 'Rakib Hasan'),
      ('2023331019', 'Tanvir Ahmed'),
      ('2023331027', 'Sumaiya Akter'),
      ('2023331041', 'Arif Mahmud'),
      ('2023331056', 'Nafisa Islam'));

-- Their old sessions must not keep them logged in.
UPDATE refresh_tokens SET revoked = TRUE
WHERE revoked = FALSE AND user_id IN (SELECT u.id FROM users u WHERE u.password_hash = '!unclaimed');
