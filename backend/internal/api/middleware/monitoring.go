package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Monitoring tracks handler call times, statuses, and logs it.
// In a production environment, this would push metrics to Prometheus or DataDog.
func Monitoring() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// Log post-processing metrics
		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path

		log.Printf("[MONITOR] %s %s | Status: %d | Latency: %v", method, path, status, latency)
	}
}
