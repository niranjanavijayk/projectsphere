package handler // Part of the "handler" package

// Imports
import (
	"errors"
	"log/slog"
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/service"
)

// respondError is the ONE place that turns service errors into HTTP responses.
// Unknown errors become a generic 500 and are only written to the log.
// Turns service errors into HTTP status codes
func respondError(c *gin.Context, err error) {
	// Message comes from error
	message := err.Error()
	var appErr *service.AppError

	// Check the condition
	if !errors.As(err, &appErr) {
		// Keep a value in message
		message = ""
	}

	// Choose one case
	switch {
	// When this case matches
	case errors.Is(err, service.ErrNotFound):
		// Reply not found with JSON
		c.JSON(http.StatusNotFound, gin.H{"code": "NOT_FOUND", "message": message})

	// When this case matches
	case errors.Is(err, service.ErrForbidden):
		// Reply forbidden with JSON
		c.JSON(http.StatusForbidden, gin.H{"code": "FORBIDDEN", "message": message})

	// When this case matches
	case errors.Is(err, service.ErrConflict):
		// Reply conflict with JSON
		c.JSON(http.StatusConflict, gin.H{"code": "CONFLICT", "message": message})

	// When this case matches
	case errors.Is(err, service.ErrInvalid):
		// Reply bad request with JSON
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": message})

	// When this case matches
	case errors.Is(err, service.ErrTooLarge):
		// Reply request entity too large with JSON
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"code": "FILE_TOO_LARGE", "message": message})

	// Otherwise
	default:
		slog.Error("unexpected error", "error", err, "path", c.FullPath())

		// Reply internal server error with JSON
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL_ERROR", "message": "something went wrong"})
	}
}

// Bad request
func badRequest(c *gin.Context, message string) {
	// Reply bad request with JSON
	c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": message})
}
