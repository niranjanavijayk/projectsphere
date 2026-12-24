package middleware // Part of the "middleware" package

// Imports
import (
	"log/slog"
	"time"

	// Imports
	"github.com/gin-gonic/gin"
)

// AccessLog writes one structured log line per request.
func AccessLog(log *slog.Logger) gin.HandlerFunc {
	// Return the result
	return func(c *gin.Context) {
		// Start comes from now
		start := time.Now()
		c.Next()
		log.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"request_id", GetRequestID(c),
			"client_ip", c.ClientIP(),
		)
	}
}
