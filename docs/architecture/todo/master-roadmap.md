# Master Reliability Roadmap

This roadmap outlines the prioritized implementation phases to fortify the existing RaweeGo Go/Postgres/Python architecture based on strict code evidence and pragmatic resilience over complexity.

---

## [Phase P0: Critical Reliability](./P0-critical-reliability.md)

1. **Idempotency:** Prevent duplicate audio generation and billing.
2. **Provider Timeouts:** Ensure every TTS provider call owns a strict, isolated context timeout.
3. **Failure Metadata:** Store `last_error` in queue tables for DLQ debugging.
4. **Checksum Validation:** Store and verify `checksum` and `content_length` in `audio_chunks` to catch truncated uploads (`S3 size == DB size`).
5. **Zero-Byte Validation:** Protect storage from silent 0-byte TTS HTTP 200 failures.
6. **Granular Progress Stages:** Add `current_stage` tracking without overriding the core queue `status`.
7. **Independent Timing Extraction Readiness:** Add a `timings_available` boolean to untangle audio readiness from timing extraction.

---

## [Phase P1: Observability](./P1-observability.md)

1. **Queue Metrics:** Expose a simple `/health/queue` endpoint aggregating Postgres queue status counts.
2. **Structured Context Logging:** Correlate `job_id`, `chunk_id`, and `provider` globally via `slog`.
3. **Provider Statistics:** Track `success_count`, `failure_count`, and `avg_latency_ms` per provider in a `provider_stats` table for failover tuning.
4. **Generation Progress Tracking:** Update progress % directly inside `VoiceWorker` (avoiding database triggers).

---

## [Phase P2: Recovery and Maintenance](./P2-recovery-maintenance.md)

1. **Job Heartbeats:** Maintain `updated_at` to avoid reclaiming healthy long-running jobs.
2. **Single-Job Replay Admin API:** Replay specific jobs safely via `POST /admin/jobs/{id}/retry`.
3. **Storage Orphan Cleanup Report:** Generate a report for candidate orphans. Delete only after manual review + 30 days of retention.

---

## [Phase Future: User Experience](./P3-user-experience.md)

1. **JIT Generation:** Defer upfront generation to dynamic on-demand chunking (large architectural shift).
2. **Prefetch Optimization:** Pre-load the TrackPlayer to ensure seamless playback.
3. **Credit UX Improvements:** Provide blocked states via polling (no WebSockets) to prompt Stripe upgrades gracefully.
