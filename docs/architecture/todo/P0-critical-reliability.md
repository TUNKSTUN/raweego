# Phase P0: Critical Reliability

This phase focuses on critical reliability gaps in the existing RaweeGo architecture, strictly using the Postgres Queue and Go worker.

---

## 1. Implement Audio Generation Idempotency

**Why this matters:** Prevents duplicate AI provider billing and CPU cycles if a worker crashes post-generation but pre-update.
**Problem:** The `VoiceWorker` blindly generates audio if a job is dequeued. If the worker crashes during storage upload, the next retry will regenerate the same audio from scratch.
**Current behavior:** `processNextJob` unconditionally calls `failoverProvider.GenerateAudio`.
**Desired behavior:** Check if the generated audio already exists in the `audio_chunks` table or if a deterministic hash of the text + voice already maps to an existing file in S3 before calling the TTS provider.
**Implementation location:** `VoiceWorker.processNextJob` inside `worker.go`.
**Files involved:** `backend/internal/infrastructure/queue/worker.go`
**Database changes:** Add an `idempotency_hash` column to `audio_chunks` or rely on a deterministic object key.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P0.
**Complexity:** Medium.
**Acceptance criteria:** Re-queuing a chunk that was already generated does not trigger a provider HTTP call but safely updates the DB to `ready`.
**Rollback strategy:** Revert worker logic; no destructive DB changes.
**Evidence:** 
- `backend/internal/infrastructure/queue/worker.go` (No idempotency check before `failoverProvider.GenerateAudio`).

---

## 2. Enforce Strict Provider Timeouts

**Why this matters:** A hanging TTS service will indefinitely lock the worker thread, reducing throughput to 0. Every provider must own its timeout.
**Problem:** `FailoverProvider` relies on underlying contexts, but if they aren't bounded properly, a local Python TTS service that hangs can freeze the Goroutine.
**Current behavior:** Uses context from the dequeue worker, but the context might not have a strict per-provider timeout applied before `GenerateAudio`.
**Desired behavior:** Wrap every provider call inside a `context.WithTimeout` specifically calibrated for that provider (e.g., 30s for ElevenLabs, 60s for F5-TTS), not globally.
**Implementation location:** `FailoverProvider.GenerateAudio`
**Files involved:** `backend/internal/infrastructure/tts/failover.go`
**Database changes:** None.
**Dependencies:** None (Go `context`).
**Risk:** Low.
**Priority:** P0.
**Complexity:** Low.
**Acceptance criteria:** If F5-TTS hangs for > 60s, it errors out and triggers the failover cleanly.
**Rollback strategy:** Revert timeout wrappers.
**Evidence:** 
- `backend/internal/infrastructure/tts/failover.go` (Loops over providers without isolated strict timeouts).

---

## 3. Capture Failure Metadata

**Why this matters:** Critical for debugging dead-lettered jobs.
**Problem:** The DLQ marks jobs as `dlq` but drops the actual error string.
**Current behavior:** `w.queue.MarkFailed(ctx, job.ID, job.Attempts)` only bumps attempts. The actual error (`err` from `GenerateAudio`) is logged via `log.Printf` but not persisted.
**Desired behavior:** `MarkFailed` accepts an `errorReason` string and updates a `last_error` column in `voice_generation_queue`.
**Implementation location:** `PostgresQueue.MarkFailed` and `VoiceWorker.processNextJob`.
**Files involved:** `backend/internal/infrastructure/queue/postgres_queue.go`, `backend/internal/infrastructure/queue/worker.go`
**Database changes:** Add `last_error TEXT` to `voice_generation_queue`.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P0.
**Complexity:** Low.
**Acceptance criteria:** Failed jobs in the DB show exactly why they failed.
**Rollback strategy:** Ignore the `last_error` column.
**Evidence:**
- `backend/internal/infrastructure/queue/postgres_queue.go` (`MarkFailed` lacks error parameter).

---

## 4. Checksum and Content Length Validation

**Why this matters:** Catches truncated uploads, ffmpeg bugs, and storage anomalies.
**Problem:** Audio is uploaded but its integrity is never tracked or verified against what's actually in storage.
**Current behavior:** The worker uploads the byte slice but doesn't store file size or checksums in the DB.
**Desired behavior:** Compute a checksum of the bytes and content length before upload. Store `checksum`, `content_length`, and `provider_used` in `audio_chunks`. Verify `S3 size == DB size`.
**Implementation location:** `VoiceWorker.processNextJob`
**Files involved:** `backend/internal/infrastructure/queue/worker.go`
**Database changes:** Add `checksum` and `content_length` to `audio_chunks`.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P0.
**Complexity:** Medium.
**Acceptance criteria:** S3 size matches DB size; mismatched chunks fail validation.
**Rollback strategy:** Revert verification logic.
**Evidence:**
- `backend/internal/infrastructure/queue/worker.go` (Uploads bytes without tracking size or checksums).

---

## 5. Zero-Byte Audio Protection

**Why this matters:** Many TTS providers silently fail and return a valid HTTP 200 with empty audio, silently poisoning storage.
**Problem:** `worker.go` does not check the length of `audioBytes` or the `outBuf` from FFmpeg.
**Current behavior:** Uploads whatever byte slice `GenerateAudio` returns.
**Desired behavior:** Before calling `StorageProv.Upload()`, verify `len(audioBytes) > 1024` (or reasonable minimum). If not, throw an error and trigger a retry/failover.
**Implementation location:** `VoiceWorker.processNextJob`
**Files involved:** `backend/internal/infrastructure/queue/worker.go`
**Database changes:** None.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P0.
**Complexity:** Low.
**Acceptance criteria:** Files smaller than 1KB are rejected and trigger a retry rather than being uploaded.
**Rollback strategy:** Remove length check.
**Evidence:**
- `backend/internal/infrastructure/tts/f5.go` (Reads stdout from ffmpeg but doesn't validate minimum output size).

---

## 6. Granular Progress Stages

**Why this matters:** Helps identify exactly where a job is stuck without breaking the core `Dequeue` query logic.
**Problem:** Current statuses (`queued`, `processing`) are too coarse. Changing them breaks dequeue logic.
**Current behavior:** A job is marked `processing` for its entire lifecycle.
**Desired behavior:** Keep `status` as `processing`, but add a `current_stage` column. The worker updates `current_stage` to `generating`, `encoding`, `uploading`, or `timing_extracting` as it works.
**Implementation location:** `VoiceWorker.processNextJob`
**Files involved:** `backend/internal/infrastructure/queue/worker.go`
**Database changes:** Add `current_stage` varchar column to `voice_generation_queue`.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P0.
**Complexity:** Medium.
**Acceptance criteria:** Jobs clearly display their current execution phase in the database.
**Rollback strategy:** Drop `current_stage` column.
**Evidence:** 
- `backend/migrations/full_schema.sql` (`voice_generation_queue` schema).

---

## 7. Independent Timing Extraction Readiness

**Why this matters:** Audio is still playable even if word-level timings are delayed or fail.
**Problem:** Mixing audio readiness with timing readiness (e.g. `ready_no_timings`) leads to a state explosion.
**Current behavior:** Status toggles to `ready` regardless of timing extraction success.
**Desired behavior:** Keep audio `status=ready`. Add an independent boolean `timings_available` or `timings_status=pending` to the `audio_chunks` table to track timing readiness separately.
**Implementation location:** `VoiceWorker.processNextJob`
**Files involved:** `backend/internal/infrastructure/queue/worker.go`
**Database changes:** Add `timings_available BOOLEAN DEFAULT FALSE` to `audio_chunks`.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P0.
**Complexity:** Low.
**Acceptance criteria:** A failure in timing extraction enqueueing does not prevent the user from hearing the generated audio.
**Rollback strategy:** Drop `timings_available` column.
**Evidence:**
- `backend/internal/infrastructure/queue/worker.go` (Line 183-191: "Failed to queue timing extraction").
