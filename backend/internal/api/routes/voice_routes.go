package routes

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/middleware"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/domain"
	"github.com/raweego/backend/internal/infrastructure/tts"
	"github.com/raweego/backend/internal/usecase"
)

func SetupVoiceRoutes(api *gin.RouterGroup, db *sql.DB, voiceService *usecase.VoiceService, entitlementSvc *usecase.EntitlementService) {
	voices := api.Group("/voice") // Changed from /voices to match api.js

	authVoices := voices.Group("").Use(middleware.SupabaseAuth())

	authVoices.GET("/providers", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))
		isPremium := entitlementSvc.IsPremium(c.Request.Context(), userID)

		rows, err := db.QueryContext(c.Request.Context(), `SELECT DISTINCT provider FROM voices`)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to fetch providers")
			return
		}
		defer rows.Close()

		var providers []gin.H
		for rows.Next() {
			var provider string
			if err := rows.Scan(&provider); err != nil {
				continue
			}
			
			// Filter based on entitlements
			if !isPremium && provider != "pipertts" {
				continue
			}

			name := provider
			if provider == "pipertts" {
				name = "PiperTTS (Free)"
			} else if provider == "elevenlabs" {
				name = "ElevenLabs (Premium)"
			} else if provider == "openai" {
				name = "OpenAI (Premium)"
			} else if provider == "cloned" {
				name = "Cloned Voices (Premium)"
			}
			providers = append(providers, gin.H{"id": provider, "name": name})
		}
		c.JSON(http.StatusOK, gin.H{"data": providers})
	})

	authVoices.GET("/providers/:provider/voices", func(c *gin.Context) {
		provider := c.Param("provider")
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))
		isPremium := entitlementSvc.IsPremium(c.Request.Context(), userID)

		limitClause := ""
		if provider == "pipertts" {
			limitClause = "LIMIT 5"
		}

		var rows *sql.Rows
		var err error

		if provider == "cloned" {
			rows, err = db.QueryContext(c.Request.Context(), `
				SELECT id, display_name as name 
				FROM voice_profiles 
				WHERE owner_user_id = $1 AND status = 'ready'
				ORDER BY created_at ASC
			`, userID)
		} else {
			query := `
				SELECT vp.id, vp.name 
				FROM voice_packs vp 
				JOIN voices v ON v.id = vp.default_voice_id 
				WHERE v.provider = $1 AND vp.is_active = true
				ORDER BY vp.created_at ASC
				` + limitClause
			rows, err = db.QueryContext(c.Request.Context(), query, provider)
		}

		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to fetch voices")
			return
		}
		defer rows.Close()

		var voiceData []gin.H
		for rows.Next() {
			var id, name string
			if err := rows.Scan(&id, &name); err != nil {
				continue
			}
			isLocked := !isPremium && provider != "pipertts"
			voiceData = append(voiceData, gin.H{"id": id, "name": name, "is_locked": isLocked})
		}
		
		if voiceData == nil {
			voiceData = []gin.H{} // return empty array instead of null
		}
		
		c.JSON(http.StatusOK, gin.H{"data": voiceData})
	})

	authVoices.POST("/preferences", func(c *gin.Context) {
		var req struct {
			DocumentID  string `json:"document_id" binding:"required"`
			VoicePackID string `json:"voice_pack_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		// Reset narration to use new voice pack
		_, err := db.ExecContext(c.Request.Context(), `
			UPDATE narrations SET voice_pack_id = $1 WHERE document_id = $2
		`, req.VoicePackID, req.DocumentID)
		
		if err == nil {
			// Wipe cache so new manifest is built
			db.ExecContext(c.Request.Context(), `DELETE FROM audio_manifest_cache WHERE document_id = $1`, req.DocumentID)
			
			// Reset all chunks for this document's narration to pending
			db.ExecContext(c.Request.Context(), `
				UPDATE audio_chunks SET status = 'pending', audio_url = NULL 
				WHERE narration_id = (SELECT id FROM narrations WHERE document_id = $1 LIMIT 1)
			`, req.DocumentID)

			// Re-queue chunks for generation
			db.ExecContext(c.Request.Context(), `
				INSERT INTO voice_generation_queue (chunk_id, text_payload, priority, status)
				SELECT c.id, 
				       (SELECT string_agg(ds.text, ' ' ORDER BY ds.sentence_index) 
				        FROM document_sentences ds 
				        WHERE ds.document_id = $1 
				          AND ds.sentence_index >= c.start_sentence 
				          AND ds.sentence_index <= c.end_sentence),
				       100, 'queued'
				FROM audio_chunks c
				WHERE c.narration_id = (SELECT id FROM narrations WHERE document_id = $1 LIMIT 1)
				ON CONFLICT (chunk_id) DO UPDATE SET status = 'queued', priority = 100, updated_at = NOW()
			`, req.DocumentID)
		}

		c.JSON(http.StatusOK, gin.H{"status": "saved"})
	})

	voices.GET("/preview/:id", func(c *gin.Context) {
		packID := c.Param("id")
		
		var providerVoiceID string
		err := db.QueryRowContext(c.Request.Context(), `
			SELECT v.provider_voice_id 
			FROM voice_packs vp 
			JOIN voices v ON v.id = vp.default_voice_id 
			WHERE vp.id = $1
		`, packID).Scan(&providerVoiceID)
		
		if err != nil {
			response.Error(c, http.StatusNotFound, "Voice not found")
			return
		}

		piperProvider := tts.NewPiperTTSProvider("localhost:50051")
		audio, err := piperProvider.GenerateAudio(c.Request.Context(), "Hi there! I am your personal AI narrator. Here is a sample of how I sound.", domain.Voice{ProviderVoiceID: providerVoiceID})
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		
		c.Data(http.StatusOK, "audio/wav", audio)
	})

	// AI Engine Sub-routes (High Performance Neural Synthesis)
	// These routes simulate triggering the Python/OpenAI TTS inference queue
	narrations := api.Group("/narrations")

	// Trigger audio generation queue for a specific chapter/document
	narrations.GET("/continue", func(c *gin.Context) {
		docIDStr := c.Query("document_id")
		docID, err := uuid.Parse(docIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": response.ErrInvalidDocumentID})
			return
		}

		// --- PiperTTS Free Tier Architecture ---
		// In a real scenario, extract userID from JWT
		// userID := c.Get("userID")
		// isPremium := userSvc.CheckPremiumStatus(userID)
		isPremium := false // mock for local testing

		if !isPremium {
			// Check chunk count from Redis or DB
			// chunksUsed := usageTracker.GetChunksUsed(userID)
			chunksUsed := 5 // mock usage

			freeLimit := 5 // PiperTTS free usage limit
			if chunksUsed >= freeLimit {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":               "free_tier_exhausted",
					"message":             response.ErrFreeTierExhausted,
					"requires_client_tts": true,
				})
				return
			}
		}

		err = voiceService.ProcessNextChunk(c.Request.Context(), docID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Increment usage if successful
		// usageTracker.IncrementChunks(userID)

		c.JSON(http.StatusOK, gin.H{"status": "audio chunk generation queued"})
	})
}
