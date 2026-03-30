-- name: CreatePayment :one
INSERT INTO payments (idempotency_key, from_account_id, to_account_id, amount_cents, currency)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetPayment :one
SELECT * FROM payments
WHERE id = $1
LIMIT 1;

-- name: GetPaymentByIdempotencyKey :one
-- Used at the start of CreatePayment to detect duplicate requests.
-- If a row exists, the client has retried — return the existing payment.
SELECT * FROM payments
WHERE idempotency_key = $1
LIMIT 1;

-- name: UpdatePaymentStatus :one
UPDATE payments
SET status = $2
WHERE id = $1
RETURNING *;
