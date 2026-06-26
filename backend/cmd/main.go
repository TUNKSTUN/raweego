package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	_ "github.com/raweego/backend/docs"
	"github.com/raweego/backend/internal/api/middleware"
	"github.com/raweego/backend/internal/api/routes"
	"github.com/raweego/backend/internal/config"
	"github.com/raweego/backend/internal/infrastructure/queue"
	"github.com/raweego/backend/internal/infrastructure/storage"
	"github.com/raweego/backend/internal/infrastructure/tts"
	"github.com/raweego/backend/internal/jobs"
	"github.com/raweego/backend/internal/logger"
	"github.com/raweego/backend/internal/usecase"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title RaweeGo API
// @version 2.0
// @description Production-grade backend for the RaweeGo platform.
// @host localhost:3000
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// ── Load .env (dev only, CI/prod uses real env vars) ─────────────────
	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found — relying on environment variables")
	}

	// ── Load structured config ────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Config load failed", "error", err)
		os.Exit(1)
	}

	// ── Initialise structured logger ──────────────────────────────────────
	logger.Init(cfg.Environment)
	log := logger.Default
	log.Info("RaweeGo backend starting",
		"environment", cfg.Environment,
		"port", cfg.Port,
	)

	// ── Sentry ────────────────────────────────────────────────────────────
	if cfg.SentryDSN != "" {
		if err := sentry.Init(sentry.ClientOptions{
			Dsn:              cfg.SentryDSN,
			EnableTracing:    true,
			TracesSampleRate: 0.2,
			Environment:      cfg.Environment,
		}); err != nil {
			log.Warn("Sentry initialisation failed", "error", err)
		} else {
			log.Info("Sentry initialised")
		}
	}
	defer sentry.Flush(2 * time.Second)

	// ── Database ──────────────────────────────────────────────────────────
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Error("Failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Error("Database ping failed", "error", err)
		os.Exit(1)
	}

	// Connection pool — sized for Supavisor transaction mode (port 6543)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(3)
	db.SetConnMaxLifetime(5 * time.Minute)
	log.Info("Database connected")

	// ── Background infrastructure (goroutine) ─────────────────────────────
	r2Ctx := context.Background()
	storageProv := storage.NewStorageProvider(r2Ctx)
	log.Info("Storage provider initialised")

	ttsRegistry := tts.NewProviderRegistry()
	ttsRegistry.Register(tts.NewMockProvider())
	ttsRegistry.Register(tts.NewF5Provider())
	ttsRegistry.Register(tts.NewElevenLabsProvider())
	ttsRegistry.Register(tts.NewOpenAIProvider())

	piperURL := os.Getenv("PIPERTTS_GRPC_URL")
	if piperURL == "" {
		piperURL = "localhost:50051"
	}
	ttsRegistry.Register(tts.NewPiperTTSProvider(piperURL))

	postgresQueue := queue.NewPostgresQueue(db)
	userSvc := usecase.NewUserService(db)
	voiceWorker := queue.NewVoiceWorker(db, postgresQueue, ttsRegistry, storageProv, userSvc)
	go voiceWorker.Start(context.Background())
	log.Info("Voice worker started")

	// Background scheduler (trial reminders, streaks, weekly digests)
	scheduler := jobs.NewScheduler(db)
	go scheduler.Start()
	log.Info("Background scheduler started")

	// ── Gin engine ────────────────────────────────────────────────────────
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery()) // panic recovery

	// Global middleware stack (order matters)
	r.Use(middleware.RequestID())
	r.Use(middleware.SecurityHeaders())

	if cfg.SentryDSN != "" {
		r.Use(sentrygin.New(sentrygin.Options{Repanic: true}))
	}

	// CORS — environment-specific origins
	corsConfig := cors.DefaultConfig()
	if cfg.IsProduction() {
		corsConfig.AllowOrigins = cfg.AllowedOrigins
	} else {
		corsConfig.AllowAllOrigins = true
	}
	corsConfig.AllowHeaders = []string{
		"Origin", "Content-Length", "Content-Type",
		"Authorization", "Connect-Protocol-Version",
		"X-Request-ID", "Idempotency-Key",
	}
	r.Use(cors.New(corsConfig))

	// Global rate limit: 60 req/min burst
	r.Use(middleware.RateLimit(1.0, 60))

	// ── Health endpoints (no auth, no rate limit) ─────────────────────────
	r.GET("/health", routes.LivenessHandler())
	r.GET("/health/live", routes.LivenessHandler())
	r.GET("/health/ready", routes.ReadinessHandler(db, ttsRegistry))

	// ── Swagger ───────────────────────────────────────────────────────────
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ── API Routes ────────────────────────────────────────────────────────
	routes.SetupRoutes(r, db)

	// ── Serve Local Storage ───────────────────────────────────────────────
	localPath := os.Getenv("LOCAL_STORAGE_PATH")
	if localPath == "" {
		localPath = "C:/tmp/raweego_uploads"
	}
	r.Static("/files", localPath)

	// ── HTTP server with graceful shutdown ────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Info("Server listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	// ── Wait for shutdown signal ──────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	sig := <-quit
	log.Info("Shutdown signal received", "signal", sig)

	// 30-second drain window
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	scheduler.Stop()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	log.Info("RaweeGo backend stopped cleanly")
}
