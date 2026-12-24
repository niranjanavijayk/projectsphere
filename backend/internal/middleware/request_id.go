package middleware // Part of the "middleware" package

// Imports
import (
	"crypto/rand"
	"encoding/hex"
	"regexp"

	// Imports
	"github.com/gin-gonic/gin"
)

// RequestIDHeader is the HTTP header that carries the request id.
const RequestIDHeader = "X-Request-ID"

const requestIDKey = "request_id"

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// RequestID gives every request an id so log lines can be tied together.
// A client-sent id is reused only if it is short and made of safe characters
// (this prevents log injection).
func RequestID() gin.HandlerFunc {
	// Return the result
	return func(c *gin.Context) {
		// Id comes from get header
		id := c.GetHeader(RequestIDHeader)

		// Check the condition
		if !validRequestID.MatchString(id) {
			// Id comes from new ID
			id = newID()
		}
		c.Set(requestIDKey, id)
		c.Header(RequestIDHeader, id)
		c.Next()
	}
}

// GetRequestID returns the id set by the RequestID middleware.
func GetRequestID(c *gin.Context) string {
	// Return the result
	return c.GetString(requestIDKey)
}

// New ID
func newID() string {
	// B comes from make
	b := make([]byte, 8)
	_, _ = rand.Read(b)

	// Return the result
	return hex.EncodeToString(b)
}
