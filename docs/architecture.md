# RaweeGo End-to-End Architecture

## Overview
RaweeGo is a distributed, multi-client platform designed to process documents (PDF/EPUB) and generate synced text-to-speech audio with word/sentence-level timings. It enables a seamless "audiobook" navigation experience without requiring the entire document to be synthesized upfront.

## System Topology

```mermaid
graph TD
    %% Clients
    Mobile[Mobile App - React Native/Expo]
    Web[Web App - React/Next.js]
    
    %% API
    Backend[Go Backend API]
    
    %% Databases & Storage
    PG[(PostgreSQL / Supabase)]
    Redis[(Redis Cache)]
    Storage[(Object Storage S3/R2)]
    
    %% Python Services
    LLMOps[LLMOps Python Service - Port 8001]
    TTS_Piper[PiperTTS Python Service - gRPC 50051]
    TTS_F5[F5-TTS Service - HTTP 8000]
    
    %% External APIs
    Groq((Groq Llama 3 API))
    ExternalTTS((ElevenLabs / OpenAI))
    
    %% Connections
    Mobile <-->|REST / API| Backend
    Web <-->|REST / API| Backend
    
    Backend <-->|Read/Write / SKIP LOCKED Queue| PG
    Backend <-->|Caching| Redis
    Backend -->|Uploads OPUS Audio| Storage
    Mobile -->|Streams Audio| Storage
    Web -->|Streams Audio| Storage
    
    %% Backend to AI
    Backend <-->|REST| LLMOps
    LLMOps <-->|REST| Groq
    
    Backend <-->|gRPC Stream| TTS_Piper
    Backend <-->|REST| TTS_F5
    Backend <-->|REST Fallback| ExternalTTS
```

## 1. Client Layer
- **Mobile App**: Built with React Native and Expo. It handles user playback, offline storage, and communicates with the backend for the "Narration Manifest". It streams audio directly from Object Storage.
- **Web App**: Built with React/Next.js. Provides a dashboard for document upload, reading, and wallet/credits management.

## 2. Go Backend (The Orchestrator)
The Go backend is the central nerve center. It orchestrates the entire flow:
- **Authentication & Wallet**: Manages user credits and BYOK (Bring Your Own Key) handling for premium external TTS.
- **Document Parsing**: Splits incoming documents into canonical sentences and creates a `Narration` manifest.
- **Job Queuing**: Pushes asynchronous audio and analysis jobs into the Postgres Queue.
- **VoiceWorker**: A background Go routine that continuously polls the database queue and orchestrates the AI services.

## 3. Storage Layer
- **PostgreSQL (Supabase)**: Holds all relational data (`documents`, `narrations`, `voices`). Crucially, it acts as a highly-concurrent job queue using `FOR UPDATE SKIP LOCKED`.
- **Redis**: Used for rate limiting and fast caching of read-heavy endpoints.
- **Object Storage**: Audio chunks are generated in `.opus` format and uploaded directly here. The database only stores the URL and the JSON inline timings, vastly reducing database size.

## 4. AI & Processing Layer (Python Services)
These services act as **stateless API workers**. They do not hold queue state; they only respond to immediate requests from the Go backend.
- **LLMOps Service (FastAPI)**: Handles document insights, summarization, and flashcard generation. It formats prompts and proxies requests to Groq (Llama-3.1).
- **TTS Services (F5 / Piper)**: Generates raw audio bytes from text chunks using local GPU/CPU compute.

## 5. End-to-End Flow: Audio Generation & Recovery
1. **Ingestion**: A user uploads a Document on Web/Mobile.
2. **Queuing**: The Backend splits the document into text chunks and inserts rows into the `voice_generation_queue`.
3. **Dequeue**: The `VoiceWorker` in Go dequeues a job and deducts user credits.
4. **Failover Execution**: The worker tries the preferred TTS provider (e.g., local F5 or PiperTTS). If the service is unreachable or rate-limited, it gracefully falls back to secondary providers (e.g., ElevenLabs or OpenAI).
5. **Storage**: The generated audio is converted to OPUS via FFmpeg, uploaded to Storage, and its URL + Timing Map is saved in the `audio_chunks` table.
6. **Chaining**: A subsequent job is pushed to the `timing_extraction_queue` for alignment processing.
7. **Failure Recovery**: If a Python TTS service completely goes down, the Go backend retries the job with **Exponential Backoff** (1 min, 2 min, 4 min). After 3 failed attempts, the job goes into a Dead Letter Queue (DLQ). When the Python service is restored, a simple backend sweep or Admin API call resets the DLQ jobs, recovering the missing audio seamlessly.
