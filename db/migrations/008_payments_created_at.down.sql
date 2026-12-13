DROP INDEX IF EXISTS idx_payments_created_at;

ALTER TABLE payments
    DROP COLUMN IF EXISTS created_at;