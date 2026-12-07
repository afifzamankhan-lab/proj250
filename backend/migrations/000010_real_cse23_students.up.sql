-- Migration 000010 (Afif Zaman Khan, 2023331020)
-- ager demo data te CSE 23 er 6 ta asol roll number chilo, nam banano ar
-- shobar ek demo password. egula ekhon asol classmate der, tai demo password
-- bondho kore dilam: asol student "Forgot password" diye nijer password
-- set korle tarpor login korte parbe (code jay tar SUST mail e).
-- shudhu je row e ekhono banano nam ase shegula bodlay, tai CR nam
-- thik kore dile r kichu kore na.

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

-- tader purono session diye jeno r login na thake.
UPDATE refresh_tokens SET revoked = TRUE
WHERE revoked = FALSE AND user_id IN (SELECT u.id FROM users u WHERE u.password_hash = '!unclaimed');
