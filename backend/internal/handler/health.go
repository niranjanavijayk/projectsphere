package handler // Part of the "handler" package

// Imports
import (
	"context"
	"net/http"
	"time"

	// Imports
	"github.com/gin-gonic/gin"
)

// Pinger is anything that can check its own connection (our database Store).
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler answers the health check endpoint.
type HealthHandler struct {
	db Pinger
}

// NewHealthHandler creates a health handler that also checks the database.
func NewHealthHandler(db Pinger) *HealthHandler {
	// Return the result
	return &HealthHandler{db: db}
}

// Check returns 200 when the API and database are up, 503 otherwise.
func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	// Runs when this function ends
	defer cancel()

	// Run it and check for an error
	if err := h.db.Ping(ctx); err != nil {
		// Reply service unavailable with JSON
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable", "database": "down"})

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "up"})
}
