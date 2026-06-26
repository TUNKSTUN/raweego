# Python Service Documentation

> **Location:** `backend/tts_engine/` · `backend/scripts/`  
> **Runtime:** Python 3.10+ with FastAPI (TTS engine) and CLI script (Groq agent)

---

## Overview

Raweego's backend is composed of two distinct Python services, both invoked by the Go backend:

| Service | Path | Protocol | Purpose |
|---|---|---|---|
| **TTS Engine** | `backend/tts_engine/main.py` | HTTP REST | Local on-device speech synthesis using ChatTTS |
| **Groq AI Agent** | `backend/scripts/groq_agent.py` | stdin/stdout (subprocess) | LLM-powered document insights via Groq API |

These two services are independent — the TTS engine is a long-running HTTP server, while the Groq agent is a stateless subprocess invoked per-request.

---

## 1. TTS Engine (`backend/tts_engine/`)

### What it does

The TTS engine is a **FastAPI microservice** that wraps [ChatTTS](https://github.com/2noise/ChatTTS) — a local, open-source neural text-to-speech model. It runs as a standalone HTTP server and is called by the Go `VoiceWorker` as the **`f5`** provider in the TTS provider chain.

### Files

| File | Role |
|---|---|
| `main.py` | FastAPI application entrypoint |
| `requirements.txt` | Python dependencies |
| `run_tts.bat` | Windows startup script |
| `voices/` | Directory for cached voice embedding files |
| `venv/` | Local Python virtual environment |

### Running the Engine

```bash
# Windows
run_tts.bat

# Manual
venv\Scripts\activate
uvicorn main:app --host 0.0.0.0 --port 8000
```

The server binds on `0.0.0.0:8000` and is expected to be available locally when the Go backend starts.

---

### API Reference

#### `GET /health`

Health check. Returns model readiness status.

**Response:**
```json
{ "status": "ok", "model_ready": true }
```

`model_ready` is `false` if ChatTTS failed to load on startup.

---

#### `POST /v1/audio/speech`

Generate speech audio from text.

**Request body:**
```json
{
  "text": "The quick brown fox jumps over the lazy dog.",
  "voice": "v_ahmed_1",
  "ref_audio": null,
  "ref_text": null
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `text` | string | ✅ | Text to synthesize |
| `voice` | string | ❌ | Voice ID string (hashed to a deterministic speaker seed) |
| `ref_audio` | string | ❌ | Reserved for future voice cloning (not yet used) |
| `ref_text` | string | ❌ | Reserved for future voice cloning (not yet used) |

**Response:** `audio/wav` binary stream (24,000 Hz sample rate)

**Error responses:**
- `503` — Model not loaded (startup failure)
- `500` — Inference error

---

### How Voice Seeding Works

```python
# From main.py
voice_str = req.voice if req.voice else "default_voice"
seed = hash(voice_str) % (2**32)
torch.manual_seed(seed)
spk = chat.sample_random_speaker()
```

The `voice` string is **hashed to a deterministic seed** which is then used to sample a speaker embedding from ChatTTS. This means the same `voice` string always produces the same speaker character, giving consistent narration across sessions without storing speaker embeddings.

### Concurrency Control

```python
semaphore = asyncio.Semaphore(1)

async with semaphore:
    wavs = chat.infer([req.text], params_infer_code=params_infer_code)
```

A **global asyncio semaphore** (`Semaphore(1)`) serializes inference calls. ChatTTS is GPU-bound and not safe to run concurrently. The Go worker pool naturally throttles requests since it polls the queue every 2 seconds per worker.

### Startup Behaviour

ChatTTS loads its model weights on startup (`@app.on_event("startup")`). If loading fails, the `/v1/audio/speech` endpoint returns `503` and the health check will report `model_ready: false`. The Go backend's `FailoverProvider` will skip to the next provider in the chain (`mock`) on `503`.

---

### Dependencies

```
fastapi==0.110.0
uvicorn==0.27.1
pydantic==2.6.4
ChatTTS          # Neural TTS model
torchaudio       # Audio utilities
torch            # PyTorch (GPU/CPU)
soundfile        # WAV encoding
```

> **Note:** `torch` and `torchaudio` should be installed with the correct CUDA variant for your hardware. The `compile=False` flag in `chat.load()` avoids `torch.compile` issues on environments without a properly configured CUDA toolchain.

---

## 2. Groq AI Agent (`backend/scripts/groq_agent.py`)

### What it does

The Groq agent is a **stateless CLI subprocess** that receives a JSON payload on `stdin`, calls the Groq LLM API (`llama-3.1-8b-instant`), and writes a structured JSON result to `stdout`. It is invoked by `AIAgentService.runGroqAgent()` in the Go backend.

> **Current provider:** Groq (`llama-3.1-8b-instant`). For the full list of supported providers and the multi-provider routing plan, see [`llmops-pipeline.md`](./llmops-pipeline.md#llm-provider-catalogue).

### Invocation Pattern

```go
// From backend/internal/usecase/ai_agent.go
cmd := exec.CommandContext(ctx, "python", "scripts/groq_agent.py")
cmd.Env = append(os.Environ(), "GROQ_KEY="+os.Getenv("GROQ_KEY"))
inputBytes, _ := json.Marshal(payload)
cmd.Stdin = bytes.NewReader(inputBytes)
output, err := cmd.Output()
```

The Go backend:
1. Marshals a JSON payload with `action` and content fields
2. Pipes it to the Python process's `stdin`
3. Reads `stdout` as the JSON response
4. The subprocess exits when done

### Supported Actions

The `action` field in the input JSON determines the agent's behaviour:

| Action | Input Fields | Output Shape | Description |
|---|---|---|---|
| `insights` | `title`, `text` | `{ "summary": "..." }` | Generate a 2–3 paragraph document summary |
| `insights_research` | `title`, `summary` | `{ "text": "..." }` | Research context based on the summary |
| `explain` | `text` | `{ "text": "..." }` | Simplify a passage for a general audience |
| `ask` | `text` (context), `question` | `{ "answer": "...", "confidence": "...", "references": [...] }` | Answer a question grounded in document context |
| `summary` | `title`, `text`, `summary_type` | varies by type (see below) | Structured document summarization |
| `study` | `title`, `text`, `content_type` | `{ "items": [...] }` | Generate study materials |

#### Summary Types (`action: summary`)

| `summary_type` | Output Shape |
|---|---|
| `full` | `{ "summary": "...", "word_count_estimate": N }` |
| `key_points` | `{ "key_points": [...], "themes": [...], "reading_time_minutes": N }` |
| `chapter` | `{ "sections": [{ "title": "...", "summary": "..." }] }` |

#### Study Content Types (`action: study`)

| `content_type` | Output Shape |
|---|---|
| `flashcards` | `{ "items": [{ "front": "...", "back": "...", "category": "..." }] }` |
| `mcq` | `{ "items": [{ "question": "...", "options": [...], "answer": "A", "explanation": "..." }] }` |
| `interview` | `{ "items": [{ "question": "...", "difficulty": "easy|medium|hard", "sample_answer": "..." }] }` |

---

### Model Configuration

```python
client.chat.completions.create(
    model="llama-3.1-8b-instant",
    temperature=1,
    max_completion_tokens=1024,
    top_p=1,
    stream=True,
)
```

Uses Groq's **streaming API** and collects the full response before writing it to stdout. `max_completion_tokens=1024` limits cost and latency.

### JSON Sanitisation

The agent handles LLM markdown fencing automatically:

```python
if clean_text.startswith("```json"):
    clean_text = clean_text[7:]
elif clean_text.startswith("```"):
    clean_text = clean_text[3:]
if clean_text.endswith("```"):
    clean_text = clean_text[:-3]
```

If JSON parsing still fails, it falls back to wrapping the raw text in `{ "text": "..." }` or `{ "summary": "...", "raw": true }`.

### Environment Variable

```bash
GROQ_KEY=gsk_...   # Required. Passed by Go backend via cmd.Env
```

If `GROQ_KEY` is not set, the script exits with `{"error": "GROQ_KEY environment variable not set"}`.

---

## End-to-End Integration with the Go Backend

### Document Upload → TTS Audio Pipeline

```
Mobile App
  │
  ▼ POST /documents/upload (multipart)
Go Backend (document_routes.go)
  │  1. Upload file to Supabase/R2 Storage
  │  2. Insert documents row (status=processing)
  │  3. go processor.ProcessDocument()  ← goroutine
  │
  ▼ DocumentProcessor.ProcessDocument()
     │  1. ParsePDFStructure() → chapters[]
     │  2. Insert narration row (status=QUEUED)
     │  3. enqueueParsedChapters()
     │     ├─ Insert audio_chunks rows (status=pending)
     │     └─ queue.EnqueueWithPriority()
     │        ├─ priority=50 for first 5 chapters (warm cache)
     │        └─ priority=10 for remaining chapters (background)
     │  4. go AIAgentService.GenerateDocumentInsights()  ← goroutine
     │
     ▼ voice_generation_queue (PostgreSQL table)

VoiceWorker (polls every 2s)
  │  1. Dequeue highest-priority job
  │  2. Resolve voice pack → voice provider
  │  3. Check user settings (premium/standard, BYOK)
  │  4. Deduct credits
  │  5. FailoverProvider.GenerateAudio()
  │     ├─ Premium: ElevenLabs → OpenAI → mock
  │     └─ Standard: f5 (→ tts_engine Python) → mock
  │  6. Upload .opus to storage
  │  7. UPDATE audio_chunks SET status='ready', audio_url=...
  │  8. INSERT timing_extraction_queue row
  │
  ▼ audio_chunks.status = 'ready'

Mobile App
  GET /narrations/continue/:document_id
  → NarrationService.GetAudioManifest()
     └─ Returns JSON manifest of all chunks with audio_url
```

### AI Insights Pipeline

```
DocumentProcessor.ProcessDocument()
  │  (goroutine, runs after document is queued)
  ▼
AIAgentService.GenerateDocumentInsights(docID)
  │  1. Fetch first 50 sentences from document_sentences
  │  2. runGroqAgent({ action:"insights", title, text })
  │     └─ python scripts/groq_agent.py → Groq LLM → summary
  │  3. runGroqAgent({ action:"insights_research", title, summary })
  │     └─ python scripts/groq_agent.py → Groq LLM → research context
  │  4. INSERT/UPDATE document_insights row
  │
  ▼ document_insights.global_summary, research_brief populated

Mobile App
  GET /documents/:id
  → Returns insights { global_summary, research_brief, chapter_summaries }
```

### On-Demand AI Features

```
Mobile App
  POST /ai/summary   { document_id, type }
  POST /ai/study     { document_id, type }
  POST /ai/ask       { document_id, question }
  POST /documents/:id/explain  { text }
          │
          ▼
    EntitlementService.CheckAIRequest()  ← plan gating
          │
          ▼
    AIAgentService.*  →  runGroqAgent()  →  Python subprocess
          │
          ▼
    EntitlementService.LogAIRequest()
          │
          ▼
    JSON response (or SSE stream for /ai/ask)
```

---

## TTS Provider Chain

The Go backend abstracts TTS synthesis behind a `VoiceProvider` interface with a pluggable `FailoverProvider`:

```
Premium users:   ElevenLabs → OpenAI TTS → mock
Standard users:  f5 (local Python TTS engine) → mock
```

The `f5` provider name maps to the **Python TTS engine** running at `http://localhost:8000`. The Go `f5.go` provider calls `POST /v1/audio/speech` and returns the WAV bytes for upstream storage upload.

---

## Configuration

### Environment Variables

| Variable | Service | Required | Description |
|---|---|---|---|
| `GROQ_KEY` | Go + Python (groq_agent.py) | For AI features | Groq API key — free tier, no CC needed (`gsk_...`) |
| `OPENAI_API_KEY` | Go (ai_agent.go) | Premium AI | OpenAI key for paid-tier AI actions |
| `CEREBRAS_API_KEY` | LLM worker (planned) | For AI features | Cerebras free tier — 1M tokens/day |
| `GEMINI_API_KEY` | LLM worker (planned) | For AI features | Google AI Studio key — free 15 RPM tier |
| `DEEPSEEK_API_KEY` | LLM worker (planned) | For paid AI | DeepSeek — cheapest paid option ($0.14/1M) |
| `ELEVENLABS_API_KEY` | Go (worker.go) | For premium TTS | ElevenLabs platform key |

The TTS engine has **no environment variables** — all configuration is hardcoded defaults (port 8000, model=ChatTTS).

---

## LLM Provider Reference

All providers listed below have been evaluated for integration with Raweego's AI pipeline. See [`llmops-pipeline.md`](./llmops-pipeline.md) for the full routing strategy and cost model.

### Free Tier Providers (No Credit Card Required)

| Provider | Signup URL | Free Limits | Compatible SDK |
|---|---|---|---|
| **Groq** ✅ current | [console.groq.com](https://console.groq.com) | 30 RPM · 30k TPM · 14,400 RPD | `groq-python` or OpenAI SDK with `base_url` |
| **Cerebras** | [cloud.cerebras.ai](https://cloud.cerebras.ai) | 30 RPM · 1M tokens/day | OpenAI SDK (`base_url=https://api.cerebras.ai/v1`) |
| **Google Gemini Flash** | [aistudio.google.com](https://aistudio.google.com) | 15 RPM · 1M TPM · 1,500 RPD | `google-generativeai` or OpenAI-compat endpoint |
| **Cloudflare Workers AI** | [dash.cloudflare.com](https://dash.cloudflare.com) | 10,000 Neurons/day | REST API — not OpenAI-compatible |
| **OpenRouter (free models)** | [openrouter.ai](https://openrouter.ai) | ~20 RPM · 200 RPD per model | OpenAI SDK (`base_url=https://openrouter.ai/api/v1`) |

### Free Trial / Signup-Credit Providers

| Provider | Signup URL | Free Grant | Expiry |
|---|---|---|---|
| **DeepSeek** | [platform.deepseek.com](https://platform.deepseek.com) | 5M tokens | 30 days |
| **Mistral AI** | [console.mistral.ai](https://console.mistral.ai) | Experiment tier (throttled free) | Perpetual |
| **Hugging Face** | [huggingface.co](https://huggingface.co) | Free credits on Inference API | Account lifetime |

### Paid Providers (Premium Users)

| Provider | Model | Our cost/1M in | Our cost/1M out | User price (×2.5) |
|---|---|---|---|---|
| **OpenAI** ✅ current | `gpt-4o-mini` | $0.15 | $0.60 | $0.38 / $1.50 |
| **OpenAI** | `gpt-4.1-nano` | $0.10 | $0.40 | $0.25 / $1.00 |
| **DeepSeek** | `deepseek-v4-flash` | $0.14 | $0.28 | $0.35 / $0.70 |
| **Groq (paid)** | `llama-3.3-70b-versatile` | $0.59 | $0.79 | $1.48 / $1.98 |
| **Gemini Flash (paid)** | `gemini-2.5-flash` | $0.50 | $3.00 | $1.25 / $7.50 |

> **Pricing rule:** All AI actions are charged to users at **our actual LLM cost × 2.5**. Free plan users draw from a monthly credit allowance. On the free-tier providers (Groq, Cerebras, Gemini Flash), our cash cost is $0 — we still deduct user credits to prevent abuse.

---

## Known Limitations & TODOs

> These are documented directly in the source code:

1. **`voice_routes.go`** — `ProcessNextChunk` is a mock stub. Real chunk enqueueing via `narrationSvc.EnqueueChunkJobs()` is commented out in `narration_routes.go` (line 170–171).
2. **`ref_audio` / `ref_text`** — Fields exist in the TTS request model but are not implemented. Intended for future voice cloning support.
3. **Timing extraction** — The `timing_extraction_queue` is populated by `worker.go`, but the `TimingWorker` (`timing_worker.go`) pipeline that processes it is separate and may not be fully wired.
4. **Audio duration estimate** — Currently mocked as `len(text_bytes) * 50ms` in `worker.go`. Real duration comes from the WAV file after generation.
5. **Streaming for `/ai/ask`** — Simulated word-by-word SSE delay (`20ms/word`). Real token streaming from Groq/OpenAI is not yet wired through the Python subprocess.
6. **Chapter summaries** — `chapter_summaries` field in `document_insights` is inserted as `'[]'` and never populated by the current Groq pipeline.
