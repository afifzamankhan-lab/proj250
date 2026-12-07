-- Afif Zaman Khan (2023331020): portal ta shudhu CSE 23 er jonno.
-- banano demo account muche fela: onno batch er 8 jon student ar 3 jon
-- banano teacher. asol teacher ashe department er course list theke.
-- prothombar er por r kichu match kore na.
DELETE FROM batch_crs WHERE reg_no IN
  ('2021331020','2021331015','2022331020','2022331033','2024331020','2024331045','2025331020','2025331011');
DELETE FROM course_assignments WHERE teacher_email IN
  ('rahman.dsa@sust.edu','nasrin.db@sust.edu','kabir.web@sust.edu');
UPDATE attendances SET marked_by = NULL WHERE marked_by IN (
  SELECT t.id FROM teachers t JOIN users u ON u.id = t.user_id
  WHERE u.email IN ('rahman.dsa@sust.edu','nasrin.db@sust.edu','kabir.web@sust.edu'));
UPDATE notices SET posted_by = NULL WHERE posted_by IN (
  SELECT id FROM users WHERE email IN
  ('rahman.dsa@sust.edu','nasrin.db@sust.edu','kabir.web@sust.edu',
   '2021331020@student.sust.edu','2021331015@student.sust.edu','2022331020@student.sust.edu','2022331033@student.sust.edu',
   '2024331020@student.sust.edu','2024331045@student.sust.edu','2025331020@student.sust.edu','2025331011@student.sust.edu'));
DELETE FROM users WHERE email IN
  ('rahman.dsa@sust.edu','nasrin.db@sust.edu','kabir.web@sust.edu',
   '2021331020@student.sust.edu','2021331015@student.sust.edu','2022331020@student.sust.edu','2022331033@student.sust.edu',
   '2024331020@student.sust.edu','2024331045@student.sust.edu','2025331020@student.sust.edu','2025331011@student.sust.edu');
