package domain

import "errors"

// Sentinel errors for domain-level failure conditions.
//
// Go pattern — sentinel errors: handlers use errors.Is(err, domain.ErrNotFound)
// to map domain errors to HTTP status codes. errors.Is works correctly even
// when the sentinel is wrapped: fmt.Errorf("get account: %w", domain.ErrNotFound).
// The %w verb (Go 1.13+) preserves the error chain for inspection.
var (
	ErrNotFound          = errors.New("resource not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrDuplicatePayment  = errors.New("payment already processed (idempotency)")
	ErrCurrencyMismatch  = errors.New("currency mismatch between accounts")
	ErrInvalidAmount     = errors.New("amount must be positive")
)
