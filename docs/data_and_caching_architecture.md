# Data, Caching, and Infrastructure Architecture

> **Goal:** Transition from a single-node Supabase bottleneck to a scalable, cost-effective infrastructure capable of handling 1,000+ active users engaging with AI and audio without incurring massive cloud bills.

---

## 1. Current State Assessment

Currently, Raweego relies heavily on **Supabase (PostgreSQL)** for almost all state management:
*   Core relational data (Users, Documents, Entitlements).
*   High-throughput queueing (`audio_chunks`, `timing_extraction_queue`).
*   Rapidly updating state (`narration_playback_state`).
*   Blob storage (PDFs, OPUS audio files).

### Bottlenecks for 1,000 Users
1.  **Postgres as a Queue**: Using Postgres for high-frequency queuing (`SKIP LOCKED`) works well for prototyping, but 1,000 active users generating hundreds of audio chunks will hammer the database with write/update locks, consuming IOPS and causing CPU spikes on the cheap Supabase free/pro tiers.
2.  **Playback State Writes**: The app updates playback progress (e.g., syncing word-level offset). Writing this to Postgres every 5 seconds per user will overwhelm connection pools and write capacity.
3.  **Storage Egress Costs**: Supabase storage is built on AWS S3. Distributing Megabytes of audio to 1,000 users daily will result in high bandwidth (egress) fees.
4.  **No Edge Caching**: Every request hits the central Postgres database, regardless of whether the data is static (like an AI summary) or dynamic.

---

## 2. Target Architecture: The Scalable & Cheap Stack

To support high scale on a budget, we must separate concerns: **Cold/Relational Data**, **Hot/Ephemeral Data**, and **Blob Storage**.

### A. Core Database: Supabase (PostgreSQL)
Keep Supabase, but restrict it to **Source of Truth** relational data.
*   **What stays**: User profiles, Auth, Billing entitlements, Document metadata, AI Insights.
*   **Action**: Implement heavy indexing on `user_id` and `document_id`.

### B. High-Velocity State & Queues: Redis
Introduce Redis (via Upstash free tier or a cheap $5 DigitalOcean managed Redis) to handle ephemeral, high-write data.
*   **Job Queues**: Replace Postgres `llm_jobs` and `audio_chunks` polling with Redis Lists or Redis Streams (e.g., via Celery/RQ in Python or Asynq in Go).
*   **Playback State Syncing**: When a user listens to audio, write their current timestamp to Redis. Run a Go cron job every 5 minutes to bulk-flush the latest Redis timestamps into Postgres for persistent history. This reduces DB writes by 99%.
*   **Rate Limiting**: Track API usage (e.g., tokens generated per minute) in Redis to instantly throttle abuse before it hits the LLM providers.

### C. Blob Storage & CDN: Cloudflare R2
Move all file storage away from Supabase Storage.
*   **Solution**: **Cloudflare R2**. It offers an S3-compatible API with **Zero Egress Fees**.
*   **Action**: The Go backend uploads PDFs and generated OPUS audio files directly to R2.
*   **Edge Caching**: Put a Cloudflare CDN in front of the R2 bucket. If 10 users request the same generated audio chunk, 9 of them are served from Cloudflare's edge cache for free, never hitting the backend or the R2 bucket.

### D. API Caching Strategy
Implement a caching layer in the Go HTTP handlers.
*   **Manifests**: The `GET /narrations/continue/:id` endpoint generates a heavy JSON manifest of audio chunks. Cache this JSON in Redis for 1 hour. Invalidate the cache key only when a new audio chunk finishes generation.
*   **AI Results**: Cache exact-match queries for `POST /ai/ask`. If User B asks the exact same question as User A on the same public document, return the cached answer immediately.

---

## 3. Data Actions & Automation Flow

By decoupling the data layer, the automation flow becomes highly efficient:

1.  **Document Upload**:
    *   File sent to Cloudflare R2.
    *   Metadata saved to Supabase Postgres.
    *   Event published to Redis Stream `new_document_uploaded`.
2.  **AI Insights Generation**:
    *   Python LLM Worker picks up the event from Redis.
    *   Calls free-tier LLM API (Groq/Cerebras).
    *   Writes `document_insights` directly to Postgres.
3.  **Audio Synthesis**:
    *   Free user? Send text manifesto to mobile app (On-device TTS).
    *   Premium user? Publish text chunks to Redis Queue `audio_generation`.
    *   Python TTS Worker picks up chunks, generates audio, uploads to R2.
    *   Updates chunk status in Postgres (so the mobile app can see it's ready).

## 4. Cost Analysis for 1,000 MAU

| Component | Provider | Cost / Month | Notes |
| :--- | :--- | :--- | :--- |
| **Relational DB** | Supabase Pro | $25 | Handles 100k+ users if reads are cached and writes are batched. |
| **Queues / Cache** | Upstash Redis | $0 - $10 | Pay per request (free up to 10k/day). Extremely cheap for queues. |
| **Blob Storage** | Cloudflare R2 | ~$0 | First 10GB/mo free. **$0 egress fees** means infinite audio streaming. |
| **Go API Server** | DigitalOcean/Fly.io | $5 - $10 | 1 vCPU / 1GB RAM is enough for stateless Go. |
| **Python Worker** | DigitalOcean | $10 - $20 | Handles async LLM/TTS routing and R2 uploads. |
| **LLM Inference** | Groq / Cerebras | $0 | Utilizing free tiers. |

**Total Estimated Infra Cost: ~$40 - $65 / month for 1,000 active users.**

---

## 5. Architectural Decisions Checklist

- [ ] **Migrate Storage to R2**: Update `storageProvider` interface in Go to point to Cloudflare R2 instead of Supabase storage.
- [ ] **Redis Integration**: Add `go-redis` to the Go backend.
- [ ] **Batch Writes**: Modify `SyncPlaybackState` to write to Redis immediately, and flush to Postgres asynchronously.
- [ ] **CDN Caching Rules**: Configure Cloudflare Page Rules to aggressively cache the `/cdn/audio/*` endpoints.
