package service

import (
	"context"

	"go-payments/internal/domain"
	"go-payments/pkg/money"
)

type accountService struct {
	store Store
}

// NewAccountService creates an AccountService backed by the given Store.
// The return type is the domain.AccountService interface — callers depend on
// the interface, not the concrete *accountService. This is how Go achieves
// dependency inversion without a framework.
func NewAccountService(store Store) domain.AccountService {
	return &accountService{store: store}
}

func (s *accountService) CreateAccount(ctx context.Context, ownerName string, currency string) (*domain.Account, error) {
	// TODO: validate inputs, call store.CreateAccount query (after sqlc generate),
	// map the returned DB row to a domain.Account.
	return nil, domain.ErrNotFound
}

func (s *accountService) GetAccount(ctx context.Context, id string) (*domain.Account, error) {
	// TODO: call store.GetAccount; map pgx.ErrNoRows -> domain.ErrNotFound so
	// the handler can return 404 without knowing about pgx internals.
	return nil, domain.ErrNotFound
}

func (s *accountService) Debit(ctx context.Context, accountID string, amount money.Money) error {
	// TODO: fetch account, verify balance >= amount, call UpdateAccountBalance
	// with a negative delta. Return domain.ErrInsufficientFunds if balance is too low.
	return domain.ErrNotFound
}

func (s *accountService) Credit(ctx context.Context, accountID string, amount money.Money) error {
	// TODO: call UpdateAccountBalance with a positive delta.
	return domain.ErrNotFound
}
