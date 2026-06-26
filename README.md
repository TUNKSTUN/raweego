<div align="center">
  <img src="https://raw.githubusercontent.com/Raweego/Raweego/refs/heads/migration-sdk54/android-app/assets/logo_typography.png?token=GHSAT0AAAAAAEAWU7ODV3K7TRRBENDX4WQ22R2PAAA" width="580" alt="RaweeGo Logo"/>
  
### Your Pocket Narrator

Turn PDFs, EPUBs, articles, and documents into natural audio experiences.

<p>
  <a href="https://raweego.com">Website</a> •
  <a href="mailto:hello@raweego.com">Contact</a>
</p>

*"Works for anyone, works anywhere."*

<p align="center">
  <img src="https://img.shields.io/badge/Android-3DDC84?style=flat&logo=android&logoColor=white" alt="Android" />
  <img src="https://img.shields.io/badge/Kotlin-7F52FF?style=flat&logo=kotlin&logoColor=white" alt="Kotlin" />
  <img src="https://img.shields.io/badge/Jetpack_Compose-4285F4?style=flat" alt="Jetpack Compose" />
  <img src="https://img.shields.io/badge/React-20232A?style=flat&logo=react&logoColor=61DAFB" alt="React" />
  <img src="https://img.shields.io/badge/React_Router_v7-CA4245?style=flat&logo=react-router&logoColor=white" alt="React Router v7" />
  <img src="https://img.shields.io/badge/Tailwind_CSS_v4-38B2AC?style=flat&logo=tailwind-css&logoColor=white" alt="Tailwind CSS v4" />
  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Python-3776AB?style=flat&logo=python&logoColor=white" alt="Python" />
  <img src="https://img.shields.io/badge/gRPC-244C5A?style=flat" alt="gRPC" />
  <img src="https://img.shields.io/badge/ConnectRPC-244C5A?style=flat" alt="ConnectRPC" />
  <img src="https://img.shields.io/badge/Llama-0467DF?style=flat" alt="Llama" />
  <img src="https://img.shields.io/badge/PostgreSQL-336791?style=flat&logo=postgresql&logoColor=white" alt="PostgreSQL" />
  <img src="https://img.shields.io/badge/Supabase-3ECF8E?style=flat&logo=supabase&logoColor=white" alt="Supabase" />
  <img src="https://img.shields.io/badge/WebSockets-000000?style=flat" alt="WebSockets" />
  <img src="https://img.shields.io/badge/Redis-DC382D?style=flat&logo=redis&logoColor=white" alt="Redis" />
  <img src="https://img.shields.io/badge/FFmpeg-007808?style=flat&logo=ffmpeg&logoColor=white" alt="FFmpeg" />
  <img src="https://img.shields.io/badge/Docker-2496ED?style=flat&logo=docker&logoColor=white" alt="Docker" />
  <img src="https://img.shields.io/badge/Stripe-635BFF?style=flat&logo=stripe&logoColor=white" alt="Stripe" />
  <img src="https://img.shields.io/badge/Resend-000000?style=flat" alt="Resend" />
</p>

</div>

---

## What is RaweeGo?

RaweeGo transforms static documents into synchronized audio experiences.

Upload a PDF, EPUB, DOCX, or article and listen naturally with sentence-level navigation, background playback, and intelligent text processing.

Built for readers, students, developers, commuters, and accessibility use cases.

---

## Architecture

```text
          ┌─────────────┐    ┌──────────────┐
          │ Android App │    │    Web App   │
          └──────┬──────┘    └──────┬───────┘
                 │                  │
          WebSocket / REST API + ConnectRPC
                 │                  │
      ┌──────────▼──────────────────▼──────────┐
      │           Go Backend (Gin)              │
      │  • REST API + WebSocket + ConnectRPC    │
      │  • Postgres Queue Workers               │
      │  • Background Scheduler                 │
      └──────────────────┬──────────────────────┘
                         │
         ┌───────────────┼───────────────┐
         │               │               │
         ▼               ▼               ▼
   PostgreSQL       PiperTTS         LLMOps
   (Supabase)      (gRPC/Python)   (Python/Groq)
   Redis Cache      ElevenLabs      AI Summaries
         │           OpenAI TTS     Flashcards
         │           F5-TTS         Podcasts
         └────────────────┬──────────────┘
                          ▼
               Cloudflare R2 Storage
               (OPUS audio chunks)
```

---

## Components

### Android App (`android-app/`)

Native Kotlin + Jetpack Compose application:

- Background audio playback via **Media3/ExoPlayer**
- Sentence-level navigation & teleprompter reading mode
- Offline caching
- Media notification controls
- ConnectRPC reading state sync
- FCM push notifications

### Web App (`web/`)

Modern React SPA:

- **React Router v7** with Vite
- **Tailwind CSS v4** + Three.js animations
- Document management dashboard
- Synchronized audio player
- Pricing / auth / public landing pages

### Backend (`backend/`)

High-concurrency Go services:

- **Gin** web framework with structured middleware (rate limiting, security headers, idempotency, CORS)
- **ConnectRPC** (gRPC-Web) for `ReaderService` reading state sync
- PostgreSQL-backed **SKIP LOCKED** job queue for audio generation
- Background scheduler (trial reminders, streak tracking, weekly digests)
- **WebSocket** real-time notifications
- Swagger/OpenAPI documentation at `/swagger/`
- **Sentry** observability
- **Stripe** subscriptions
- **Resend** transactional emails

### AI & TTS Services (`services/`)

Multiple TTS providers via Python microservices over gRPC:

| Provider | Type |
|---|---|
| **PiperTTS** | Local gRPC Python service |
| **OpenAI TTS** | Cloud API |
| **ElevenLabs** | Cloud API |
| **F5-TTS** | Self-hosted HTTP |

**LLMOps** service (Groq-backed) powers:

- AI document summaries
- Flashcard / study mode generation
- **AI Podcast generation** (two-host dialogue from documents)

### Storage

| Layer | Technology |
|---|---|
| Relational DB | PostgreSQL via Supabase |
| Rate limiting / cache | Redis |
| Audio chunks | Cloudflare R2 (OPUS) |
| Document uploads | Cloudflare R2 / local dev |

---

## Repository Structure

```text
.
├── android-app/          # Kotlin + Jetpack Compose Android app
├── backend/              # Go backend server (Gin, ConnectRPC, workers)
│   ├── cmd/              # Entry point (main.go)
│   ├── internal/
│   │   ├── api/          # Routes, middleware, gRPC handlers
│   │   ├── domain/       # Core domain types
│   │   ├── infrastructure/  # Queue, storage, TTS, payments
│   │   ├── jobs/         # Background scheduler
│   │   └── usecase/      # Business logic services
│   ├── migrations/       # Numbered SQL migrations (up/down)
│   └── proto/            # Protobuf definitions
├── services/
│   ├── pipertts/         # PiperTTS gRPC Python service
│   └── llmops/           # LLMOps AI inference Python service
├── web/                  # React Router v7 + Tailwind web app
├── infra/                # Dockerfile, docker-compose for infra
├── governance/           # Architecture principles & coding standards
├── docs/                 # Architecture and design docs
└── docker-compose.yml    # Full local stack (backend + redis + pipertts + llmops)
```

---

## Quick Start

### Prerequisites

- Go 1.22+
- Node.js 20+
- Docker + Docker Compose
- Android Studio (for Android development)

### 1. Configure Environment

```bash
cp backend/.env.example backend/.env
# Edit backend/.env with your Supabase, R2, and API keys
```

### 2. Run Full Stack (Docker)

```bash
make docker-up
```

This starts: Go backend (port 3000), Redis (6379), PiperTTS gRPC (50051), LLMOps (8001).

### 3. Run Backend Only (Dev)

```bash
make backend-run
```

### 4. Run Web App

```bash
make web-dev
# Open http://localhost:5173
```

### 5. API Documentation

With the backend running, visit: [http://localhost:3000/swagger/](http://localhost:3000/swagger/)

---

## Philosophy

> Reading should adapt to people — not the other way around.

RaweeGo makes documents as easy to consume as podcasts. Written knowledge becomes an audio experience that fits into any moment of your day.

---

<div align="center">

Made with Go, Kotlin, Python and intense focus.

</div>
