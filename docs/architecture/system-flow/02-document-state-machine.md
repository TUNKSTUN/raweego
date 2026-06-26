# 02. Document State Machine

The document represents the core input text before any audio context is applied.

## States
1. `UPLOADING`: Bytes being streamed to S3.
2. `EXTRACTING`: PDF/Raw text parsing.
3. `SENTENCING`: NLP/Regex sentence splitting.
4. `READY`: Document is fully parsed and ready for narration.
5. `FAILED`: Terminal error (e.g. corrupt PDF).

## Allowed Transitions
- `UPLOADING` -> `EXTRACTING` | `FAILED`
- `EXTRACTING` -> `SENTENCING` | `FAILED`
- `SENTENCING` -> `READY` | `FAILED`

## Terminal States
- `READY`
- `FAILED`

## Retry States
- `EXTRACTING` (Retry up to 3 times for transient issues)

## Detectable Inconsistencies
- A document stuck in `EXTRACTING` for > 60 seconds without an active heartbeat is considered an abandoned worker state. It transitions back to `EXTRACTING` (retry) or `FAILED` after max attempts. Most PDFs parse in seconds.
