# External Integrations

| Service | Purpose | Files Using It | Environment Variables | Failure Handling | Evidence |
|---|---|---|---|---|---|
| **Stripe** | Subscriptions and payments | `backend/internal/api/routes/payment_routes.go` (inferred) | *UNKNOWN* | *UNKNOWN* | `backend/go.mod` (`github.com/stripe/stripe-go`) |
| **Sentry** | Error Tracking and Tracing | `backend/cmd/main.go` | `cfg.SentryDSN` | Wraps errors globally via `sentrygin.New` | `backend/go.mod` (`github.com/getsentry/sentry-go`) |
| **AWS S3 / R2** | Object Storage for audio and images | `backend/internal/infrastructure/storage/*.go` | *UNKNOWN* | Returns standard Go errors | `backend/go.mod` (`github.com/aws/aws-sdk-go-v2/service/s3`) |
| **Groq (Llama 3.1)** | LLM Inference for summaries and flashcards | `services/llmops/worker.py` | `GROQ_KEY` | `try/except` returns HTTP 500 | `docker-compose.yml`, `worker.py` |
| **ElevenLabs** | External TTS Provider | `backend/internal/infrastructure/tts/elevenlabs.go` | `settings.ElevenLabsAPIKeyEncrypted` (BYOK) | Gracefully falls back to other providers via FailoverProvider | `backend/internal/infrastructure/queue/worker.go` |
| **OpenAI** | External TTS Provider | `backend/internal/infrastructure/tts/openai.go` | *UNKNOWN* | Falls back via FailoverProvider | `backend/internal/infrastructure/tts/openai.go` |
