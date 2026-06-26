# Phase Future: User Experience

These items have been deferred to the Future phase because the current architecture works well. Implementing these changes involves a large surface area of modifications.

---

## 1. JIT Generation / Resume Generation

**Why this matters:** Generating a 500-page book upfront takes hours and wastes credits if the user abandons it.
**Problem:** The system currently queues all sentences upfront.
**Current behavior:** Queues the whole book at priority 10.
**Desired behavior:** Only enqueue the first few chunks. Scrolling/listening queues the next chunks Just-In-Time (JIT) with a high priority.
**Implementation location:** `backend/internal/api/routes/narration_routes.go`
**Files involved:** `backend/internal/api/routes/narration_routes.go`, `backend/internal/infrastructure/queue/postgres_queue.go`
**Database changes:** None.
**Dependencies:** None.
**Risk:** High (Changes queue behavior, UX, billing, and priorities).
**Priority:** Future.
**Complexity:** High.
**Acceptance criteria:** Opening a document queues chunks on-demand instead of upfront.
**Rollback strategy:** Revert to upfront bulk enqueuing.
**Evidence:** 
- `backend/internal/infrastructure/queue/postgres_queue.go` (`EnqueueWithPriority` supports Priority 100).

---

## 2. Prefetch Audio URLs in Mobile App

**Why this matters:** Prevents buffering gaps between chunks.
**Problem:** Fetching the URL right before playback causes a delay.
**Current behavior:** TrackPlayer streams chunks iteratively.
**Desired behavior:** Preload the `react-native-track-player` queue with the next 3 `audio_url`s.
**Implementation location:** Mobile App (React Native).
**Files involved:** `mobile/app/...`
**Database changes:** None.
**Dependencies:** `react-native-track-player`
**Risk:** Low.
**Priority:** Future.
**Complexity:** Low.
**Acceptance criteria:** Seamless playback transitions with no network buffering delays.
**Rollback strategy:** Revert TrackPlayer queue logic.
**Evidence:** 
- `mobile/package.json` (`react-native-track-player` exists).

---

## 3. Handle Insufficient Credits Gracefully in UI

**Why this matters:** Users are left wondering why audio isn't playing if they ran out of Stripe credits mid-generation.
**Problem:** `VoiceWorker` marks jobs as `failed` and pushes them to DLQ if credits run out. The UI only sees a failed status.
**Current behavior:** The worker stops processing and dead-letters the chunk.
**Desired behavior:** Implement a standard HTTP poll on `GET /api/v1/narrations/:id/status` that returns `{ "blocked_by_credits": true }` to prompt the user to upgrade. (Strictly avoiding WebSockets).
**Implementation location:** Go API and React/Expo frontend.
**Files involved:** `backend/internal/api/routes/narration_routes.go`
**Database changes:** None.
**Dependencies:** None.
**Risk:** Low.
**Priority:** Future.
**Complexity:** Low.
**Acceptance criteria:** The mobile app displays an in-app prompt to upgrade via Stripe when blocked by credits.
**Rollback strategy:** Remove UI prompt.
**Evidence:** 
- `backend/internal/infrastructure/queue/worker.go` (Dead-letters on credit failure without specific UI alerts).
