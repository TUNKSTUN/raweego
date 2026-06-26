# Phase P1: Observability

This phase improves the visibility of the existing Go/Postgres/Python architecture without adding Prometheus or Grafana.

---

## 1. In-Database Queue Metrics

**Why this matters:** Admins need to know if the Postgres Queue is backing up.
**Problem:** We rely on raw SQL queries to check queue depth.
**Current behavior:** No centralized endpoint tracks queue health.
**Desired behavior:** Expose `GET /health/queue` that runs a fast aggregate query: `SELECT status, count(*) FROM voice_generation_queue GROUP BY status;`. No Prometheus needed yet.
**Implementation location:** `backend/internal/api/routes/health_routes.go`
**Files involved:** `backend/internal/api/routes/health_routes.go`
**Database changes:** None.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P1.
**Complexity:** Low.
**Acceptance criteria:** A lightweight endpoint returns the count of `queued`, `dlq`, and `processing` jobs.
**Rollback strategy:** Delete the endpoint.
**Evidence:** 
- `backend/cmd/main.go` (`/health/ready` doesn't expose queue metrics).

---

## 2. Structured Context Logging

**Why this matters:** Debugging a specific audio chunk requires tracing it across the worker and API.
**Problem:** Log statements use standard `log.Printf` with varying formats.
**Current behavior:** Logs look like `Processing job <ID> for chunk <ID>`.
**Desired behavior:** Use `log/slog` globally. Pass a contextual logger down into `VoiceWorker` containing `job_id`, `chunk_id`, and `user_id` so every log line is correlated.
**Implementation location:** `VoiceWorker.processNextJob`
**Files involved:** `backend/internal/infrastructure/queue/worker.go`
**Database changes:** None.
**Dependencies:** `log/slog`
**Risk:** Low.
**Priority:** P1.
**Complexity:** Low.
**Acceptance criteria:** Log lines output strict JSON with correlated IDs.
**Rollback strategy:** Revert to `log.Printf`.
**Evidence:**
- `backend/internal/infrastructure/queue/worker.go` (Uses `log.Printf`).

---

## 3. Provider Statistics Table

**Why this matters:** Identifies if a specific TTS provider (e.g., ElevenLabs) is consistently failing, useful for failover tuning.
**Problem:** The `FailoverProvider` loops providers and returns the first success, hiding degradation and latency.
**Current behavior:** Errors are logged but not aggregated per-provider.
**Desired behavior:** Create a simple DB table `provider_stats` to track `provider`, `success_count`, `failure_count`, and `avg_latency_ms`. Update it asynchronously when `FailoverProvider` finishes a call.
**Implementation location:** `FailoverProvider.GenerateAudio`
**Files involved:** `backend/internal/infrastructure/tts/failover.go`
**Database changes:** Create `provider_stats` table.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P1.
**Complexity:** Medium.
**Acceptance criteria:** Querying the table shows success percentages (e.g., Piper 95%, ElevenLabs 99%).
**Rollback strategy:** Drop `provider_stats` table.
**Evidence:** 
- `backend/internal/infrastructure/tts/failover.go` (Fails silently without tracking success/failure rates).

---

## 4. Generation Progress Tracking

**Why this matters:** Users need to see a real progress percentage.
**Problem:** No aggregate rollup of completed vs pending chunks.
**Current behavior:** The frontend polls for chunks but lacks completion percentage.
**Desired behavior:** Add `total_chunks` and `completed_chunks` to `narrations`. Update these fields explicitly inside `VoiceWorker` rather than using database triggers (which can be hard to debug).
**Implementation location:** `VoiceWorker.processNextJob`
**Files involved:** `backend/migrations/full_schema.sql`, `backend/internal/infrastructure/queue/worker.go`
**Database changes:** Add `total_chunks INTEGER`, `completed_chunks INTEGER` to `narrations`.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P1.
**Complexity:** Medium.
**Acceptance criteria:** The API returns a concrete `{ "progress": 85 }` percentage.
**Rollback strategy:** Revert worker updates.
**Evidence:** 
- `backend/migrations/full_schema.sql` (Narrations table lacks progress tracking).
