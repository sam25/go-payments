package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-payments/internal/domain"
	"go-payments/pkg/money"
)

// PaymentHandler handles HTTP requests for the payments resource.
type PaymentHandler struct {
	svc domain.PaymentService
}

// NewPaymentHandler creates a PaymentHandler with the given service.
func NewPaymentHandler(svc domain.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

// CreatePaymentRequest is the expected JSON body for POST /v1/payments.
// Amount is in the smallest currency unit (cents for USD, pence for GBP).
// Integer arithmetic eliminates the floating-point rounding errors that
// cause subtle bugs in financial calculations.
type CreatePaymentRequest struct {
	FromAccountID string `json:"from_account_id" binding:"required"`
	ToAccountID   string `json:"to_account_id"   binding:"required"`
	Amount        int64  `json:"amount"          binding:"required,gt=0"`
	Currency      string `json:"currency"        binding:"required,len=3"`
}

// CreatePayment handles POST /v1/payments.
// The Idempotency-Key header is required. It ensures that retrying a
// failed request (e.g. after a network timeout) does not create a duplicate
// payment — one of the hardest problems in payment system design.
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	idempotencyKey := c.GetHeader("Idempotency-Key")
	if idempotencyKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Idempotency-Key header is required"})
		return
	}

	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	amount, err := money.New(req.Amount, req.Currency)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := h.svc.CreatePayment(c.Request.Context(), domain.CreatePaymentRequest{
		IdempotencyKey: idempotencyKey,
		FromAccountID:  req.FromAccountID,
		ToAccountID:    req.ToAccountID,
		Amount:         amount,
	})
	if err != nil {
		// Go pattern — errors.Is for domain error mapping: the handler translates
		// domain errors to HTTP status codes here. The service never touches HTTP.
		switch {
		case errors.Is(err, domain.ErrInsufficientFunds):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		case errors.Is(err, domain.ErrDuplicatePayment):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, domain.ErrCurrencyMismatch):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		case errors.Is(err, domain.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, payment)
}

// GetPayment handles GET /v1/payments/:id.
func (h *PaymentHandler) GetPayment(c *gin.Context) {
	id := c.Param("id")

	payment, err := h.svc.GetPayment(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, payment)
}
