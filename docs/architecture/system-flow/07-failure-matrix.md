# 07. Failure Matrix

| Failure Event | Detection | Timeout/Limit | Recovery / Compensation | DLQ Action |
|---|---|---|---|---|
| **Provider Timeout (e.g. ElevenLabs)** | `context.DeadlineExceeded` | 30s | Catch error, try next provider in `FailoverProvider` | None |
| **Provider returns 0-byte audio** | `len(audio) < 1024` | N/A | Treat as HTTP 500, trigger fallback chain | None |
| **Worker Crash mid-generation** | DB `updated_at` stops updating | 5 minutes | Postgres `Dequeue` steals the job back to `queued` | None |
| **S3 Upload Succeeds, DB Update Fails** | Network error on `sql.Exec` | 5s | Job retries. Worker hits idempotency check, sees S3 file, updates DB | None |
| **Timing Extraction Crash** | Worker panics | 45s | Mark `timings_status=failed`. Audio remains `status=ready` (playable) | None |
| **Max Retries Reached** | `attempts >= 3` | N/A | Move to `dlq`. Refund Stripe credits | Admin must review |
| **DB Restart / Outage** | `sql.ErrConnDone` | N/A | Workers crash and restart. Jobs revert to `queued` automatically | None |
| **Document Deletion Mid-Generation** | FK Violation or `CANCELLED` state | N/A | Soft delete document (`deleted=true`, `deleted_at`). Cleanup S3 after 30 days. | None |
| **Voice Change Mid-Generation** | Context Cancellation (`ctx.Done()`) | N/A | Cancel `VoiceWorker`. Job moves to `cancelled`. Create new narration version. | None |
