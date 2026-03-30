package money

import (
	"errors"
	"fmt"
)

var (
	ErrCurrencyMismatch = errors.New("money: currency mismatch")
	ErrNegativeAmount   = errors.New("money: amount cannot be negative")
)

// Money represents a monetary amount as integer cents to avoid float imprecision.
// It is a value type (struct, not pointer). The zero value is valid: 0 cents.
//
// Go pattern — value types: Money has no identity (two Money{1000, "USD"} are
// equal and interchangeable), so it is passed by value, not pointer. Methods
// return new values rather than mutating, preventing accidental aliasing bugs.
type Money struct {
	Cents    int64
	Currency string // ISO 4217 three-letter code: "USD", "EUR", "GBP"
}

// New creates a Money value. Returns an error if cents is negative or
// currency is not exactly 3 characters.
func New(cents int64, currency string) (Money, error) {
	if cents < 0 {
		return Money{}, ErrNegativeAmount
	}
	if len(currency) != 3 {
		return Money{}, fmt.Errorf("money: currency code must be 3 characters, got %q", currency)
	}
	return Money{Cents: cents, Currency: currency}, nil
}

// Add returns a new Money that is the sum of m and other.
// Returns ErrCurrencyMismatch if the currencies differ.
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{Cents: m.Cents + other.Cents, Currency: m.Currency}, nil
}

// Sub returns m - other. Returns ErrCurrencyMismatch if currencies differ,
// or ErrNegativeAmount if the result would be negative (can't go below zero).
func (m Money) Sub(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	result := m.Cents - other.Cents
	if result < 0 {
		return Money{}, ErrNegativeAmount
	}
	return Money{Cents: result, Currency: m.Currency}, nil
}

// IsZero reports whether the amount is zero cents.
func (m Money) IsZero() bool {
	return m.Cents == 0
}

// String returns a human-readable format: "1050 USD" meaning $10.50.
// The unit is always cents — there is no implicit decimal conversion.
func (m Money) String() string {
	return fmt.Sprintf("%d %s", m.Cents, m.Currency)
}
