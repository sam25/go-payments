CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- accounts holds one row per ledger account.
-- balance_cents stores money as integer cents — never FLOAT or NUMERIC for money
-- that requires exact arithmetic. INTEGER eliminates an entire class of rounding bugs.
CREATE TABLE accounts (
    id            UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_name    TEXT        NOT NULL,
    balance_cents BIGINT      NOT NULL DEFAULT 0 CHECK (balance_cents >= 0),
    currency      CHAR(3)     NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
