# Dependency Graph

```mermaid
graph TD
    %% Presentation Layer
    Mobile[Mobile Client - Expo]
    Web[Web Client - React/Vite]
    
    %% Gateway
    API[Go Backend API - Gin]
    
    %% API Routes -> UseCases
    Mobile -->|HTTP| API
    Web -->|HTTP| API
    
    API --> UseCases[UseCases / Domains]
    
    %% UseCases -> Infrastructure
    UseCases --> PostgresQueue[internal/infrastructure/queue]
    UseCases --> TTSRegistry[internal/infrastructure/tts]
    UseCases --> Storage[internal/infrastructure/storage]
    
    %% Infrastructure -> External DB/Services
    PostgresQueue --> PostgreSQL[(PostgreSQL / Supabase)]
    TTSRegistry --> PiperTTS[PiperTTS gRPC Service]
    TTSRegistry --> F5TTS[F5-TTS Service]
    Storage --> AWS_S3[(AWS S3 / R2)]
    
    UseCases --> LLMOps[LLMOps FastAPI Service]
    LLMOps --> Groq[(Groq API)]
```

- Mobile codebase strictly depends on React Native, Expo, and ConnectRPC (found in `mobile/package.json`).
- Backend core is strictly Go 1.25.0 standard library + Gin.
- Infrastructure strictly relies on PostgreSQL (no external message brokers like RabbitMQ or Kafka).
