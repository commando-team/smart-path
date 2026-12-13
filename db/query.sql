-- name: CreatePayment :one
INSERT INTO payments (user_id, amount, status, idempotency_key)
VALUES ($1, $2, $3, $4)
ON CONFLICT (idempotency_key) DO NOTHING
RETURNING *;

-- name: GetPayment :one
SELECT * FROM payments
WHERE id = $1 LIMIT 1;

-- name: ListPayments :many
SELECT * FROM payments
ORDER BY created_at DESC
LIMIT $1;

-- name: GetPaymentByIdempotencyKey :one
SELECT * FROM payments
WHERE idempotency_key = $1 LIMIT 1;

-- name: ClaimPaymentForRouting :one
UPDATE payments
SET status = 'routing'
WHERE id = $1 AND status IN ('pending', 'routing')
RETURNING *;

-- name: UpdatePaymentStatus :one
UPDATE payments
SET status = sqlc.arg(status)::payment_status
WHERE id = sqlc.arg(id)
  AND status NOT IN ('success', 'failure')
  AND (
      (sqlc.arg(status)::payment_status = 'routing' AND status IN ('pending', 'routing', 'processing', 'indeterminate'))
      OR (sqlc.arg(status)::payment_status = 'processing' AND status = 'routing')
      OR (sqlc.arg(status)::payment_status = 'indeterminate' AND status = 'processing')
      OR (sqlc.arg(status)::payment_status = 'success' AND status IN ('processing', 'indeterminate'))
      OR (sqlc.arg(status)::payment_status = 'failure' AND status IN ('pending', 'routing', 'processing', 'indeterminate'))
  )
RETURNING *;

-- name: ListChannels :many
SELECT * FROM channels
ORDER BY name ASC;

-- name: ListActiveChannels :many
SELECT * FROM channels
WHERE is_active = true
  AND (
      circuit_state = 'closed'
      OR (circuit_state = 'open' AND disabled_until <= NOW())
  )
ORDER BY name ASC;

-- name: ClaimHalfOpenChannel :one
UPDATE channels
SET circuit_state = 'half_open',
    updated_at = NOW()
WHERE id = $1
  AND is_active = true
  AND circuit_state = 'open'
  AND disabled_until <= NOW()
RETURNING *;

-- name: GetChannelByID :one
SELECT * FROM channels
WHERE id = $1 LIMIT 1;

-- name: CreateChannel :one
INSERT INTO channels (name, is_active, fee_percent, success_percent, latency_ms, available_from, available_to)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateChannel :one
UPDATE channels
SET name = $2,
    is_active = $3,
    fee_percent = $4,
    success_percent = $5,
    latency_ms = $6,
    available_from = $7,
    available_to = $8,
    circuit_state = CASE WHEN $3 = true THEN 'closed' ELSE circuit_state END,
    disabled_until = CASE WHEN $3 = true THEN NULL ELSE disabled_until END,
    consecutive_failures = CASE WHEN $3 = true THEN 0 ELSE consecutive_failures END,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateChannelMetrics :exec
UPDATE channels
SET total_requests = $2,
    failed_requests = $3,
    consecutive_failures = $4,
    success_percent = $5,
    latency_ms = $6,
    is_active = $7,
    circuit_state = $8,
    disabled_until = $9,
    updated_at = NOW()
WHERE id = $1;

-- name: CreatePaymentAttempt :one
INSERT INTO payment_attempts (
    payment_id,
    attempt_number,
    channel_id,
    channel_name,
    strategy,
    selection_reason,
    candidates_snapshot,
    status,
    error_reason,
    latency_ms
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: ListPaymentAttemptsByPaymentID :many
SELECT * FROM payment_attempts
WHERE payment_id = $1
ORDER BY attempt_number ASC, created_at ASC;