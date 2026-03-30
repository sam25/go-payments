package domain

import (
	"context"
	"time"

	"go-payments/pkg/money"
)

// PaymentStatus represents the lifecycle state of a payment.
// Using a named string type (not a plain string) prevents accidentally passing
// an arbitrary string where a status is expected — the compiler catches it.
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
)

// Payment represents a transfer of funds between two accounts.
//
// IdempotencyKey is supplied by the API client and stored with a UNIQUE
// constraint in the database. If a client retries due to a network failure,
// the second request finds the existing payment and returns it unchanged,
// preventing double-charges.
type Payment struct {
	ID             string
	IdempotencyKey string
	FromAccountID  string
	ToAccountID    string
	Amount         money.Money
	Status         PaymentStatus
	CreatedAt      time.Time
}

// CreatePaymentRequest holds the parameters for initiating a new payment.
// It lives in the domain layer (not the HTTP layer) so the PaymentService
// can be called directly in tests without constructing gin contexts.
type CreatePaymentRequest struct {
	IdempotencyKey string
	FromAccountID  string
	ToAccountID    string
	Amount         money.Money
}

// PaymentService defines the business operations available on payments.
type PaymentService interface {
	CreatePayment(ctx context.Context, req CreatePaymentRequest) (*Payment, error)
	GetPayment(ctx context.Context, id string) (*Payment, error)
}
