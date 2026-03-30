-- sqlc reads these annotations to generate type-safe Go functions.
-- Format: -- name: FunctionName :return_type
--   :one    -> returns (Row, error)
--   :many   -> returns ([]Row, error)
--   :exec   -> returns error only

-- name: CreateAccount :one
INSERT INTO accounts (owner_name, currency)
VALUES ($1, $2)
RETURNING *;

-- name: GetAccount :one
SELECT * FROM accounts
WHERE id = $1
LIMIT 1;

-- name: UpdateAccountBalance :one
-- delta is positive for credit, negative for debit.
-- The CHECK (balance_cents >= 0) constraint on the table rejects any update
-- that would make the balance negative — a database-level safety net.
UPDATE accounts
SET balance_cents = balance_cents + $2,
    updated_at    = NOW()
WHERE id = $1
RETURNING *;

-- name: ListAccounts :many
SELECT * FROM accounts
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;
