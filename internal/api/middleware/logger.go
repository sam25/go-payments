package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger returns a gin.HandlerFunc that writes a structured log entry for
// each request after it completes.
//
// Go standard library note: log/slog was added in Go 1.21 and produces
// structured key-value output (JSON or text). Using stdlib here avoids
// pulling in zerolog or zap for a task the standard library now handles.
// Reaching for external loggers is only warranted for very high throughput
// (>100k req/s) or custom sink requirements.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Call the next handler in the middleware chain.
		// Everything after c.Next() runs after the response is written.
		c.Next()

		slog.Info("request",
			"method",  c.Request.Method,
			"path",    c.Request.URL.Path,
			"status",  c.Writer.Status(),
			"latency", time.Since(start).String(),
			"ip",      c.ClientIP(),
		)
	}
}
