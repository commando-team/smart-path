CREATE TABLE IF NOT EXISTS payment_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id UUID NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
    attempt_number INT NOT NULL,
    channel_id UUID NOT NULL REFERENCES channels(id),
    channel_name VARCHAR(255) NOT NULL,
    strategy VARCHAR(32) NOT NULL,
    selection_reason TEXT NOT NULL,
    candidates_snapshot JSONB NOT NULL,
    status VARCHAR(32) NOT NULL,
    error_reason TEXT,
    latency_ms BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payment_attempts_payment_id
    ON payment_attempts (payment_id, attempt_number ASC);