DELETE FROM payment_attempts
WHERE channel_id IS NULL OR channel_name IS NULL;

ALTER TABLE payment_attempts
    ALTER COLUMN channel_id SET NOT NULL,
    ALTER COLUMN channel_name SET NOT NULL;