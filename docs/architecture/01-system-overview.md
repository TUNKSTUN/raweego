# System Overview

This document provides a high-level overview of the RaweeGo system based strictly on evidence from the source code.

## System Components & Technologies Found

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

## High Level Architecture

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
