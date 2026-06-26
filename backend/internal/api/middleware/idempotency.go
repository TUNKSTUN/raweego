package middleware

import (
	"bytes"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

// responseCapture wraps gin.ResponseWriter to capture body + status for caching.
type responseCapture struct {
	gin.ResponseWriter
	status int
	body   []byte
}

func (r *responseCapture) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *responseCapture) Write(b []byte) (int, error) {
	r.body = append(r.body, b...)
	return r.ResponseWriter.Write(b)
}

// Idempotency prevents duplicate processing of POST requests.
// Clients send `Idempotency-Key: <uuid>` header. On the first request the
// response is cached for 24 hours. Subsequent requests with the same key
// return the cached response immediately without re-executing the handler.
//
// Requires an `idempotency_keys` table (created in migration 009).
func Idempotency(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only apply to mutating methods
		if c.Request.Method != http.MethodPost &&
			c.Request.Method != http.MethodPut &&
			c.Request.Method != http.MethodPatch {
			c.Next()
			return
		}

		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			c.Next()
			return
		}

		// Check for a cached response
		var cachedResponse []byte
		var cachedStatus int
		err := db.QueryRowContext(c.Request.Context(),
			`SELECT response_body, response_status FROM idempotency_keys
			 WHERE key = $1 AND expires_at > NOW()`,
			key,
		).Scan(&cachedResponse, &cachedStatus)

		if err == nil {
			// Return cached response
			c.Header("X-Idempotent-Replayed", "true")
			c.Data(cachedStatus, "application/json", cachedResponse)
			c.Abort()
			return
		}

		// Capture the actual response
		capture := &responseCapture{ResponseWriter: c.Writer, status: 200}
		c.Writer = capture
		c.Next()

		// Cache successful responses (2xx only)
		if capture.status >= 200 && capture.status < 300 && len(capture.body) > 0 {
			db.ExecContext(c.Request.Context(), `
				INSERT INTO idempotency_keys (key, response_body, response_status, expires_at)
				VALUES ($1, $2, $3, NOW() + INTERVAL '24 hours')
				ON CONFLICT (key) DO NOTHING
			`, key, capture.body, capture.status)
		}
	}
}

// bufferPool reuses byte buffers for response capture.
var _ = bytes.NewBuffer // imported for potential future use
