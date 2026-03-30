package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-payments/internal/domain"
)

// AccountHandler handles HTTP requests for the accounts resource.
// It depends on domain.AccountService — an interface — not the concrete
// implementation. This means tests can pass in a mock service without
// starting a database.
type AccountHandler struct {
	svc domain.AccountService
}

// NewAccountHandler creates an AccountHandler with the given service.
func NewAccountHandler(svc domain.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

// CreateAccountRequest is the expected JSON body for POST /v1/accounts.
//
// Go pattern — request/response types in the handler layer: these structs
// know about JSON tags and HTTP validation. The domain.Account type knows
// neither. Keeping HTTP concerns out of the domain means business logic
// is testable without constructing HTTP request objects.
type CreateAccountRequest struct {
	OwnerName string `json:"owner_name" binding:"required"`
	// Currency must be a 3-character ISO 4217 code: "USD", "EUR", "GBP".
	// gin validates this with the "len=3" tag and returns 400 automatically.
	Currency string `json:"currency" binding:"required,len=3"`
}

// CreateAccount handles POST /v1/accounts.
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account, err := h.svc.CreateAccount(c.Request.Context(), req.OwnerName, req.Currency)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, account)
}

// GetAccount handles GET /v1/accounts/:id.
func (h *AccountHandler) GetAccount(c *gin.Context) {
	id := c.Param("id")

	account, err := h.svc.GetAccount(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, account)
}
