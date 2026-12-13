ALTER TABLE payment_attempts
    ALTER COLUMN channel_id DROP NOT NULL,
    ALTER COLUMN channel_name DROP NOT NULL;