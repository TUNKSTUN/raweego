package routes

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/middleware"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/usecase"
)

func SetupPodcastRoutes(router *gin.RouterGroup, db *sql.DB, podcastSvc *usecase.PodcastService, entitlementSvc *usecase.EntitlementService) {
	podcasts := router.Group("/podcasts")

	// ── GET /podcasts/explore (Public) ──────────────────────────────────────
	podcasts.GET("/explore", func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(), `
			SELECT p.id, p.title, p.created_at, u.name 
			FROM podcasts p
			JOIN users u ON u.id = p.user_id
			WHERE p.is_public = true AND p.status = 'READY'
			ORDER BY p.created_at DESC LIMIT 50
		`)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		var results []gin.H
		for rows.Next() {
			var id, title, author string
			var createdAt time.Time
			if err := rows.Scan(&id, &title, &createdAt, &author); err == nil {
				results = append(results, gin.H{
					"id":         id,
					"title":      title,
					"author":     author,
					"created_at": createdAt,
				})
			}
		}

		response.Success(c, gin.H{"podcasts": results})
	})

	// ── GET /podcasts/audio/:lineId ─────────────────────────────────────────
	podcasts.GET("/audio/:lineId", func(c *gin.Context) {
		// Mock endpoint for PiperTTS direct streaming
		c.Data(http.StatusOK, "audio/wav", []byte("mock audio data"))
	})

	// ── Auth Required Routes ────────────────────────────────────────────────
	authPodcasts := podcasts.Use(middleware.SupabaseAuth())

	// ── POST /podcasts/generate ─────────────────────────────────────────────
	authPodcasts.POST("/generate", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		var req struct {
			DocumentID string `json:"document_id" binding:"required"`
			Title      string `json:"title" binding:"required"`
			Tier       string `json:"tier" binding:"required"` // "standard" or "premium"
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		docID, err := uuid.Parse(req.DocumentID)
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.ErrInvalidDocumentID)
			return
		}

		// Process Tokens
		walletCost := 100 // Example cost
		if req.Tier == "premium" {
			// Check premium limits
			var bal int
			db.QueryRowContext(c.Request.Context(), "SELECT premium_credits FROM user_wallets WHERE user_id = $1", userID).Scan(&bal)
			if bal < walletCost {
				response.Error(c, http.StatusPaymentRequired, "Insufficient premium credits")
				return
			}
			db.ExecContext(c.Request.Context(), "UPDATE user_wallets SET premium_credits = premium_credits - $1 WHERE user_id = $2", walletCost, userID)
		} else {
			// Standard uses piper
			var bal int
			db.QueryRowContext(c.Request.Context(), "SELECT standard_credits FROM user_wallets WHERE user_id = $1", userID).Scan(&bal)
			if bal < walletCost {
				response.Error(c, http.StatusPaymentRequired, "Insufficient standard credits")
				return
			}
			db.ExecContext(c.Request.Context(), "UPDATE user_wallets SET standard_credits = standard_credits - $1 WHERE user_id = $2", walletCost, userID)
		}

		podcastID, err := podcastSvc.GeneratePodcast(c.Request.Context(), userID, docID, req.Title)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		response.Success(c, gin.H{
			"podcast_id": podcastID,
			"message":    response.MsgPodcastStarted,
		})
	})
	
	// ── PUT /podcasts/:id/visibility ────────────────────────────────────────
	authPodcasts.PUT("/:id/visibility", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))
		podID, _ := uuid.Parse(c.Param("id"))

		var req struct {
			IsPublic bool `json:"is_public"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		_, err := db.ExecContext(c.Request.Context(), "UPDATE podcasts SET is_public = $1 WHERE id = $2 AND user_id = $3", req.IsPublic, podID, userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		
		response.Success(c, gin.H{"status": "visibility updated"})
	})
}
