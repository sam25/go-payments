CREATE TABLE ledger_entries (
    id           UUID    PRIMARY KEY DEFAULT uuid_generate_v4(),
    payment_id   UUID    NOT NULL REFERENCES payments(id),
    account_id   UUID    NOT NULL REFERENCES accounts(id),
    -- entry_type uses CHECK rather than a PostgreSQL ENUM to keep migrations
    -- simpler — adding a new type is an ALTER TABLE, not a DROP TYPE + recreate.
    entry_type   TEXT    NOT NULL CHECK (entry_type IN ('debit', 'credit')),
    amount_cents BIGINT  NOT NULL CHECK (amount_cents > 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for the common audit query: "show all ledger entries for account X"
CREATE INDEX idx_ledger_entries_account_id ON ledger_entries(account_id);
-- Index for transaction reconstruction: "all entries for payment Y"
CREATE INDEX idx_ledger_entries_payment_id ON ledger_entries(payment_id);
