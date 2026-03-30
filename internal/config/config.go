package config

import (
	"errors"
	"os"
)

// Config holds all runtime configuration read from environment variables.
//
// Go pattern — no global config singleton: Config is a plain struct passed
// explicitly to each component that needs it. This makes dependencies visible
// (you can see exactly what a function needs) and makes testing easy (pass a
// test config, no need to patch globals).
type Config struct {
	// ServerAddr is the address the HTTP server listens on, e.g. ":8080".
	ServerAddr string
	// DatabaseURL is the full PostgreSQL connection string,
	// e.g. "postgres://chipay:chipay@localhost:5432/chipay?sslmode=disable".
	DatabaseURL string
	// LogLevel controls log verbosity: "debug" or "info".
	LogLevel string
}

// Load reads configuration from environment variables and returns a validated Config.
// Returns an error if any required variable is missing.
//
// Go pattern — fail fast: returning (*Config, error) forces the caller to handle
// misconfiguration before any resources are allocated. There is no way to
// accidentally use a zero-value Config with an empty DatabaseURL.
func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL environment variable is required")
	}

	serverAddr := os.Getenv("SERVER_ADDR")
	if serverAddr == "" {
		serverAddr = ":8080"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	return &Config{
		ServerAddr:  serverAddr,
		DatabaseURL: dbURL,
		LogLevel:    logLevel,
	}, nil
}
