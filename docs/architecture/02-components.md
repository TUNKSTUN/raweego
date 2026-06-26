# Component Inventory

| Component | Purpose | Evidence | Location |
|---|---|---|---|
| **Mobile App** | End-user mobile application handling playback and UI | `mobile/package.json` | `/mobile` |
| **Web App** | End-user web dashboard | `web/package.json` | `/web` |
| **Go Backend** | Core API serving clients, managing database and orchestrating workers | `backend/go.mod`, `backend/cmd/main.go` | `/backend` |
| **LLMOps Service** | Stateless Python worker for generating summaries, flashcards, insights | `services/llmops/worker.py` | `/services/llmops` |
| **PiperTTS Service** | Local Text-To-Speech worker via gRPC | `docker-compose.yml`, `backend/internal/infrastructure/tts/pipertts_grpc.go` | `/services/pipertts` |
| **PostgreSQL Queue** | Job queuing system built into Postgres using `FOR UPDATE SKIP LOCKED` | `backend/internal/infrastructure/queue/postgres_queue.go` | `backend/internal/infrastructure/queue/` |
| **Failover Provider** | Manages TTS fallback logic if primary TTS fails | `backend/internal/infrastructure/tts/failover.go` | `backend/internal/infrastructure/tts/` |
| **Background Scheduler** | Handles cron-like jobs (streaks, trial reminders) | `backend/internal/jobs/scheduler.go` | `backend/internal/jobs/` |
| **Sentry** | Error monitoring | `backend/cmd/main.go` | External Service |
| **Stripe** | Payment and Subscription handling | `backend/go.mod` | External Service |
