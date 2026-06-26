# 10. Observability

Every state transition must be visible.

## Metrics (In-Database)
- **Queue Depth:** `GET /health/queue` -> `SELECT status, count(*) FROM voice_generation_queue`
- **Provider Latency & Success:** `provider_stats` table tracking `success_count`, `failure_count`, `avg_latency_ms`.

## Stage History Table
To provide fine-grained execution tracing across the pipeline, a `stage_history` table logs every step per job:
```sql
job_id UUID,
stage VARCHAR,
started_at TIMESTAMPTZ,
ended_at TIMESTAMPTZ,
duration_ms INT,
error TEXT
```

## Correlation IDs (Go `slog`)
Every log emitted inside the `VoiceWorker` or API must include a contextual payload:
```go
logger := slog.With(
    slog.String("job_id", job.ID),
    slog.String("chunk_id", job.ChunkID),
    slog.String("narration_id", job.NarrationID),
    slog.String("provider", currentProvider),
)
```

## Log Examples
- `[INFO] Dequeued job {"job_id": "123", "attempts": 1}`
- `[WARN] Provider timeout {"job_id": "123", "provider": "elevenlabs", "latency_ms": 30000}`
- `[INFO] Idempotency cache hit {"job_id": "123", "s3_key": "abc.opus"}`

## Stuck Jobs
- Monitored via SQL: `SELECT * FROM voice_generation_queue WHERE status='processing' AND updated_at < NOW() - INTERVAL '3 minutes'`
