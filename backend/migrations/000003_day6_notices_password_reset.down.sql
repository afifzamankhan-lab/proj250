DROP TABLE IF EXISTS password_reset_otps;
DROP INDEX IF EXISTS idx_notices_batch_created;
ALTER TABLE notices DROP COLUMN IF EXISTS author_reg_no;
ALTER TABLE notices DROP COLUMN IF EXISTS author_name;
ALTER TABLE notices DROP COLUMN IF EXISTS is_urgent;
ALTER TABLE notices DROP COLUMN IF EXISTS target_batch;
