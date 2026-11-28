ALTER TABLE channels
    ADD COLUMN IF NOT EXISTS circuit_state VARCHAR(16) NOT NULL DEFAULT 'closed',
    ADD COLUMN IF NOT EXISTS disabled_until TIMESTAMP WITH TIME ZONE;

ALTER TABLE channels
    ADD CONSTRAINT chk_channels_circuit_state
        CHECK (circuit_state IN ('closed', 'open', 'half_open'));