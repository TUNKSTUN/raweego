# Phase P2: Recovery and Maintenance

This phase introduces mechanisms to clean up and recover jobs automatically.

---

## 1. Job Heartbeats

**Why this matters:** Ensures long-running generation jobs aren't incorrectly assumed dead by the 5-minute reclamation query.
**Problem:** `Dequeue` reclaims jobs where `updated_at < NOW() - INTERVAL '5 minutes'`. If an LLM or TTS model legitimately takes 6 minutes, another worker will pick it up.
**Current behavior:** `updated_at` is only set when the job is dequeued.
**Desired behavior:** Spawn a lightweight goroutine inside `VoiceWorker.processNextJob` that executes an `UPDATE voice_generation_queue SET updated_at = NOW() WHERE id = $1` every 2 minutes while the job is running.
**Implementation location:** `VoiceWorker.processNextJob`
**Files involved:** `backend/internal/infrastructure/queue/worker.go`
**Database changes:** None.
**Dependencies:** None.
**Risk:** Medium.
**Priority:** P2.
**Complexity:** Medium.
**Acceptance criteria:** A 10-minute generation job is not stolen by another worker.
**Rollback strategy:** Remove heartbeat goroutine.
**Evidence:** 
- `backend/internal/infrastructure/queue/postgres_queue.go` (Hardcoded 5-minute reclamation).

---

## 2. Admin Replay Single Job

**Why this matters:** Replaying all DLQ jobs is dangerous; fine-grained control is much safer.
**Problem:** When jobs fail to DLQ, recovering them requires manual SQL or blunt force retries across the entire table.
**Current behavior:** No programmatic way to recover specific jobs.
**Desired behavior:** Create `POST /admin/jobs/{id}/retry` that specifically resets the attempts and status to `queued` for a single job ID.
**Implementation location:** `backend/internal/api/routes/admin_routes.go`
**Files involved:** `backend/internal/api/routes/*.go`, `backend/internal/infrastructure/queue/postgres_queue.go`
**Database changes:** None.
**Dependencies:** None.
**Risk:** Low.
**Priority:** P2.
**Complexity:** Low.
**Acceptance criteria:** An admin can hit an endpoint to immediately re-queue a single stuck `dlq` job.
**Rollback strategy:** Delete the endpoint.
**Evidence:** 
- `backend/internal/infrastructure/queue/postgres_queue.go` (No single-job retry exists).

---

## 3. Storage Orphan Cleanup Report

**Why this matters:** Prevents S3 storage bloat from aborted narrations, but automatic deletion is too dangerous and risks wiping out perfect audio during DB replication lag.
**Problem:** If `StorageProvider.Upload` succeeds but the DB UPDATE fails, the file sits in S3 forever.
**Current behavior:** No cleanup routine.
**Desired behavior:** Implement a safer 3-phase approach: 
1. `Phase 1`: Generate report marking objects as `candidate orphan`.
2. `Phase 2`: Manual review.
3. `Phase 3`: Delete only after 30 days. Never delete immediately.
**Implementation location:** `backend/internal/jobs/scheduler.go`
**Files involved:** `backend/internal/jobs/scheduler.go`
**Database changes:** Optional table for orphaned tracking.
**Dependencies:** `github.com/aws/aws-sdk-go-v2/service/s3`
**Risk:** Low (Because it's report-only initially).
**Priority:** P2.
**Complexity:** Medium.
**Acceptance criteria:** A weekly report identifies S3 files older than 30 days missing from the DB.
**Rollback strategy:** Disable cron job.
**Evidence:** 
- `backend/internal/infrastructure/queue/worker.go` (Uploads before DB commit).
