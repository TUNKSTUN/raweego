# Communication Map

| Mechanism | Producer | Consumer | Files/Evidence | Payloads | Direction | Trigger |
|---|---|---|---|---|---|---|
| **REST (HTTP)** | Mobile/Web Apps | Go Backend | `backend/internal/api/routes/*.go` | JSON | Bidirectional | User Interaction |
| **REST (HTTP)** | Go Backend | LLMOps (Python) | `backend/internal/usecase/ai_agent.go` (Port 8001) | JSON | Backend -> LLMOps | Backend UseCase execution |
| **REST (HTTP)** | Go Backend | F5-TTS | `backend/internal/infrastructure/tts/f5.go` | JSON (text, voice_id) | Backend -> F5-TTS | `VoiceWorker` Job |
| **REST (HTTP)** | Go Backend | ElevenLabs/OpenAI | `backend/internal/infrastructure/tts/*.go` | JSON | Backend -> External API | `VoiceWorker` Job |
| **gRPC** | Go Backend | PiperTTS | `docker-compose.yml`, `backend/internal/infrastructure/tts/pipertts_grpc.go` | Protobuf | Backend -> PiperTTS | `VoiceWorker` Job |
| **Database Polling** | Postgres (`voice_generation_queue`) | Go Backend (`VoiceWorker`) | `backend/internal/infrastructure/queue/worker.go` | DB Rows (SQL `SKIP LOCKED`) | DB -> Backend | 2-Second Ticker |

### Excluded Mechanisms
- WebSocket: **NOT FOUND IN CURRENT CODEBASE**
- RabbitMQ / Kafka / Redis Queues: **NOT FOUND** (Queue is strictly Postgres-based).
- SSE: Evidence exists in `mobile/package.json` (`react-native-sse`), but backend SSE implementation is **UNKNOWN / LOW CONFIDENCE**.
