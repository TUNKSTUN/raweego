package routes

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	raweegogrpc "github.com/raweego/backend/internal/api/grpc"
	"github.com/raweego/backend/internal/api/middleware"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/domain"
	"github.com/raweego/backend/internal/gen/genconnect"
	"github.com/raweego/backend/internal/infrastructure/queue"
	"github.com/raweego/backend/internal/infrastructure/storage"
	"github.com/raweego/backend/internal/infrastructure/tts"
	"github.com/raweego/backend/internal/usecase"
)

func SetupRoutes(r *gin.Engine, db *sql.DB) {
	// Global monitoring/observability middleware
	r.Use(middleware.Monitoring())

	// Idempotency on all POST routes under /api/v1
	r.Use(middleware.Idempotency(db))

	api := r.Group("/api/v1")

	// ── Public routes ─────────────────────────────────────────────────────
	SetupAuthRoutes(api)

	// ── Shared services ───────────────────────────────────────────────────
	notifSvc := usecase.NewNotificationService(db)
	storageProv := storage.NewStorageProvider(context.Background())

	// Voice dependencies (public voice listing)
	chunkService := usecase.NewChunkService(db)
	postgresQueue := queue.NewPostgresQueue(db)

	piperTTS := tts.NewPiperTTSProvider("localhost:50051")
	openaiTTS := tts.NewOpenAITTSProvider()
	voiceProviders := map[string]domain.VoiceProvider{
		"pipertts": piperTTS,
		"openai":   openaiTTS,
	}

	voiceService := usecase.NewVoiceService(chunkService, postgresQueue, voiceProviders, storageProv, notifSvc)
	// Start the async audio generation worker
	go voiceService.StartWorker(context.Background())

	aiAgentSvc := usecase.NewAIAgentService(db)
	entitlementSvc := usecase.NewEntitlementService(db)

	SetupVoiceRoutes(api, db, voiceService, entitlementSvc)

	// ── Protected routes (require Supabase JWT) ───────────────────────────
	api.Use(middleware.SupabaseAuth())

	documentProcessor := usecase.NewDocumentProcessor(db, postgresQueue, aiAgentSvc, notifSvc)
	readingStateSvc := usecase.NewReadingStateService(db)
	narrationSvc := usecase.NewNarrationService(db)
	userSvc := usecase.NewUserService(db)
	podcastSvc := usecase.NewPodcastService(db, aiAgentSvc, voiceService, storageProv)

	// ── GET /me — expanded with plan/usage/limits via EntitlementService ──
	api.GET("/me", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Invalid user ID")
			return
		}

		var email, displayName string
		var trialEndsAt *string
		row := db.QueryRowContext(c.Request.Context(), `
			SELECT email, COALESCE(display_name, ''),
			       to_char(trial_ends_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
			FROM users WHERE id = $1
		`, userID)
		if err := row.Scan(&email, &displayName, &trialEndsAt); err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to fetch user")
			return
		}

		usage, _ := entitlementSvc.GetUsage(c.Request.Context(), userID)

		response.Success(c, gin.H{
			"user_id":       userID,
			"email":         email,
			"display_name":  displayName,
			"trial_ends_at": trialEndsAt,
			"plan":          usage["plan"],
			"usage":         usage["usage"],
			"limits":        usage["limits"],
		})
	})

	// ── GET /entitlements — full entitlement check for mobile gating ──────
	api.GET("/entitlements", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		limits, plan, _ := entitlementSvc.GetLimits(c.Request.Context(), userID)
		isPremium := entitlementSvc.IsPremium(c.Request.Context(), userID)

		response.Success(c, gin.H{
			"plan":       plan,
			"is_premium": isPremium,
			"features": gin.H{
				"premium_voices":    isPremium,
				"unlimited_uploads": isPremium,
				"offline_download":  isPremium,
				"ai_study":          true, // available on free (limited)
				"ai_ask":            true,
				"ai_summary":        true,
			},
			"limits": gin.H{
				"documents":         limits.Documents,
				"narration_minutes": limits.NarrationMinutes,
				"ai_requests":       limits.AIRequests,
				"storage_bytes":     limits.StorageBytes,
			},
		})
	})

	// ── GET /users/usage — current month usage counters ───────────────────
	api.GET("/users/usage", func(c *gin.Context) {
		userIDStr, _ := c.Get("user_id")
		userID, _ := uuid.Parse(userIDStr.(string))

		usage, err := entitlementSvc.GetUsage(c.Request.Context(), userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Failed to fetch usage")
			return
		}

		response.Success(c, usage)
	})

	// ── Route groups ──────────────────────────────────────────────────────
	SetupWebSocketRoute(api, notifSvc)
	SetupDocumentRoutes(api, db, documentProcessor, storageProv, aiAgentSvc)
	SetupNarrationRoutes(api, db, narrationSvc, storageProv)
	SetupUserRoutes(api, db, userSvc)
	SetupPaymentRoutes(api, db)
	SetupAIRoutes(api, db, aiAgentSvc, entitlementSvc)
	SetupSearchRoutes(api, db)
	SetupBookmarkRoutes(api, db)
	SetupPodcastRoutes(api, db, podcastSvc, entitlementSvc)

	// ── Connect RPC (Reader Service) ──────────────────────────────────────
	readerServer := raweegogrpc.NewReaderServer(db, documentProcessor, readingStateSvc)
	path, handler := genconnect.NewReaderServiceHandler(readerServer)
	r.Any(path+"*any", gin.WrapH(handler))
}
