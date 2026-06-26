# RaweeGo Architecture - Master Document

This is the consolidated architecture documentation reverse-engineered strictly from the RaweeGo source code.

---

## 01. System Overview

This document provides a high-level overview of the RaweeGo system based strictly on evidence from the source code.

### System Components & Technologies Found

- **Frontend (Mobile)**: React Native, Expo, React Navigation, React Native Track Player, Zustand, TailwindCSS (NativeWind).
  - *Evidence:* `mobile/package.json`
- **Frontend (Web)**: React, Vite, TailwindCSS.
  - *Evidence:* `web/package.json`
- **Backend**: Go (Gin framework), Swagger, Stripe, Sentry.
  - *Evidence:* `backend/go.mod`, `backend/cmd/main.go`
- **Database**: PostgreSQL (Supabase driver used for hosting, pq library used).
  - *Evidence:* `backend/go.mod` (`github.com/lib/pq`), `backend/migrations/full_schema.sql`
- **Cache**: Redis.
  - *Evidence:* `docker-compose.yml` (`image: redis:7-alpine`)
- **Storage**: S3-compatible Object Storage (AWS SDK).
  - *Evidence:* `backend/go.mod` (`github.com/aws/aws-sdk-go-v2`)
- **AI / TTS Workers**: 
  - `llmops`: Python, FastAPI, Groq (Llama).
    - *Evidence:* `services/llmops/Dockerfile`, `services/llmops/worker.py`, `docker-compose.yml`
  - `pipertts`: Python, gRPC.
    - *Evidence:* `services/pipertts/Dockerfile`, `docker-compose.yml`
  - `f5-tts`: Go Integration exists (`backend/internal/infrastructure/tts/f5.go`). Python service not explicitly found in `docker-compose.yml` but Go code makes HTTP requests to it.
  - External: ElevenLabs, OpenAI.
    - *Evidence:* `backend/internal/infrastructure/tts/elevenlabs.go`, `backend/internal/infrastructure/tts/openai.go`

### High Level Architecture

```mermaid
graph TD
    User -->|Mobile App| Mobile[Expo/React Native App]
    User -->|Web App| Web[Vite/React Web App]
    
    Mobile -->|REST API| Backend[Go Backend]
    Web -->|REST API| Backend
    
    Backend -->|Read/Write| DB[(PostgreSQL)]
    Backend -->|Cache| Redis[(Redis)]
    Backend -->|Uploads| S3[(S3 Compatible Storage)]
    
    Backend -->|REST| LLMOps[LLMOps Python Service]
    Backend -->|gRPC| Piper[PiperTTS Python Service]
    Backend -->|REST| ExternalTTS[ElevenLabs / OpenAI]
```
*Note: Every connection above is backed by evidence found in `backend/cmd/main.go` and `docker-compose.yml`.*

---

## 02. Component Inventory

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

---

## 03. Request Flows

### 1. Backend Initialization Flow
- **Entry Point:** `backend/cmd/main.go`
- **Files Involved:** `backend/cmd/main.go`, `backend/internal/api/routes/*.go`
- **State Changes:** Connects to PostgreSQL, Redis. Initializes Sentry. Registers TTS Providers (Mock, F5, ElevenLabs, OpenAI, PiperTTS). Starts `VoiceWorker` and Background `Scheduler`. Binds HTTP server to port.

### 2. Audio Generation Queue Flow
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

### 3. Web/Mobile API Access
- **Entry Point:** Gin Router `r.Use(middleware...)`
- **Files Involved:** `backend/internal/api/routes/*.go`
- **Communication Method:** REST API over HTTP.
- **Evidence:** `backend/cmd/main.go` registers routes like `/health`, `/api/v1/...`.

---

## 04. Database Analysis

Based on the evidence found in `backend/migrations/full_schema.sql`.

### Key Tables & Schemas

**Users & Settings**
- `users`: Core user accounts.
- `user_wallets`: Tracks user credits.
- `settings`: Global user preferences.
- `user_app_settings`: App-specific configurations.

**Documents & Reading**
- `documents`: Stores uploaded documents metadata.
- `document_sentences`: Splitted canonical sentences from documents.
- `reading_progress`: Tracks user reading state.
- `bookmarks`: User bookmarks.
- `notes`: User notes, likely with Full Text Search (FTS) based on migration `000007_search_notes_fts.up.sql`.

**Audio & TTS**
- `voices`, `voice_packs`, `voice_profiles`: TTS provider mappings and configurations.
- `audio_profiles`: Settings for generation (e.g. pitch, rate).
- `narrations`: Central link between a `document` and a `voice_pack`.
- `audio_manifests`: Versioned snapshot of a narration.
- `audio_chunks`: Holds the physical generated TTS blocks, including JSON `timing_metadata`.
- `narration_progress`: State of playback.

**Queues (Asynchronous Processing)**
- `document_processing_queue`: Tracks document parsing.
- `voice_generation_queue`: Priority-based queue for audio jobs. Statuses include `queued`, `processing`, `failed`, `completed`, `dlq`.
- `timing_extraction_queue`: Post-processing for sentence alignment.

**AI & Analytics**
- `ai_requests`: Logs LLM API usage.
- `document_insights`: Stores summaries and flashcards generated by LLMOps.

**Billing**
- `subscription_plans`, `user_subscriptions`, `transactions`, `purchase_log`: Handles Stripe/IAP billing.

*Confidence Level: HIGH (Inferred directly from SQL DDL)*

---

## 05. Communication Map

| Mechanism | Producer | Consumer | Files/Evidence | Payloads | Direction | Trigger |
|---|---|---|---|---|---|---|
| **REST (HTTP)** | Mobile/Web Apps | Go Backend | `backend/internal/api/routes/*.go` | JSON | Bidirectional | User Interaction |
| **REST (HTTP)** | Go Backend | LLMOps (Python) | `backend/internal/usecase/ai_agent.go` (Port 8001) | JSON | Backend -> LLMOps | Backend UseCase execution |
| **REST (HTTP)** | Go Backend | F5-TTS | `backend/internal/infrastructure/tts/f5.go` | JSON (text, voice_id) | Backend -> F5-TTS | `VoiceWorker` Job |
| **REST (HTTP)** | Go Backend | ElevenLabs/OpenAI | `backend/internal/infrastructure/tts/*.go` | JSON | Backend -> External API | `VoiceWorker` Job |
| **gRPC** | Go Backend | PiperTTS | `docker-compose.yml`, `backend/internal/infrastructure/tts/pipertts_grpc.go` | Protobuf | Backend -> PiperTTS | `VoiceWorker` Job |
| **Database Polling** | Postgres (`voice_generation_queue`) | Go Backend (`VoiceWorker`) | `backend/internal/infrastructure/queue/worker.go` | DB Rows (SQL `SKIP LOCKED`) | DB -> Backend | 2-Second Ticker |

### Excluded Mechanisms
- WebSocket: **NOT FOUND IN CURRENT CODEBASE**
- RabbitMQ / Kafka / Redis Queues: **NOT FOUND** (Queue is strictly Postgres-based).
- SSE: Evidence exists in `mobile/package.json` (`react-native-sse`), but backend SSE implementation is **UNKNOWN / LOW CONFIDENCE**.

---

## 06. Text to Audio Pipeline

This documents the exact implementation of the Text to Audio generation based on actual code.

### 1. Upload & Text Processing
- **Functions:** *UNKNOWN* (Document upload routes were listed but exact sentence splitting functions are not fully audited. `github.com/ledongthuc/pdf` dependency suggests PDF parsing happens in Go backend).
- **Files:** `backend/go.mod`
- **State Changes:** Inserts document rows into `documents` and `document_sentences`. 

### 2. Queueing
- **Functions:** `PostgresQueue.EnqueueWithPriority`
- **Files:** `backend/internal/infrastructure/queue/postgres_queue.go`
- **State Changes:** Row inserted into `voice_generation_queue` with `status = 'queued'`.

### 3. Audio Generation Worker (Dequeue)
- **Functions:** `VoiceWorker.processNextJob`, `PostgresQueue.Dequeue`
- **Files:** `backend/internal/infrastructure/queue/worker.go`, `backend/internal/infrastructure/queue/postgres_queue.go`
- **Communication:** DB Polling with `FOR UPDATE SKIP LOCKED`.
- **State Changes:** Job updated to `status = 'processing'`, `attempts = attempts + 1`.

### 4. TTS Generation & Failover
- **Functions:** `FailoverProvider.GenerateAudio`
- **Files:** `backend/internal/infrastructure/queue/worker.go`, `backend/internal/infrastructure/tts/failover.go`
- **Communication:** HTTP REST or gRPC to Python Workers (F5, PiperTTS, ElevenLabs, OpenAI).
- **Audio Processing:** Uses `exec.Command` with local `./ffmpeg.exe` to convert WAV/raw PCM to Opus.
  - *Evidence:* `backend/internal/infrastructure/tts/f5.go`

### 5. Storage
- **Functions:** `StorageProvider.Upload`
- **Files:** `backend/internal/infrastructure/storage/*.go`, `backend/internal/infrastructure/queue/worker.go`
- **Dependencies:** `github.com/aws/aws-sdk-go-v2`
- **State Changes:** File uploaded to S3-compatible storage.

### 6. DB Update & Next Stage
- **State Changes:** `audio_chunks` row updated with `audio_url`, `provider_used`, `actual_duration`, `status = 'ready'`. Job marked as completed in `voice_generation_queue`.
- **Chaining:** Job is inserted into `timing_extraction_queue`.

### 7. Streaming & Playback
- **Communication:** Mobile App requests `GET /api/v1/narrations/continue`. It streams directly from the returned Storage URLs.
- **Dependencies:** `react-native-track-player`.
- **Evidence:** `mobile/package.json`, `docs/architecture.md`.

---

## 07. External Integrations

| Service | Purpose | Files Using It | Environment Variables | Failure Handling | Evidence |
|---|---|---|---|---|---|
| **Stripe** | Subscriptions and payments | `backend/internal/api/routes/payment_routes.go` (inferred) | *UNKNOWN* | *UNKNOWN* | `backend/go.mod` (`github.com/stripe/stripe-go`) |
| **Sentry** | Error Tracking and Tracing | `backend/cmd/main.go` | `cfg.SentryDSN` | Wraps errors globally via `sentrygin.New` | `backend/go.mod` (`github.com/getsentry/sentry-go`) |
| **AWS S3 / R2** | Object Storage for audio and images | `backend/internal/infrastructure/storage/*.go` | *UNKNOWN* | Returns standard Go errors | `backend/go.mod` (`github.com/aws/aws-sdk-go-v2/service/s3`) |
| **Groq (Llama 3.1)** | LLM Inference for summaries and flashcards | `services/llmops/worker.py` | `GROQ_KEY` | `try/except` returns HTTP 500 | `docker-compose.yml`, `worker.py` |
| **ElevenLabs** | External TTS Provider | `backend/internal/infrastructure/tts/elevenlabs.go` | `settings.ElevenLabsAPIKeyEncrypted` (BYOK) | Gracefully falls back to other providers via FailoverProvider | `backend/internal/infrastructure/queue/worker.go` |
| **OpenAI** | External TTS Provider | `backend/internal/infrastructure/tts/openai.go` | *UNKNOWN* | Falls back via FailoverProvider | `backend/internal/infrastructure/tts/openai.go` |

---

## 08. Failure Handling

This section records the exact error recovery mechanisms present in the codebase.

### 1. Queue Dead Lettering & Exponential Backoff
- **Location:** `backend/internal/infrastructure/queue/postgres_queue.go`
- **Mechanism:** The `voice_generation_queue` implements an automatic retry mechanism directly in SQL using exponential backoff: `updated_at < NOW() - (INTERVAL '1 minute' * POWER(2, attempts))`.
- **Dead-Letter Logic:** If `attempts >= 3`, `MarkFailed` assigns `status = 'dlq'`, halting further automatic retries.

### 2. TTS Provider Fallback
- **Location:** `backend/internal/infrastructure/tts/failover.go`, `backend/internal/infrastructure/queue/worker.go`
- **Mechanism:** The `VoiceWorker` invokes a `FailoverProvider` chain. If `usePremium` is true, the chain is `["elevenlabs", "openai", "mock"]`. Otherwise, it is `["pipertts", "f5", "mock"]`.
- **Behavior:** If the primary provider fails (e.g. timeout or 500 error), it iterates to the next provider in the slice without failing the parent job.

### 3. Worker Crash Recovery
- **Location:** `backend/internal/infrastructure/queue/postgres_queue.go`
- **Mechanism:** Stalled processing jobs are automatically reclaimed by the `Dequeue` query: `(status = 'processing' AND updated_at < NOW() - INTERVAL '5 minutes')`. 

### 4. Global API Error Handling
- **Location:** `backend/cmd/main.go`
- **Mechanism:** The Gin HTTP router uses `gin.Recovery()` to catch panics and `sentrygin.New(sentrygin.Options{Repanic: true})` to ship errors to Sentry.

### Excluded Mechanisms
- Circuit Breakers: **NOT FOUND IN CURRENT CODEBASE**
- Kubernetes Auto-Restart: **NOT FOUND IN CURRENT CODEBASE**

---

## 09. Sequence Diagrams

These diagrams map out verified code flows.

### Audio Generation Sequence

```mermaid
sequenceDiagram
    participant Worker as Go VoiceWorker
    participant DB as Postgres Queue
    participant Failover as TTS Failover
    participant Provider as TTS Service (Piper/F5)
    participant FFmpeg as Local FFmpeg
    participant S3 as Object Storage

    Worker->>DB: Dequeue (SKIP LOCKED)
    DB-->>Worker: job_id, text
    Worker->>Failover: GenerateAudio(text, voice)
    
    Failover->>Provider: POST /v1/audio/speech (or gRPC)
    alt Service Down
        Provider-->>Failover: HTTP 500 / Timeout
        Failover->>Failover: Try next provider
    end
    
    Provider-->>Failover: Raw Audio Bytes (WAV/PCM)
    Failover->>FFmpeg: exec.Command(pipe:0)
    FFmpeg-->>Failover: Opus Bytes
    Failover-->>Worker: Opus Bytes
    
    Worker->>S3: Upload()
    S3-->>Worker: Audio URL
    
    Worker->>DB: Update audio_chunks (status='ready')
    Worker->>DB: Insert into timing_extraction_queue
```

### Authentication

```mermaid
sequenceDiagram
    participant User
    participant App as Mobile/Web App
    participant Backend as Go API
    participant DB as Postgres

    Note over User, DB: UNKNOWN: Precise Auth flow not fully audited. Likely JWT based (github.com/golang-jwt/jwt/v5 found in go.mod).
```

---

## 10. Dependency Graph

```mermaid
graph TD
    %% Presentation Layer
    Mobile[Mobile Client - Expo]
    Web[Web Client - React/Vite]
    
    %% Gateway
    API[Go Backend API - Gin]
    
    %% API Routes -> UseCases
    Mobile -->|HTTP| API
    Web -->|HTTP| API
    
    API --> UseCases[UseCases / Domains]
    
    %% UseCases -> Infrastructure
    UseCases --> PostgresQueue[internal/infrastructure/queue]
    UseCases --> TTSRegistry[internal/infrastructure/tts]
    UseCases --> Storage[internal/infrastructure/storage]
    
    %% Infrastructure -> External DB/Services
    PostgresQueue --> PostgreSQL[(PostgreSQL / Supabase)]
    TTSRegistry --> PiperTTS[PiperTTS gRPC Service]
    TTSRegistry --> F5TTS[F5-TTS Service]
    Storage --> AWS_S3[(AWS S3 / R2)]
    
    UseCases --> LLMOps[LLMOps FastAPI Service]
    LLMOps --> Groq[(Groq API)]
```

- Mobile codebase strictly depends on React Native, Expo, and ConnectRPC (found in `mobile/package.json`).
- Backend core is strictly Go 1.25.0 standard library + Gin.
- Infrastructure strictly relies on PostgreSQL (no external message brokers like RabbitMQ or Kafka).
