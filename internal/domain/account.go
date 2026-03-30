package domain

import (
	"context"
	"time"

	"go-payments/pkg/money"
)

// Account represents a ledger account that holds a balance and can
// send or receive payments.
type Account struct {
	ID        string
	OwnerName string
	Balance   money.Money
	CreatedAt time.Time
	UpdatedAt time.Time
}

// AccountService defines the business operations available on accounts.
//
// Go pattern — implicit interfaces: any struct that implements these four methods
// satisfies AccountService without any declaration. This means the service package
// can return a concrete *accountService while callers only see this interface.
// Swapping in a mock for tests requires no extra framework.
type AccountService interface {
	CreateAccount(ctx context.Context, ownerName string, currency string) (*Account, error)
	GetAccount(ctx context.Context, id string) (*Account, error)
	// Debit subtracts amount from the account balance. Returns ErrInsufficientFunds
	// if the balance would go negative.
	Debit(ctx context.Context, accountID string, amount money.Money) error
	// Credit adds amount to the account balance.
	Credit(ctx context.Context, accountID string, amount money.Money) error
}
