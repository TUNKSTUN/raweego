# 08. Recovery Strategy

This document defines how the system recovers from catastrophic interruptions.

## Process Crash / Machine Reboot
- **Assumption:** The `VoiceWorker` binary terminates abruptly.
- **State Read:** On restart, the worker queries `voice_generation_queue`.
- **Duplicate Prevention:** Any jobs previously locked by the crashed worker will have a stale `updated_at`. After 5 minutes, they become visible to `Dequeue`. The worker picks them up. Idempotency checks (S3 HeadObject) prevent re-generating audio that was successfully uploaded before the crash.

## Stuck State Reclamation
- **Abandoned Processing:** `UPDATE voice_generation_queue SET status='queued' WHERE status='processing' AND updated_at < NOW() - INTERVAL '5 minutes'`
- **Abandoned Uploads:** A weekly cron job queries S3 for objects older than 30 days without a matching `audio_chunks` record (or tied to a soft-deleted document) and deletes them. Immediate deletion is strictly forbidden to protect against replication lag.

## Cancellation & Interruption
- **State Check:** `VoiceWorker` checks `ctx.Done()` before any expensive operation (e.g. ElevenLabs API call, FFmpeg encoding, S3 Upload).
- **Soft Deletion:** If a user deletes a document, the DB sets `deleted=true` and `deleted_at=NOW()`. The active contexts are cancelled. Storage cleanup occurs 30 days later.

## Admin Intervention
- **Replaying DLQ:** `POST /admin/jobs/{id}/retry` resets `attempts=0`, `status='queued'`, allowing a specific job to re-enter the pipeline cleanly.
