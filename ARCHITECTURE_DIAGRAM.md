# RaweeGo Architecture Diagram

## System Overview

RaweeGo is a document-to-audio transformation platform that converts PDFs, EPUBs, and articles into synchronized audio experiences with sentence-level navigation.

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              CLIENT APPLICATIONS                                    │
├──────────────────────────────┬──────────────────────────────────────────────────────┤
│  Android App (Kotlin)        │  Web App (React)                                      │
│  - Jetpack Compose UI        │  - React Router v7                                   │
│  - Media3/ExoPlayer          │  - Tailwind CSS v4                                   │
│  - Background playback       │  - Three.js animations                               │
│  - ConnectRPC client         │  - Supabase auth                                     │
│  - FCM push notifications    │  - REST API + WebSocket                              │
└──────────────┬───────────────┴──────────────────────┬───────────────────────────────┘
               │                                      │
               │ WebSocket / REST API                 │
               │ ConnectRPC (gRPC-Web)               │
               │                                      │
└──────────────┼──────────────────────────────────────┼───────────────────────────────┘
               │                                      │
               ▼                                      │
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                         GO BACKEND (Gin Framework)                                   │
│                         Port: 3000                                                  │
├─────────────────────────────────────────────────────────────────────────────────────┤
│  LAYER: API ROUTES (internal/api/routes)                                            │
│  ├─ Auth Routes (Supabase JWT)                                                      │
│  ├─ Document Routes (upload, process, list)                                        │
│  ├─ Narration Routes (create, manage, playback)                                    │
│  ├─ Voice Routes (list voices, generate audio)                                      │
│  ├─ AI Routes (summaries, flashcards, podcasts)                                     │
│  ├─ Payment Routes (Stripe subscriptions)                                           │
│  ├─ User Routes (profile, settings, usage)                                          │
│  ├─ WebSocket Routes (real-time notifications)                                       │
│  └─ ConnectRPC Routes (ReaderService for state sync)                               │
├─────────────────────────────────────────────────────────────────────────────────────┤
│  LAYER: MIDDLEWARE (internal/api/middleware)                                        │
│  ├─ Request ID generation                                                           │
│  ├─ Security headers                                                                │
│  ├─ Rate limiting (60 req/min burst)                                                │
│  ├─ CORS (environment-specific origins)                                            │
│  ├─ Idempotency (POST requests)                                                     │
│  ├─ Supabase JWT authentication                                                     │
│  └─ Sentry error tracking                                                           │
├─────────────────────────────────────────────────────────────────────────────────────┤
│  LAYER: USE CASES (internal/usecase)                                                 │
│  ├─ DocumentProcessor (PDF/EPUB parsing, chunking)                                  │
│  ├─ NarrationService (manage narrations, audio generation)                          │
│  ├─ VoiceService (TTS provider orchestration, failover)                            │
│  ├─ AIAgentService (Groq-backed AI features)                                        │
│  ├─ PodcastService (AI podcast generation)                                        │
│  ├─ UserService (user management, settings)                                        │
│  ├─ EntitlementService (plan limits, usage tracking)                               │
│  ├─ NotificationService (email, push notifications)                                 │
│  └─ ReadingStateService (sync reading position)                                    │
├─────────────────────────────────────────────────────────────────────────────────────┤
│  LAYER: INFRASTRUCTURE (internal/infrastructure)                                   │
│  ├─ Queue: PostgresQueue (SKIP LOCKED job queue)                                   │
│  ├─ Storage: Cloudflare R2 (audio chunks, documents)                               │
│  ├─ TTS: ProviderRegistry (PiperTTS, OpenAI, ElevenLabs, F5-TTS)                     │
│  ├─ Payments: Stripe integration                                                    │
│  └─ Email: Resend transactional emails                                              │
├─────────────────────────────────────────────────────────────────────────────────────┤
│  LAYER: BACKGROUND JOBS (internal/jobs)                                            │
│  └─ Scheduler (trial reminders, streak tracking, weekly digests)                    │
└─────────────────────────────────────────────────────────────────────────────────────┘
               │
               │ PostgreSQL (Supabase)
               │ Redis (cache/rate limiting)
               │
    ┌──────────┼──────────┬──────────────┬──────────────┐
    │          │          │              │              │
    ▼          ▼          ▼              ▼              ▼
┌────────┐ ┌────────┐ ┌────────┐ ┌────────────┐ ┌────────────┐
│Postgres│ │ Redis  │ │Cloud   │ │PiperTTS    │ │LLMOps      │
│(Supabase│ │        │ │flare  │ │gRPC:50051  │ │HTTP:8001   │
│Port:6543│ │Port:6379│ │R2     │ │Python      │ │Python      │
└────────┘ └────────┘ └────────┘ └────────────┘ └────────────┘
```

## Data Flow: Document Upload to Audio Playback

```
1. USER UPLOADS DOCUMENT
   ┌──────────┐
   │ Client   │ ──[POST /api/v1/documents]──▶ Go Backend
   └──────────┘                                    │
                                                   ▼
                                          ┌─────────────────┐
                                          │DocumentProcessor │
                                          └─────────────────┘
                                                   │
                                                   ├─ Parse PDF/EPUB
                                                   ├─ Extract text
                                                   ├─ Split into chunks
                                                   └─ Store in PostgreSQL

2. CREATE NARRATION
   ┌──────────┐
   │ Client   │ ──[POST /api/v1/narrations]──▶ Go Backend
   └──────────┘                                    │
                                                   ▼
                                          ┌─────────────────┐
                                          │NarrationService │
                                          └─────────────────┘
                                                   │
                                                   ├─ Create narration record
                                                   ├─ Assign voice pack
                                                   ├─ Create audio_chunks records
                                                   └─ Enqueue TTS jobs

3. AUDIO GENERATION QUEUE
   ┌─────────────────────────────────────────────────────────┐
   │ PostgresQueue (voice_generation_queue table)           │
   │ - Priority-based (100=critical, 50=warm, 10=default)   │
   │ - SKIP LOCKED for high concurrency                     │
   │ - Exponential backoff on failure                       │
   └─────────────────────────────────────────────────────────┘
                           │
                           ▼
                  ┌────────────────┐
                  │VoiceWorker     │
                  │(Background goroutine)│
                  └────────────────┘
                           │
                           ├─ Dequeue job (every 2s)
                           ├─ Check user credits/BYOK
                           ├─ Select TTS provider (failover chain)
                           │  ├─ Premium: ElevenLabs → OpenAI → Mock
                           │  └─ Free: PiperTTS → F5-TTS → Mock
                           ├─ RunStage: GENERATING (60s timeout)
                           │  └─ Call TTS provider
                           ├─ RunStage: ENCODING (15s timeout)
                           │  └─ Validate audio
                           ├─ RunStage: UPLOADING (30s timeout)
                           │  └─ Upload to Cloudflare R2
                           └─ Update chunk status to 'ready'

4. TTS PROVIDERS
   ┌──────────────┐    ┌──────────────┐    ┌──────────────┐
   │PiperTTS      │    │OpenAI TTS    │    │ElevenLabs    │
   │gRPC:50051    │    │Cloud API     │    │Cloud API     │
   │Python service│    │              │    │              │
   └──────────────┘    └──────────────┘    └──────────────┘
         │                    │                    │
         └────────────────────┼────────────────────┘
                              │
                              ▼
                     ┌────────────────┐
                     │ProviderRegistry│
                     │Failover logic  │
                     └────────────────┘

5. TIMING EXTRACTION
   After audio generation, timing extraction is queued:
   ┌─────────────────────────────────────────────────────────┐
   │ timing_extraction_queue table                           │
   └─────────────────────────────────────────────────────────┘
                           │
                           ▼
                  ┌────────────────┐
                  │TimingWorker    │
                  └────────────────┘
                           │
                           ├─ Extract word/sentence timings
                           └─ Store for synchronized playback

6. AUDIO PLAYBACK
   ┌──────────┐
   │ Client   │ ──[GET /api/v1/narrations/:id/chunks]──▶ Go Backend
   └──────────┘                                    │
                                                   ▼
                                          ┌─────────────────┐
                                          │Return chunk URLs│
                                          │(Cloudflare R2)  │
                                          └─────────────────┘
                                                   │
                                                   ▼
   ┌──────────┐                              ┌─────────────────┐
   │ Client   │ ◀──[Stream OPUS audio]──────│Cloudflare R2    │
   │ Player   │                              │OPUS chunks     │
   └──────────┘                              └─────────────────┘
                                                   │
                                                   ▼
                                          ┌─────────────────┐
                                          │Sentence-level   │
                                          │navigation via   │
                                          │timings          │
                                          └─────────────────┘

7. READING STATE SYNC (ConnectRPC)
   ┌──────────┐
   │ Android  │ ──[ConnectRPC: SyncReadingState]──▶ Go Backend
   └──────────┘                                    │
                                                   ▼
                                          ┌─────────────────┐
                                          │ReaderService   │
                                          │(gRPC handler)  │
                                          └─────────────────┘
                                                   │
                                                   └─ Update reading_position
```

## AI Features Flow (LLMOps Service)

```
1. AI SUMMARY
   ┌──────────┐
   │ Client   │ ──[POST /api/v1/ai/summary]──▶ Go Backend
   └──────────┘                                    │
                                                   ▼
                                          ┌─────────────────┐
                                          │AIAgentService  │
                                          └─────────────────┘
                                                   │
                                                   ├─ Extract document text
                                                   ├─ Call LLMOps service
                                                   │  └─ Groq API (GROQ_KEY)
                                                   └─ Store summary

2. FLASHCARDS
   ┌──────────┐
   │ Client   │ ──[POST /api/v1/ai/flashcards]──▶ Go Backend
   └──────────┘                                    │
                                                   ▼
                                          ┌─────────────────┐
                                          │AIAgentService  │
                                          └─────────────────┘
                                                   │
                                                   ├─ Extract key concepts
                                                   ├─ Call LLMOps service
                                                   └─ Generate Q&A pairs

3. AI PODCAST
   ┌──────────┐
   │ Client   │ ──[POST /api/v1/podcasts]──▶ Go Backend
   └──────────┘                                    │
                                                   ▼
                                          ┌─────────────────┐
                                          │PodcastService  │
                                          └─────────────────┘
                                                   │
                                                   ├─ Generate dialogue script
                                                   ├─ Call LLMOps service
                                                   ├─ Queue TTS jobs for dialogue
                                                   └─ Return podcast audio
```

## Database Schema (PostgreSQL/Supabase)

```
users
├─ id (UUID)
├─ email (string)
├─ display_name (string)
├─ trial_ends_at (timestamp)
├─ created_at (timestamp)
└─ settings (JSON)

documents
├─ id (UUID)
├─ user_id (UUID)
├─ title (string)
├─ file_url (string)
├─ file_type (string)
├─ page_count (int)
├─ created_at (timestamp)
└─ status (string)

narrations
├─ id (UUID)
├─ document_id (UUID)
├─ voice_pack_id (UUID)
├─ total_chunks (int)
├─ completed_chunks (int)
├─ status (string)
└─ created_at (timestamp)

audio_chunks
├─ id (UUID)
├─ narration_id (UUID)
├─ text (string)
├─ start_sentence (int)
├─ audio_url (string)
├─ provider_used (string)
├─ actual_duration (float)
├─ status (string)
└─ checksum (string)

voice_generation_queue
├─ id (UUID)
├─ chunk_id (UUID)
├─ text_payload (string)
├─ priority (int)
├─ status (string)
├─ current_stage (string)
├─ attempts (int)
├─ created_at (timestamp)
└─ updated_at (timestamp)

timing_extraction_queue
├─ id (UUID)
├─ chunk_id (UUID)
├─ text_payload (string)
├─ audio_duration_ms (int)
├─ start_sentence_index (int)
└─ status (string)

stage_history
├─ id (UUID)
├─ job_id (UUID)
├─ stage (string)
├─ started_at (timestamp)
├─ ended_at (timestamp)
├─ duration_ms (int)
└─ error (string)
```

## Key Design Patterns

1. **Job Queue with SKIP LOCKED**: PostgreSQL-based queue allows multiple workers without deadlocks
2. **Failover Pattern**: TTS providers are tried in sequence until success
3. **Stage-Based Processing**: Each job goes through generating → encoding → uploading with timeouts
4. **Idempotency**: All POST requests support idempotency keys
5. **BYOK (Bring Your Own Key)**: Users can provide their own ElevenLabs API key
6. **Credit System**: Character-based billing with premium/free tiers
7. **Real-time Sync**: ConnectRPC for reading state synchronization
8. **Background Workers**: Separate goroutines for TTS generation and timing extraction

## Technology Stack Summary

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Backend** | Go 1.25 + Gin | High-performance API server |
| **Frontend** | React 19 + React Router v7 | Web application |
| **Mobile** | Kotlin + Jetpack Compose | Android native app |
| **Database** | PostgreSQL (Supabase) | Primary data store |
| **Cache** | Redis | Rate limiting, caching |
| **Storage** | Cloudflare R2 | Audio chunks, documents |
| **TTS** | PiperTTS, OpenAI, ElevenLabs, F5-TTS | Text-to-speech providers |
| **AI** | Groq (via LLMOps) | AI summaries, flashcards, podcasts |
| **RPC** | ConnectRPC (gRPC-Web) | Real-time state sync |
| **Real-time** | WebSocket | Notifications |
| **Payments** | Stripe | Subscriptions |
| **Email** | Resend | Transactional emails |
| **Monitoring** | Sentry | Error tracking |
| **Containerization** | Docker + Docker Compose | Local development stack |

## Directory Structure

```
raweego/
├── android-app/              # Kotlin + Jetpack Compose Android app
│   ├── app/src/main/         # Main source code
│   ├── docs/                 # Android-specific documentation
│   └── build.gradle.kts      # Gradle build config
├── backend/                  # Go backend server
│   ├── cmd/main.go           # Entry point
│   ├── internal/
│   │   ├── api/              # Routes, middleware, gRPC handlers
│   │   ├── domain/           # Core domain types
│   │   ├── infrastructure/   # Queue, storage, TTS, payments
│   │   ├── jobs/             # Background scheduler
│   │   └── usecase/          # Business logic services
│   ├── migrations/          # SQL migrations
│   └── proto/                # Protobuf definitions
├── services/
│   ├── pipertts/             # PiperTTS gRPC Python service
│   └── llmops/               # LLMOps AI inference Python service
├── web/                      # React Router v7 + Tailwind web app
│   ├── app/
│   │   ├── routes/           # Page routes
│   │   ├── components/       # Reusable components
│   │   └── services/         # API clients
│   └── package.json
├── infra/                    # Docker configurations
├── docs/                     # Architecture and design docs
└── docker-compose.yml        # Full local stack
```
