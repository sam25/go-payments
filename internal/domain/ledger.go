package domain

import (
	"time"

	"go-payments/pkg/money"
)

// EntryType classifies a ledger entry as a debit or credit.
// Using an explicit type (rather than a signed integer for direction)
// makes the code self-documenting and prevents sign-direction bugs — a
// common source of errors in financial systems.
type EntryType string

const (
	EntryTypeDebit  EntryType = "debit"
	EntryTypeCredit EntryType = "credit"
)

// LedgerEntry is a single line in the double-entry ledger.
//
// Double-entry bookkeeping rule: every payment produces exactly two entries —
// one debit on the sender's account, one credit on the receiver's account.
// The sum of all entries for a payment always equals zero (money is conserved).
//
// Amount is always positive. The Type field encodes direction, so there is never
// ambiguity about whether a negative number is a debit or a sign error.
type LedgerEntry struct {
	ID        string
	PaymentID string
	AccountID string
	Type      EntryType
	Amount    money.Money // always positive; direction is encoded in Type
	CreatedAt time.Time
}
