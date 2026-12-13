ALTER TABLE channels
    DROP COLUMN IF EXISTS available_to,
    DROP COLUMN IF EXISTS available_from;