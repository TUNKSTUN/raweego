# 05. Job State Machine (Postgres Queue)

The physical row in `voice_generation_queue` managing worker concurrency.

## States
1. `queued`: Available for `FOR UPDATE SKIP LOCKED`.
2. `processing`: Locked by a worker.
3. `completed`: Audio generated successfully.
4. `failed`: Terminal failure due to exceeding retry limits.
5. `dlq`: Dead-lettered due to fatal error or max retries.
6. `cancelled`: User deleted document or changed voice mid-generation.

## Allowed Transitions
- `queued` -> `processing` | `cancelled`
- `processing` -> `completed` | `queued` (retry) | `dlq` | `cancelled`

## Ownership
- The `PostgresQueue` layer exclusively owns `queued`, `completed`, `cancelled`, and `dlq`.
- The `VoiceWorker` holds a temporary lease on `processing`.

## Cancellation & Timeouts
The `VoiceWorker` must check `ctx.Done()` at every major stage. If cancelled, it halts and marks the job `cancelled`.

**Cancellation Reasons:**
Must log the explicit reason inside `cancel_reason`:
- `VOICE_CHANGED`
- `DOCUMENT_DELETED`
- `USER_REQUESTED`
- `ADMIN_ACTION`

## Retry & Recovery Strategy
- A job stays in `processing` until the worker calls `Complete()` or `MarkFailed()`.
- If the worker crashes, the heartbeat `updated_at` stops updating. After 5 minutes, `updated_at < NOW() - 5m`, the PostgresQueue moves it back to `queued`.
