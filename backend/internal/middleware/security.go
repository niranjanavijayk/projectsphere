package middleware // Request checks live here

// Imports
import (
	"net/http"
	"strings"
	"sync"
	"time"

	// Imports
	"github.com/gin-gonic/gin"
)

// Security adds safe response headers and caps non-upload request bodies at 1 MB.
func Security() gin.HandlerFunc {
	// Runs on every request it covers
	return func(c *gin.Context) {
		// Safety headers for every response
		c.Header("X-Content-Type-Options", "nosniff")

		// Other sites cannot put this app in a frame
		c.Header("X-Frame-Options", "DENY")

		// Do not send the page address elsewhere
		c.Header("Referrer-Policy", "no-referrer")

		// Do not cache responses
		c.Header("Cache-Control", "no-store")

		// Not a file upload?
		if !strings.HasPrefix(c.ContentType(), "multipart/") {
			// Limit the body to 1 MB
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		}

		// Continue to the next step
		c.Next()
	}
}

// LoginLimit blocks an address after 10 failed sign-ins within one minute.
// It is kept in memory, so it only works for a single API instance.
func LoginLimit() gin.HandlerFunc {
	// Lock so requests take turns
	var mu sync.Mutex

	// Wrong tries counted per IP address
	failures := map[string]int{}

	// When the count restarts
	reset := time.Now().Add(time.Minute)

	// Runs on each login request
	return func(c *gin.Context) {
		// Caller's IP address
		ip := c.ClientIP()

		// Lock before touching the counts
		mu.Lock()

		// Has the minute passed?
		if time.Now().After(reset) {
			// Forget old counts
			clear(failures)

			// Start a new minute
			reset = time.Now().Add(time.Minute)
		}
		// Block an address after 10 failed logins in a minute
		blocked := failures[ip] >= 10

		// Unlock
		mu.Unlock()

		// If blocked
		if blocked {
			// Reply 429 and stop
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": "rate_limited", "message": "Too many failed sign-ins. Try again in a minute."})

			// Do nothing more
			return
		}

		// Run the login handler
		c.Next()

		// Did it fail with 401?
		if c.Writer.Status() == http.StatusUnauthorized {
			// Lock
			mu.Lock()

			// Count one wrong try
			failures[ip]++

			// Unlock
			mu.Unlock()
		}
	}
}
