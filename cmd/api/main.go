package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"go-payments/internal/api"
	"go-payments/internal/config"
	"go-payments/internal/service"
)

// main is the composition root — the single place where all concrete types
// are assembled. Every other package depends on interfaces; only main knows
// which concrete implementations are wired together.
//
// Go pattern — thin main: main() only glues things together. It does not
// contain business logic. If a piece of logic could be tested, it lives in
// a package with a testable function, not buried in main().
func main() {
	// 1. Load configuration. Fail fast: if required env vars are missing,
	//    there is no point proceeding.
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// 2. Connect to PostgreSQL via a connection pool.
	//    pgxpool manages concurrent connections automatically — when 100
	//    requests arrive simultaneously, each gets a connection from the pool
	//    rather than opening 100 raw connections to the database.
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to create database pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// 3. Verify the database is reachable before accepting traffic.
	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("database ping failed", "error", err)
		os.Exit(1)
	}
	slog.Info("database connection established")

	// 4. Build the service layer.
	//    store wraps the pool with transaction support.
	//    Services receive the store and return domain interfaces.
	store := service.NewSQLStore(pool)
	svc := &api.Services{
		Account: service.NewAccountService(store),
		Payment: service.NewPaymentService(store),
	}

	// 5. Build the router with all dependencies injected.
	router := api.NewRouter(cfg, pool, svc)

	// 6. Start the HTTP server.
	slog.Info("starting server", "addr", cfg.ServerAddr)
	if err := router.Run(cfg.ServerAddr); err != nil {
		slog.Error("server stopped unexpectedly", "error", err)
		os.Exit(1)
	}
}
