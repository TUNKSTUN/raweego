package routes

import (
	"database/sql"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/middleware"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/infrastructure/payments"
)

func SetupPaymentRoutes(router *gin.RouterGroup, db *sql.DB) {
	stripeSvc := payments.NewStripeService(db)

	paymentsGroup := router.Group("/payments")

	// ── POST /payments/webhooks/stripe (no auth — Stripe calls this) ───────
	paymentsGroup.POST("/webhooks/stripe", func(c *gin.Context) {
		const MaxBodyBytes = int64(65536)
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes)

		payload, err := io.ReadAll(c.Request.Body)
		if err != nil {
			response.Error(c, http.StatusServiceUnavailable, "Error reading request body")
			return
		}

		signatureHeader := c.Request.Header.Get("Stripe-Signature")
		if err := stripeSvc.HandleWebhook(payload, signatureHeader); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "success"})
	})

	// Protected Routes — require Supabase JWT
	protected := paymentsGroup.Use(middleware.SupabaseAuth())

	// ── GET /payments/plans ────────────────────────────────────────────────
	protected.GET("/plans", func(c *gin.Context) {
		response.Success(c, gin.H{
			"plans": []gin.H{
				{
					"id":                     "plan_yearly",
					"name":                   "Premium Yearly",
					"period":                 "yearly",
					"price_usd":              95.88,
					"monthly_equivalent_usd": 7.99,
					"trial_days":             7,
					"stripe_price_id":        "price_yearly_xxx",
				},
				{
					"id":                     "plan_monthly",
					"name":                   "Premium Monthly",
					"period":                 "monthly",
					"price_usd":              12.99,
					"monthly_equivalent_usd": 12.99,
					"trial_days":             7,
					"stripe_price_id":        "price_monthly_xxx",
				},
			},
		})
	})

	// ── GET /payments/subscription ─────────────────────────────────────────
	protected.GET("/subscription", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var plan, status string
		var activeSince time.Time
		var renewsAt, trialEndsAt, canceledAt *time.Time
		var renewalAmount *float64

		err = db.QueryRowContext(c.Request.Context(), `
			SELECT
				COALESCE(plan, 'free'),
				COALESCE(subscription_status, 'ACTIVE'),
				COALESCE(subscription_started_at, created_at),
				subscription_renews_at,
				trial_ends_at,
				subscription_canceled_at,
				subscription_renewal_amount
			FROM users WHERE id = $1
		`, userID).Scan(
			&plan, &status, &activeSince,
			&renewsAt, &trialEndsAt, &canceledAt, &renewalAmount,
		)
		if err != nil {
			// Return free plan defaults if user row missing expected columns
			response.Success(c, gin.H{
				"plan":               "free",
				"status":             "ACTIVE",
				"active_since":       nil,
				"renews_at":          nil,
				"trial_ends_at":      nil,
				"renewal_amount_usd": 0,
				"canceled_at":        nil,
			})
			return
		}

		response.Success(c, gin.H{
			"plan":               plan,
			"status":             status,
			"active_since":       activeSince,
			"renews_at":          renewsAt,
			"trial_ends_at":      trialEndsAt,
			"renewal_amount_usd": renewalAmount,
			"canceled_at":        canceledAt,
		})
	})

	// ── POST /payments/purchase — Validate IAP receipt ─────────────────────
	protected.POST("/purchase", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var req struct {
			Platform      string `json:"platform"       binding:"required,oneof=android ios"`
			ProductID     string `json:"product_id"     binding:"required"`
			PurchaseToken string `json:"purchase_token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		// Map product_id to plan name
		planMap := map[string]string{
			"com.raweego.premium.yearly":  "premium_yearly",
			"com.raweego.premium.monthly": "premium_monthly",
		}
		plan, ok := planMap[req.ProductID]
		if !ok {
			plan = "premium_monthly"
		}

		expiresAt := time.Now().AddDate(0, 1, 0)
		if plan == "premium_yearly" {
			expiresAt = time.Now().AddDate(1, 0, 0)
		}

		// Update user plan in DB
		// In production: validate purchase_token with Google Play / App Store API first
		_, err = db.ExecContext(c.Request.Context(), `
			UPDATE users SET
				plan                        = $2,
				subscription_status         = 'ACTIVE',
				subscription_started_at     = NOW(),
				subscription_renews_at      = $3,
				trial_ends_at               = NULL
			WHERE id = $1
		`, userID, plan, expiresAt)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to activate subscription")
			return
		}

		// Log purchase
		db.ExecContext(c.Request.Context(), `
			INSERT INTO purchase_log (user_id, platform, product_id, purchase_token, plan, expires_at, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
		`, userID, req.Platform, req.ProductID, req.PurchaseToken, plan, expiresAt)

		response.Success(c, gin.H{
			"success":    true,
			"plan":       plan,
			"expires_at": expiresAt,
		})
	})

	// ── POST /payments/restore — Restore purchases ─────────────────────────
	protected.POST("/restore", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var req struct {
			Platform      string `json:"platform"       binding:"required,oneof=android ios"`
			PurchaseToken string `json:"purchase_token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		// Look up most recent purchase for this token
		var plan string
		var expiresAt time.Time
		err = db.QueryRowContext(c.Request.Context(), `
			SELECT plan, expires_at FROM purchase_log
			WHERE purchase_token = $1
			ORDER BY created_at DESC LIMIT 1
		`, req.PurchaseToken).Scan(&plan, &expiresAt)

		if err != nil || expiresAt.Before(time.Now()) {
			// No valid purchase found — user is on free plan
			response.Success(c, gin.H{
				"restored":   false,
				"plan":       "free",
				"expires_at": nil,
			})
			return
		}

		// Re-activate
		db.ExecContext(c.Request.Context(), `
			UPDATE users SET
				plan                    = $2,
				subscription_status     = 'ACTIVE',
				subscription_renews_at  = $3
			WHERE id = $1
		`, userID, plan, expiresAt)

		response.Success(c, gin.H{
			"restored":   true,
			"plan":       plan,
			"expires_at": expiresAt,
		})
	})

	// ── POST /payments/checkout/subscription (Stripe web checkout) ─────────
	protected.POST("/checkout/subscription", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var req struct {
			PriceID string `json:"price_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		url, err := stripeSvc.CreateCheckoutSession(c.Request.Context(), userID, req.PriceID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		response.Success(c, gin.H{"checkout_url": url})
	})
}
