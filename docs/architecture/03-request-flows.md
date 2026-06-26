# Request Flows

## 1. Backend Initialization Flow
- **Entry Point:** `backend/cmd/main.go`
- **Files Involved:** `backend/cmd/main.go`, `backend/internal/api/routes/*.go`
- **State Changes:** Connects to PostgreSQL, Redis. Initializes Sentry. Registers TTS Providers (Mock, F5, ElevenLabs, OpenAI, PiperTTS). Starts `VoiceWorker` and Background `Scheduler`. Binds HTTP server to port.

## 2. Audio Generation Queue Flow
- **Entry Point:** `VoiceWorker.Start(ctx)`
- **Files Involved:** `backend/internal/infrastructure/queue/worker.go`, `backend/internal/infrastructure/queue/postgres_queue.go`
- **Communication Method:** Database Polling (Ticker every 2 seconds).
- **Database Tables Touched:** `voice_generation_queue`, `audio_chunks`, `timing_extraction_queue`, `user_wallets`.
- **State Changes:** 
  1. Dequeues job from `voice_generation_queue` and updates attempts.
  2. Deducts credits from user wallet.
  3. Uses `FailoverProvider` to call external/internal TTS services.
  4. Uploads bytes to Storage via `StorageProvider.Upload()`.
  5. Updates `audio_chunks` status.
  6. Inserts job into `timing_extraction_queue`.

## 3. Web/Mobile API Access
- **Entry Point:** Gin Router `r.Use(middleware...)`
- **Files Involved:** `backend/internal/api/routes/*.go`
- **Communication Method:** REST API over HTTP.
- **Evidence:** `backend/cmd/main.go` registers routes like `/health`, `/api/v1/...`.
