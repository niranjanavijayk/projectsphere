package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Security adds safe response headers and caps non-upload request bodies at 1 MB.
func Security() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Cache-Control", "no-store")
		if !strings.HasPrefix(c.ContentType(), "multipart/") {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		}
		c.Next()
	}
}

// LoginLimit blocks an address after 10 failed sign-ins within one minute.
// It is kept in memory, so it only works for a single API instance.
func LoginLimit() gin.HandlerFunc {
	var mu sync.Mutex
	failures := map[string]int{}
	reset := time.Now().Add(time.Minute)
	return func(c *gin.Context) {
		ip := c.ClientIP()
		mu.Lock()
		if time.Now().After(reset) {
			clear(failures)
			reset = time.Now().Add(time.Minute)
		}
		blocked := failures[ip] >= 10
		mu.Unlock()
		if blocked {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": "rate_limited", "message": "Too many failed sign-ins. Try again in a minute."})
			return
		}
		c.Next()
		if c.Writer.Status() == http.StatusUnauthorized {
			mu.Lock()
			failures[ip]++
			mu.Unlock()
		}
	}
}
