package api

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-payments/internal/api/handlers"
	"go-payments/internal/api/middleware"
	"go-payments/internal/config"
	"go-payments/internal/domain"
)

// Services bundles all service layer dependencies passed to the router.
// Using a struct keeps NewRouter's signature stable as new services are added —
// adding a new service is a one-line change to this struct, not a signature break.
type Services struct {
	Account domain.AccountService
	Payment domain.PaymentService
}

// NewRouter creates and configures the gin.Engine.
// Routes are registered here; all handler logic lives in the handlers package.
//
// Go pattern — explicit middleware: gin.New() gives a bare engine with no
// middleware. We attach Recovery and Logger explicitly. gin.Default() would
// silently add its own versions — hiding the dependency and making it harder
// to swap implementations or understand what runs on each request.
func NewRouter(cfg *config.Config, db *pgxpool.Pool, svc *Services) *gin.Engine {
	if cfg.LogLevel != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())

	// Health check — no auth, no versioning, must always be reachable.
	healthH := handlers.NewHealthHandler(db)
	r.GET("/health", healthH.Health)

	// API v1 — versioned group so future /v2 routes can coexist.
	v1 := r.Group("/v1")
	{
		accountH := handlers.NewAccountHandler(svc.Account)
		v1.POST("/accounts", accountH.CreateAccount)
		v1.GET("/accounts/:id", accountH.GetAccount)

		paymentH := handlers.NewPaymentHandler(svc.Payment)
		v1.POST("/payments", paymentH.CreatePayment)
		v1.GET("/payments/:id", paymentH.GetPayment)
	}

	return r
}
