-- name: CreateLedgerEntry :one
INSERT INTO ledger_entries (payment_id, account_id, entry_type, amount_cents)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetLedgerEntriesByPayment :many
-- Returns both entries (debit + credit) for a payment — useful for auditing.
SELECT * FROM ledger_entries
WHERE payment_id = $1
ORDER BY created_at ASC;

-- name: GetLedgerEntriesByAccount :many
-- Returns the statement history for an account, newest first.
SELECT * FROM ledger_entries
WHERE account_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
