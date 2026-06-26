package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/raweego/backend/internal/api/response"
	"golang.org/x/time/rate"
)

// userLimiter wraps a token bucket with a last-seen timestamp for cleanup.
type userLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// limiterStore holds per-user/IP limiters.
type limiterStore struct {
	mu       sync.Mutex
	limiters map[string]*userLimiter
}

func newLimiterStore() *limiterStore {
	s := &limiterStore{limiters: make(map[string]*userLimiter)}
	go s.cleanup()
	return s
}

// cleanup removes limiters not seen in the last 5 minutes.
func (s *limiterStore) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		for key, l := range s.limiters {
			if time.Since(l.lastSeen) > 5*time.Minute {
				delete(s.limiters, key)
			}
		}
		s.mu.Unlock()
	}
}

func (s *limiterStore) get(key string, rps float64, burst int) *rate.Limiter {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.limiters[key]
	if !ok {
		l = &userLimiter{limiter: rate.NewLimiter(rate.Limit(rps), burst)}
		s.limiters[key] = l
	}
	l.lastSeen = time.Now()
	return l.limiter
}

// ─── Public Middleware Constructors ───────────────────────────────────────────

// RateLimit applies a per-user (or per-IP for unauthenticated) token bucket.
// rps = sustained requests per second, burst = max burst allowance.
func RateLimit(rps float64, burst int) gin.HandlerFunc {
	store := newLimiterStore()
	return func(c *gin.Context) {
		key := rateLimitKey(c)
		if !store.get(key, rps, burst).Allow() {
			c.Header("Retry-After", "1")
			response.Error(c, http.StatusTooManyRequests, "Rate limit exceeded. Please slow down.")
			c.Abort()
			return
		}
		c.Next()
	}
}

// TieredRateLimit applies different limits for free vs premium users.
func TieredRateLimit(freeRPS, premiumRPS float64, freeBurst, premiumBurst int) gin.HandlerFunc {
	freeStore := newLimiterStore()
	premiumStore := newLimiterStore()

	return func(c *gin.Context) {
		key := rateLimitKey(c)
		plan, _ := c.Get("user_plan") // Set by EntitlementMiddleware if present

		isPremium := plan == "premium_monthly" || plan == "premium_yearly" || plan == "lifetime"

		var allowed bool
		if isPremium {
			allowed = premiumStore.get(key, premiumRPS, premiumBurst).Allow()
		} else {
			allowed = freeStore.get(key, freeRPS, freeBurst).Allow()
		}

		if !allowed {
			c.Header("Retry-After", "1")
			response.Error(c, http.StatusTooManyRequests, "Rate limit exceeded. Upgrade for higher limits.")
			c.Abort()
			return
		}
		c.Next()
	}
}

// rateLimitKey returns the user ID if authenticated, otherwise the client IP.
func rateLimitKey(c *gin.Context) string {
	if uid, exists := c.Get("user_id"); exists {
		return fmt.Sprintf("user:%v", uid)
	}
	return fmt.Sprintf("ip:%s", c.ClientIP())
}
