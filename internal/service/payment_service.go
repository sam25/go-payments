package service

import (
	"context"

	"go-payments/internal/domain"
)

type paymentService struct {
	store Store
}

// NewPaymentService creates a PaymentService backed by the given Store.
func NewPaymentService(store Store) domain.PaymentService {
	return &paymentService{store: store}
}

// CreatePayment initiates a payment with idempotency and atomicity guarantees.
//
// Full implementation (coming in the next phase) will:
//  1. Look up the payment by IdempotencyKey — if already completed, return it.
//  2. Wrap all writes in store.ExecTx to guarantee atomicity:
//     a. Fetch and lock both accounts (SELECT ... FOR UPDATE).
//     b. Verify FromAccount has sufficient balance.
//     c. Verify currencies match.
//     d. INSERT payment row (status = pending).
//     e. INSERT two ledger entries: debit FromAccount, credit ToAccount.
//     f. UPDATE both account balances.
//     g. UPDATE payment status to completed.
//
// Go concurrency note: goroutines are NOT used here even though this is a
// concurrency project. Goroutines are for independent parallel work. These
// steps are sequentially dependent — each depends on the prior result.
// The concurrency lesson appears in bulk operations (e.g. fetching enrichment
// data for many payments in parallel using errgroup).
func (s *paymentService) CreatePayment(ctx context.Context, req domain.CreatePaymentRequest) (*domain.Payment, error) {
	// TODO: implement idempotency check + atomic double-entry transaction
	return nil, domain.ErrNotFound
}

func (s *paymentService) GetPayment(ctx context.Context, id string) (*domain.Payment, error) {
	// TODO: call store.GetPayment; map pgx.ErrNoRows -> domain.ErrNotFound
	return nil, domain.ErrNotFound
}
