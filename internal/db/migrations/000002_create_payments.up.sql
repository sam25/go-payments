CREATE TABLE payments (
    id               UUID    PRIMARY KEY DEFAULT uuid_generate_v4(),
    -- idempotency_key has a UNIQUE constraint — the database enforces that no
    -- two payments share the same client-supplied key. This is the backstop for
    -- idempotency: even if application-level checks fail, the DB rejects duplicates.
    idempotency_key  TEXT    NOT NULL UNIQUE,
    from_account_id  UUID    NOT NULL REFERENCES accounts(id),
    to_account_id    UUID    NOT NULL REFERENCES accounts(id),
    amount_cents     BIGINT  NOT NULL CHECK (amount_cents > 0),
    currency         CHAR(3) NOT NULL,
    status           TEXT    NOT NULL DEFAULT 'pending'
                             CHECK (status IN ('pending', 'completed', 'failed')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_from_account ON payments(from_account_id);
CREATE INDEX idx_payments_to_account   ON payments(to_account_id);
