package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Recovery returns a gin.HandlerFunc that catches panics, logs them,
// and returns a 500 JSON response instead of crashing the server process.
//
// We use gin.New() (not gin.Default()) so that we control exactly which
// middleware runs. This Recovery is the explicit replacement for the one
// silently included by gin.Default(). Explicit > implicit in production code.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				slog.Error("panic recovered",
					"error", err,
					"method", c.Request.Method,
					"path",   c.Request.URL.Path,
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "internal server error",
				})
			}
		}()
		c.Next()
	}
}
