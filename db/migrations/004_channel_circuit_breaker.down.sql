ALTER TABLE channels
    DROP CONSTRAINT IF EXISTS chk_channels_circuit_state,
    DROP COLUMN IF EXISTS disabled_until,
    DROP COLUMN IF EXISTS circuit_state;