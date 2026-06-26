# Running the Raweego Local Environment

This guide explains how to spin up the fully decoupled Raweego architecture on your local machine using Docker Compose. The environment consists of the Go API Backend, a Redis cache, the Python gRPC PiperTTS Worker, and the Python HTTP LLMOps Worker.

## Prerequisites

- **Docker & Docker Compose**: Ensure Docker Desktop (or the Docker Engine) is running.
- **API Keys**: You will need a `GROQ_KEY` to run the AI Insights and Q&A features.

## 1. Environment Variables

Create a `.env` file in the `backend/` directory (`backend/.env`) with your necessary environment variables. The system has graceful fallbacks, but the following are highly recommended for the full experience:

```env
# Required for LLMOps (Insights, Study Tools, Document Q&A)
GROQ_KEY=gsk_your_groq_api_key_here

# Optional: ElevenLabs / OpenAI TTS Fallbacks
# ELEVEN_LABS_API_KEY=your_key
# OPENAI_API_KEY=your_key
```

*Note: You do not need to set `LLMOPS_URL` or `PIPERTTS_GRPC_URL` locally, as Docker Compose networks them automatically.*

## 2. Starting the Workload

From the root of the repository (`c:\dev\raweego`), spin up the entire cluster using docker-compose:

```bash
docker-compose up --build
```

This command will:
1. Build the Go Backend container.
2. Build the `pipertts` Python container and install `grpcio`.
3. Build the `llmops` Python container and install FastAPI and the Groq SDK.
4. Pull and start a Redis 7 Alpine container.
5. Boot all services and attach them to a shared internal network.

### Scaling Workers for Heavy Loads

If you are simulating a high load of document ingestion, you can scale the Python workers horizontally. Docker Compose will automatically load-balance requests across the replicas.

```bash
# Scale the CPU-intensive TTS generators to 3 containers
docker-compose up --build --scale pipertts=3
```

## 3. Architecture Connectivity

When running locally, here is how the services communicate:

### Go Backend (Port 3000)
- Exposes the public REST API and Swagger Docs on `http://localhost:3000`.
- Manages the PostgreSQL Background Queue.
- **Healthcheck**: `curl http://localhost:3000/api/v1/health`

### PiperTTS Service (Internal Port 50051)
- Runs a high-performance Python `grpc.aio.server()`.
- The Go Backend maintains a persistent HTTP/2 gRPC stream to this container.
- Converts text to audio streams using the local CPU without relying on external cloud APIs.

### LLMOps Service (Port 8001)
- Runs a FastAPI HTTP Server.
- The Go Backend makes standard `http.Client` POST requests here for heavy prompt-engineering tasks.
- **Healthcheck**: `curl http://localhost:8001/health`

## 4. Testing the Decoupled Flow

### A. Testing AI Insights (LLMOps)
When a document is uploaded, the Go Backend will POST the extracted text to the `llmops` container. You can monitor the Docker logs to see the LLMOps container receive the payload, query Groq natively, and return the summary.

### B. Testing Narration (PiperTTS)
When you request a narration via the API:
1. The Go API drops a job into the Postgres Queue.
2. The Go `VoiceWorker` dequeues it and establishes a gRPC stream to `pipertts:50051`.
3. You will see gRPC logs in the `pipertts` container outputting audio chunks.
4. The Go Backend receives the chunks natively and stores them in your R2/local storage bucket.

## 5. Shutting Down Cleanly

To stop the cluster and gracefully shut down the gRPC connections and HTTP workers, simply press `Ctrl+C` in the terminal where Docker Compose is running, or execute:

```bash
docker-compose down
```

This will gracefully terminate the Go backend (allowing in-flight requests to drain) and kill the Python containers.
