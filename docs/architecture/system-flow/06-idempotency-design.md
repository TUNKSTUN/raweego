# 06. Idempotency Design

Every stage of the pipeline must be safe to retry without causing data duplication or double-billing.

## Stage 1: Document Processing
- **Natural Key:** `sha256(file_bytes)`
- **Duplicate Detection:** `ON CONFLICT (hash) DO UPDATE SET updated_at=NOW()`
- **Safe Retries:** If text extraction crashes, repeating it overwrites the temporary `extracted_text` field.

## Stage 2: Audio Generation (VoiceWorker)
- **Idempotency Key:** `sha256(chunk_id + text + voice_id)`
- **Duplicate Detection:** Before calling `FailoverProvider.GenerateAudio`, query `audio_chunks` or check `S3.HeadObject` for the deterministic hash key.
- **Safe Retries:** If S3 upload fails, repeating generation uses the cached audio from S3 (bypassing TTS billing).
- **Compensation:** If a worker crashes mid-upload, the PostgresQueue `5-minute` heartbeat timeout releases the lock. The next worker finds the S3 object exists and instantly marks it `ready`.

## Stage 3: Billing & Deductions
- **Idempotency Key:** `voice_generation_queue.id` (Job ID)
- **Duplicate Detection:** Deduct credits within a DB transaction tied to `status='processing'`. 

## Explicit Compensation
When errors or cancellations occur, compensation must be a first-class action:
- **Refund Transactions:** If generation fails completely and transitions to `dlq` (e.g. Provider timeout), execute a refund transaction to restore the deducted user credits.
- **Obsolete Cleanup:** If a chunk successfully uploads but the user changes the voice (triggering a `VOICE_CHANGED` cancel), mark the generated chunk obsolete and GC it after the standard 30-day retention period.
