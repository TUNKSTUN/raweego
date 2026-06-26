# 13. Parent Workflow Layer

To track the entire lifecycle from document ingestion through manifest completion, we introduce a central `processing_workflows` table. This provides a lightweight, Temporal-style workflow engine explicitly built on Go and PostgreSQL.

## The `processing_workflows` Table

```sql
CREATE TABLE processing_workflows (
    id UUID PRIMARY KEY,
    document_id UUID NOT NULL,
    narration_id UUID,
    status VARCHAR(50) NOT NULL, -- PENDING, RUNNING, COMPLETED, FAILED, CANCELLED
    current_step VARCHAR(50) NOT NULL, -- e.g., 'DOCUMENT_EXTRACTION', 'SENTENCE_SPLITTING', 'AUDIO_GENERATION'
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    attempts INT DEFAULT 0,
    last_error TEXT
);
```

## Hierarchy and Ownership
Every entity belongs to this single parent:
**Document** -> **Workflow** -> **Queue Jobs** -> **Chunks** -> **Manifest**

## Capabilities Unlocked
1. **Resume after restart**: Upon worker boot, it queries incomplete workflows to re-bootstrap or monitor `voice_generation_queue`.
2. **Admin UI**: A single query can render the health of a user's entire document upload.
3. **Metrics**: Tracking the duration between `started_at` and `completed_at` measures true user-perceived latency.
4. **Cancellation**: Cancelling the workflow cascades down to cancel all child Queue Jobs and marks the Manifest obsolete.
5. **Progress & Recovery**: Identifies workflows stuck in `DOCUMENT_EXTRACTION` before any queue jobs were even spawned.
