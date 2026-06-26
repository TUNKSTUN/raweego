package routes

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/domain"
	"github.com/raweego/backend/internal/infrastructure/storage"
	"github.com/raweego/backend/internal/infrastructure/tts"
	"github.com/raweego/backend/internal/usecase"
)

func SetupNarrationRoutes(r *gin.RouterGroup, db *sql.DB, narrationSvc *usecase.NarrationService, storageProv storage.StorageProvider) {
	narrations := r.Group("/narrations")

	// ── GET /narrations/stream/:chunk_id ────────────────────────────────────
	narrations.GET("/stream/:chunk_id", func(c *gin.Context) {
		chunkID := c.Param("chunk_id")
		
		// 1. Fetch chunk and text payload
		var text string
		var providerUsed string
		var providerVoiceID string
		var narrationID string
		var actualVoiceID string
		
		err := db.QueryRowContext(c.Request.Context(), `
			SELECT 
			  (SELECT string_agg(ds.text, ' ' ORDER BY ds.sentence_index) 
			   FROM document_sentences ds 
			   WHERE ds.document_id = n.document_id 
			     AND ds.sentence_index >= ac.start_sentence 
			     AND ds.sentence_index <= ac.end_sentence) AS text_payload,
			  v.provider_voice_id,
			  n.id,
			  v.id
			FROM audio_chunks ac
			JOIN narrations n ON n.id = ac.narration_id
			JOIN voice_packs vp ON vp.id = n.voice_pack_id
			JOIN voices v ON v.id = vp.default_voice_id
			WHERE ac.id = $1
		`, chunkID).Scan(&text, &providerVoiceID, &narrationID, &actualVoiceID)
		
		if err != nil {
			response.Error(c, http.StatusNotFound, "Chunk not found")
			return
		}
		
		// 2. Initialize TTS Provider
		var provider domain.VoiceProvider
		if providerUsed == "pipertts" {
			grpcURL := os.Getenv("PIPER_TTS_GRPC_URL")
			if grpcURL == "" {
				grpcURL = "localhost:50051"
			}
			provider = tts.NewPiperTTSProvider(grpcURL)
		} else if providerUsed == "openai" {
			provider = tts.NewOpenAITTSProvider()
		} else if providerUsed == "elevenlabs" {
			provider = tts.NewElevenLabsProvider()
		} else if providerUsed == "cloned" || providerUsed == "f5" {
			provider = tts.NewF5Provider()
		} else {
			provider = tts.NewPiperTTSProvider("localhost:50051") // Default fallback
		}

		// 3. Create MultiWriter to stream to both Gin and an in-memory buffer
		var cacheBuffer bytes.Buffer
		multiWriter := io.MultiWriter(c.Writer, &cacheBuffer)

		// 4. Set HTTP Headers for chunked streaming
		c.Writer.Header().Set("Content-Type", "audio/ogg")
		c.Writer.Header().Set("Transfer-Encoding", "chunked")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Connection", "keep-alive")
		
		// Ensure the status code is set before streaming starts
		c.Writer.WriteHeader(http.StatusOK)

		// 5. Stream audio
		voice := domain.Voice{ProviderVoiceID: providerVoiceID}
		err = provider.StreamAudio(c.Request.Context(), text, voice, multiWriter)
		if err != nil {
			// Log error, stream terminates
			c.Error(err)
			return
		}

		// 6. Background Goroutine to cache the stream
		go func(bufBytes []byte, cID string, nID string, vID string, durMs float64) {
			bgCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()

			objectKey := fmt.Sprintf("narrations/%s/%s/chunk_%s.opus", nID, vID, cID)
			audioURL, uploadErr := storageProv.Upload(bgCtx, objectKey, bytes.NewReader(bufBytes), "audio/ogg")
			if uploadErr != nil {
				fmt.Printf("Failed to cache stream to storage: %v\n", uploadErr)
				return
			}

			updateChunk := `UPDATE audio_chunks SET audio_url = $1, provider_used = $2, actual_duration = $3, status = 'ready' WHERE id = $4`
			_, dbErr := db.ExecContext(bgCtx, updateChunk, audioURL, "pipertts", durMs/1000.0, cID)
			if dbErr != nil {
				fmt.Printf("Failed to update chunk status after caching: %v\n", dbErr)
			}
		}(cacheBuffer.Bytes(), chunkID, narrationID, actualVoiceID, float64(len(text)*50))
	})

	// ── GET /narrations/downloads ───────────────────────────────────────────
	narrations.GET("/downloads", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		rows, err := db.QueryContext(c.Request.Context(), `
			SELECT
				n.id, n.document_id, d.title,
				COALESCE(d.author, ''),
				COALESCE(vp.name, 'Default Voice'),
				COUNT(ac.id)::int AS total_chunks,
				COALESCE(SUM(ac.file_size_bytes), 0)::bigint AS total_size,
				COUNT(ac.id)::int AS downloaded_chunks,
				n.created_at
			FROM narrations n
			JOIN documents d ON d.id = n.document_id
			LEFT JOIN voice_packs vp ON vp.id = n.voice_pack_id
			LEFT JOIN audio_chunks ac ON ac.narration_id = n.id AND ac.status = 'ready'
			WHERE d.user_id = $1 AND n.status = 'ready'
			GROUP BY n.id, n.document_id, d.title, d.author, vp.name, n.created_at
			ORDER BY n.created_at DESC
		`, userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to fetch downloads")
			return
		}
		defer rows.Close()

		type DownloadItem struct {
			NarrationID      string    `json:"narration_id"`
			DocumentID       string    `json:"document_id"`
			DocumentTitle    string    `json:"document_title"`
			DocumentAuthor   string    `json:"document_author"`
			VoiceName        string    `json:"voice_name"`
			TotalChunks      int       `json:"total_chunks"`
			TotalSizeBytes   int64     `json:"total_size_bytes"`
			DownloadedChunks int       `json:"downloaded_chunks"`
			IsComplete       bool      `json:"is_complete"`
			DownloadedAt     time.Time `json:"downloaded_at"`
		}

		var downloads []DownloadItem
		var totalStorage int64
		for rows.Next() {
			var item DownloadItem
			if err := rows.Scan(
				&item.NarrationID, &item.DocumentID, &item.DocumentTitle,
				&item.DocumentAuthor, &item.VoiceName,
				&item.TotalChunks, &item.TotalSizeBytes,
				&item.DownloadedChunks, &item.DownloadedAt,
			); err != nil {
				continue
			}
			item.IsComplete = item.DownloadedChunks >= item.TotalChunks && item.TotalChunks > 0
			totalStorage += item.TotalSizeBytes
			downloads = append(downloads, item)
		}
		if downloads == nil {
			downloads = []DownloadItem{}
		}

		response.Success(c, gin.H{
			"downloads":           downloads,
			"total_storage_bytes": totalStorage,
		})
	})

	// ── GET /narrations/continue/:document_id ──────────────────────────────
	narrations.GET("/continue/:document_id", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		docIDStr := c.Param("document_id")
		docID, err := uuid.Parse(docIDStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "Invalid document ID")
			return
		}

		manifestJSON, err := narrationSvc.GetAudioManifest(c.Request.Context(), userID, docID)
		if err != nil {
			if strings.Contains(err.Error(), "not found") || err == sql.ErrNoRows {
				response.Error(c, http.StatusNotFound, "narration not found")
			} else {
				response.Error(c, http.StatusInternalServerError, err.Error())
			}
			return
		}

		c.Data(http.StatusOK, "application/json", manifestJSON)
	})

	// ── POST /narrations — Create narration with voice ─────────────────────
	narrations.POST("", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}
		_ = userID

		var req struct {
			DocumentID  string  `json:"document_id"  binding:"required"`
			VoicePackID *string `json:"voice_pack_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		docID, err := uuid.Parse(req.DocumentID)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid document_id")
			return
		}
		
		var voiceID uuid.UUID
		if req.VoicePackID != nil && *req.VoicePackID != "" {
			voiceID, err = uuid.Parse(*req.VoicePackID)
			if err != nil {
				response.Error(c, http.StatusBadRequest, "invalid voice_pack_id")
				return
			}
		} else {
			// Fallback to default voice
			err = db.QueryRowContext(c.Request.Context(), "SELECT id FROM voice_packs LIMIT 1").Scan(&voiceID)
			if err != nil {
				response.Error(c, http.StatusInternalServerError, "no default voice pack available")
				return
			}
		}

		// Check if narration already exists for this doc+voice combo
		var existingID string
		err = db.QueryRowContext(c.Request.Context(), `
			SELECT id FROM narrations
			WHERE document_id = $1 AND voice_pack_id = $2
			LIMIT 1
		`, docID, voiceID).Scan(&existingID)
		if err == nil {
			// Already exists — return existing
			response.Success(c, gin.H{
				"narration_id":            existingID,
				"status":                  "processing",
				"estimated_ready_seconds": 45,
			})
			return
		}

		// Create new narration
		narrationID := uuid.New()
		_, err = db.ExecContext(c.Request.Context(), `
			INSERT INTO narrations (id, document_id, voice_pack_id, status, created_at)
			VALUES ($1, $2, $3, 'processing', NOW())
		`, narrationID, docID, voiceID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to create narration")
			return
		}

		// TODO: Enqueue priority-50 chunk generation jobs via narrationSvc
		// narrationSvc.EnqueueChunkJobs(narrationID, docID)

		response.Success(c, gin.H{
			"narration_id":            narrationID.String(),
			"status":                  "processing",
			"estimated_ready_seconds": 45,
		})
	})

	// ── GET /narrations/:id/status — Poll processing progress ─────────────
	narrations.GET("/:id/status", func(c *gin.Context) {
		narrationIDStr := c.Param("id")
		narrationID, err := uuid.Parse(narrationIDStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid narration ID")
			return
		}

		var status string
		var totalChunks, readyChunks int
		err = db.QueryRowContext(c.Request.Context(), `
			SELECT
				n.status,
				COALESCE((SELECT COUNT(*) FROM audio_chunks WHERE narration_id = n.id), 0)::int,
				COALESCE((SELECT COUNT(*) FROM audio_chunks WHERE narration_id = n.id AND status = 'ready'), 0)::int
			FROM narrations n
			WHERE n.id = $1
		`, narrationID).Scan(&status, &totalChunks, &readyChunks)
		if err != nil {
			if err == sql.ErrNoRows {
				response.Error(c, http.StatusNotFound, "narration not found")
			} else {
				response.Error(c, http.StatusInternalServerError, err.Error())
			}
			return
		}

		progressPct := 0
		if totalChunks > 0 {
			progressPct = (readyChunks * 100) / totalChunks
		}

		response.Success(c, gin.H{
			"narration_id": narrationID,
			"status":       status,
			"progress_pct": progressPct,
		})
	})

	// ── POST /narrations/sync/:narration_id ────────────────────────────────
	narrations.POST("/sync/:narration_id", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		narrationIDStr := c.Param("narration_id")
		narrationID, err := uuid.Parse(narrationIDStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "Invalid narration ID")
			return
		}

		var req struct {
			ChunkID     *uuid.UUID `json:"chunk_id"`
			OffsetMs    int        `json:"offset_ms"`
			SentenceIdx int        `json:"sentence_index"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		err = narrationSvc.SyncPlaybackState(c.Request.Context(), userID, narrationID, req.ChunkID, req.OffsetMs, req.SentenceIdx)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "synced"})
	})
}
