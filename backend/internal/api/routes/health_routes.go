package routes

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/raweego/backend/internal/infrastructure/tts"
)

var startTime = time.Now()

// buildVersion is injected via ldflags in production: -ldflags "-X main.buildVersion=v1.2.3"
var buildVersion = os.Getenv("APP_VERSION")

type healthCheck struct {
	Status  string                 `json:"status"`
	Version string                 `json:"version"`
	Uptime  string                 `json:"uptime"`
	Checks  map[string]checkResult `json:"checks,omitempty"`
}

type checkResult struct {
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
}

// LivenessHandler — /health and /health/live
// Simple: returns 200 if the process is running. No DB check.
func LivenessHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"version": buildVersion,
			"uptime":  time.Since(startTime).Round(time.Second).String(),
		})
	}
}

// ReadinessHandler — /health/ready
// Full dependency check: DB + TTS providers.
// Returns 503 if any critical dependency is down.
func ReadinessHandler(db *sql.DB, ttsReg *tts.ProviderRegistry) gin.HandlerFunc {
	return func(c *gin.Context) {
		checks := map[string]checkResult{}
		overall := "ok"

		// 1. Database ping
		t0 := time.Now()
		if err := db.PingContext(c.Request.Context()); err != nil {
			checks["database"] = checkResult{Status: "fail", Message: "database unreachable"}
			overall = "down"
		} else {
			checks["database"] = checkResult{
				Status:    "ok",
				LatencyMs: time.Since(t0).Milliseconds(),
			}
		}

		// 2. TTS provider health (non-critical — degraded if any fail)
		if ttsReg != nil {
			for _, p := range ttsReg.Providers() {
				name := p.GetProviderName()
				if err := p.HealthCheck(c.Request.Context()); err != nil {
					checks["tts_"+name] = checkResult{Status: "warn", Message: err.Error()}
					if overall == "ok" {
						overall = "degraded"
					}
				} else {
					checks["tts_"+name] = checkResult{Status: "ok"}
				}
			}
		}

		// 3. Queue depth (informational)
		var queueDepth int
		db.QueryRowContext(c.Request.Context(),
			`SELECT COUNT(*) FROM voice_generation_queue WHERE status = 'pending'`,
		).Scan(&queueDepth)
		queueStatus := "ok"
		if queueDepth > 500 {
			queueStatus = "warn"
		}
		checks["queue"] = checkResult{
			Status:  queueStatus,
			Message: fmt.Sprintf("%d pending jobs", queueDepth),
		}

		statusCode := http.StatusOK
		if overall == "down" {
			statusCode = http.StatusServiceUnavailable
		}

		c.JSON(statusCode, healthCheck{
			Status:  overall,
			Version: buildVersion,
			Uptime:  time.Since(startTime).Round(time.Second).String(),
			Checks:  checks,
		})
	}
}
