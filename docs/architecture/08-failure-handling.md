# Failure Handling

This document records the exact error recovery mechanisms present in the codebase.

## 1. Queue Dead Lettering & Exponential Backoff
- **Location:** `backend/internal/infrastructure/queue/postgres_queue.go`
- **Mechanism:** The `voice_generation_queue` implements an automatic retry mechanism directly in SQL using exponential backoff: `updated_at < NOW() - (INTERVAL '1 minute' * POWER(2, attempts))`.
- **Dead-Letter Logic:** If `attempts >= 3`, `MarkFailed` assigns `status = 'dlq'`, halting further automatic retries.

## 2. TTS Provider Fallback
- **Location:** `backend/internal/infrastructure/tts/failover.go`, `backend/internal/infrastructure/queue/worker.go`
- **Mechanism:** The `VoiceWorker` invokes a `FailoverProvider` chain. If `usePremium` is true, the chain is `["elevenlabs", "openai", "mock"]`. Otherwise, it is `["pipertts", "f5", "mock"]`.
- **Behavior:** If the primary provider fails (e.g. timeout or 500 error), it iterates to the next provider in the slice without failing the parent job.

## 3. Worker Crash Recovery
- **Location:** `backend/internal/infrastructure/queue/postgres_queue.go`
- **Mechanism:** Stalled processing jobs are automatically reclaimed by the `Dequeue` query: `(status = 'processing' AND updated_at < NOW() - INTERVAL '5 minutes')`. 

## 4. Global API Error Handling
- **Location:** `backend/cmd/main.go`
- **Mechanism:** The Gin HTTP router uses `gin.Recovery()` to catch panics and `sentrygin.New(sentrygin.Options{Repanic: true})` to ship errors to Sentry.

## Excluded Mechanisms
- Circuit Breakers: **NOT FOUND IN CURRENT CODEBASE**
- Kubernetes Auto-Restart: **NOT FOUND IN CURRENT CODEBASE**
