# LLMOps Pipeline Design

> **Goal:** Automate Raweego's AI-driven business logic — document insights, study content, Q&A, and narration prep — through a structured, observable, retryable LLMOps pipeline.

---

## Current State vs Target State

### Current State (v1 — subprocess model)

```
Go Request → exec python groq_agent.py → stdout JSON → Go handler
```

**Problems:**
- No observability (no tracing, no latency metrics per action)
- No retry or dead-letter queue for failed LLM calls
- No prompt versioning — changing a prompt requires a code deploy
- No cost tracking per user / per document
- Blocking: Go handler waits synchronously for subprocess to complete
- No A/B testing capability across models or prompts

### Target State (LLMOps pipeline)

```
Go Request → LLM Job Queue → Python Worker → Groq/OpenAI → DB
                                          ↓
                              Observability (traces, cost, latency)
                                          ↓
                              Prompt Registry (versioned, hot-swappable)
```

---

## Architecture

### Components

```
┌─────────────────────────────────────────────────────────────┐
│                        Go Backend                           │
│                                                             │
│  HTTP Handler → EntitlementCheck → Enqueue LLM Job          │
│                                        │                   │
│                     ┌──────────────────┘                   │
│                     ▼                                       │
│          llm_jobs (PostgreSQL table)                        │
└─────────────────────────────────────────────────────────────┘
                       │
                       │ poll every 1s
                       ▼
┌─────────────────────────────────────────────────────────────┐
│                   Python LLM Worker                         │
│                                                             │
│   ┌──────────────┐   ┌───────────────┐   ┌──────────────┐  │
│   │ Prompt       │   │ Model Router  │   │ Observability│  │
│   │ Registry     │──▶│ (Groq/OpenAI) │──▶│ Logger       │  │
│   └──────────────┘   └───────────────┘   └──────────────┘  │
│          │                   │                   │          │
│          ▼                   ▼                   ▼          │
│   prompts/v*.yaml    groq / openai SDK    llm_traces table  │
└─────────────────────────────────────────────────────────────┘
                       │
                       ▼
              llm_results (PostgreSQL)
                       │
                       ▼
           document_insights / study_content / etc.
```

---

## Database Schema

```sql
-- LLM job queue
CREATE TABLE llm_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    action          TEXT NOT NULL,         -- 'insights', 'ask', 'summary', 'study', 'explain'
    document_id     UUID REFERENCES documents(id) ON DELETE CASCADE,
    user_id         UUID REFERENCES users(id),
    payload         JSONB NOT NULL,        -- { title, text, question, summary_type, ... }
    priority        INT DEFAULT 10,        -- 50=user-facing, 10=background
    status          TEXT DEFAULT 'queued', -- queued | processing | done | failed | dead
    attempts        INT DEFAULT 0,
    max_attempts    INT DEFAULT 3,
    result          JSONB,
    error_message   TEXT,
    prompt_version  TEXT,                  -- e.g. "insights_v2"
    model_used      TEXT,
    input_tokens    INT,
    output_tokens   INT,
    cost_usd        NUMERIC(10,6),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ
);

CREATE INDEX idx_llm_jobs_status_priority ON llm_jobs (status, priority DESC, created_at ASC);

-- Observability traces
CREATE TABLE llm_traces (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id          UUID REFERENCES llm_jobs(id),
    prompt_version  TEXT,
    model           TEXT,
    latency_ms      INT,
    input_tokens    INT,
    output_tokens   INT,
    cost_usd        NUMERIC(10,6),
    success         BOOLEAN,
    error           TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
```

---

## Python Worker Service (`backend/llm_worker/`)

### Structure

```
backend/llm_worker/
├── main.py              # Worker entrypoint — polls llm_jobs
├── router.py            # Routes action → prompt template → model call
├── prompts/
│   ├── insights_v1.yaml
│   ├── insights_v2.yaml
│   ├── ask_v1.yaml
│   ├── summary_v1.yaml
│   ├── study_v1.yaml
│   └── explain_v1.yaml
├── models/
│   ├── groq_client.py   # Groq SDK wrapper with retry + cost tracking
│   └── openai_client.py # OpenAI SDK wrapper
├── db.py                # PostgreSQL connection + job queue operations
├── tracer.py            # Writes llm_traces rows
├── requirements.txt
└── Dockerfile
```

### `main.py` — Worker Loop

```python
import time
import db
import router
import tracer

def process_job(job: dict):
    db.mark_processing(job["id"])
    try:
        result, trace_meta = router.run(job)
        db.mark_done(job["id"], result)
        tracer.record(job["id"], trace_meta)
    except Exception as e:
        db.mark_failed(job["id"], str(e), job["attempts"])
        tracer.record_error(job["id"], str(e))

def main():
    print("LLM Worker starting...")
    while True:
        job = db.dequeue_next()
        if job:
            process_job(job)
        else:
            time.sleep(1)

if __name__ == "__main__":
    main()
```

### `router.py` — Action Dispatcher

```python
import yaml, os, json
from models.groq_client import GroqClient
from models.openai_client import OpenAIClient

PROMPTS_DIR = os.path.join(os.path.dirname(__file__), "prompts")

def load_prompt(action: str, version: str = "v1") -> dict:
    path = os.path.join(PROMPTS_DIR, f"{action}_{version}.yaml")
    with open(path) as f:
        return yaml.safe_load(f)

def run(job: dict) -> tuple[dict, dict]:
    action = job["action"]
    payload = job["payload"]
    version = job.get("prompt_version") or "v1"

    prompt_spec = load_prompt(action, version)
    system_prompt = prompt_spec["system"]
    user_prompt = prompt_spec["user_template"].format(**payload)

    # Model routing:
    #   user-facing (priority>=50) → fastest free provider (Groq or Cerebras)
    #   background  (priority< 50) → cheapest free provider (DeepSeek or Gemini Flash)
    #   premium action             → paid provider (OpenAI GPT-4o-mini)
    provider_name, model = resolve_provider(job)

    client = GroqClient()
    result, meta = client.complete(
        system=system_prompt,
        user=user_prompt,
        model=model,
        max_tokens=prompt_spec.get("max_tokens", 1024),
    )

    parsed = parse_result(action, result)
    return parsed, meta

def parse_result(action: str, raw: str) -> dict:
    # Strip markdown fences
    text = raw.strip()
    for fence in ["```json", "```"]:
        if text.startswith(fence): text = text[len(fence):]
    if text.endswith("```"): text = text[:-3]
    text = text.strip()

    try:
        return json.loads(text)
    except json.JSONDecodeError:
        return {"text": raw, "raw": True}
```

### Prompt File Example (`prompts/insights_v1.yaml`)

```yaml
version: v1
action: insights
max_tokens: 1024
system: |
  You are a highly analytical document summarization agent.
  Always return valid JSON.
user_template: |
  Summarize the following document titled '{title}' in 2-3 paragraphs.
  Highlight the core thesis and key takeaways.

  Text:
  {text}

  Return ONLY valid JSON:
  {{"summary": "...", "word_count_estimate": 5000}}
```

Prompts are **versioned files**. Switching from `v1` to `v2` requires no code change — just set `prompt_version='insights_v2'` when enqueuing the job.

---

## Go Backend Integration

### Enqueuing a Job (replaces `runGroqAgent` subprocess call)

```go
// In AIAgentService (usecase/ai_agent.go)
func (s *AIAgentService) EnqueueInsights(ctx context.Context, documentID uuid.UUID, title, sampleText string) error {
    payload := map[string]interface{}{
        "title": title,
        "text":  sampleText,
    }
    payloadJSON, _ := json.Marshal(payload)

    _, err := s.db.ExecContext(ctx, `
        INSERT INTO llm_jobs (action, document_id, user_id, payload, priority, prompt_version)
        VALUES ($1, $2, $3, $4, $5, $6)
    `, "insights", documentID, nil, payloadJSON, 10, "v1")
    return err
}
```

### Polling for Results (for user-facing requests)

For synchronous user-facing requests (e.g. `POST /ai/summary`), the Go handler:
1. Enqueues a high-priority (`priority=50`) job
2. Returns a `job_id` to the client
3. Client polls `GET /ai/jobs/:job_id` until `status=done`

```go
// GET /ai/jobs/:id — New route to add
router.GET("/ai/jobs/:id", func(c *gin.Context) {
    var job struct {
        Status  string          `json:"status"`
        Result  json.RawMessage `json:"result"`
        Error   *string         `json:"error,omitempty"`
    }
    err := db.QueryRowContext(ctx,
        `SELECT status, result, error_message FROM llm_jobs WHERE id=$1 AND user_id=$2`,
        jobID, userID,
    ).Scan(&job.Status, &job.Result, &job.Error)
    // ...
    response.Success(c, job)
})
```

---

## Prompt Versioning Strategy

| Version bump | When | Process |
|---|---|---|
| **Minor** (`v1.1`) | Prompt wording tweaks | Edit YAML file, no code change |
| **Major** (`v2`) | Structural output change | New YAML file + migration script for old results |

All jobs store `prompt_version` so you can trace output quality back to the exact prompt that generated it.

---

## Observability

### Metrics to track (via `llm_traces`)

| Metric | Query |
|---|---|
| P50/P95 latency per action | `SELECT percentile_cont(0.95) WITHIN GROUP (ORDER BY latency_ms) FROM llm_traces WHERE action='ask'` |
| Cost per user | `SELECT user_id, SUM(cost_usd) FROM llm_jobs GROUP BY user_id` |
| Failure rate | `SELECT action, COUNT(*) FILTER (WHERE NOT success) / COUNT(*)::float FROM llm_traces GROUP BY action` |
| Prompt version quality | Compare `success` rate across `prompt_version` |

### Cost Estimation (Groq `llama-3.1-8b-instant` — current default)

| Action | Avg input tokens | Avg output tokens | Our cost/call | User charge (×2.5) |
|---|---|---|---|---|
| `insights` | ~2,000 | ~400 | ~$0.00013 | ~$0.00033 |
| `ask` | ~1,500 | ~300 | ~$0.000095 | ~$0.00024 |
| `summary/key_points` | ~3,000 | ~200 | ~$0.00017 | ~$0.00043 |
| `study/flashcards` | ~2,500 | ~800 | ~$0.00023 | ~$0.00058 |

> User-facing AI requests are billed at **our LLM cost × 2.5**. This 2.5× multiplier covers infrastructure, queue overhead, and margin. Credits are deducted via `EntitlementService.LogAIRequest()` and tracked in `ai_usage_log`.

---

## LLM Provider Catalogue

All providers below expose an OpenAI-compatible API, so they are drop-in replacements in `router.py` by changing the `base_url` and `api_key`.

### Tier 1 — Fully Free (No Credit Card, Perpetual)

| Provider | Free Limits | Best Models | Latency | Notes |
|---|---|---|---|---|
| **Groq** ✅ (current) | 30 RPM · 30k TPM · 14,400 RPD | `llama-3.3-70b-versatile`, `llama-3.1-8b-instant` | ⚡ Ultra-fast (hardware accelerator) | No CC needed. Hit whichever limit first. |
| **Cerebras** | 30 RPM · 1M tokens/day | `llama-3.3-70b`, `llama-3.1-8b` | ⚡ 2,000–3,000 tok/s | Fastest open-source inference available. 65k ctx on free tier. |
| **Google Gemini Flash** | 15 RPM · 1M TPM · 1,500 RPD | `gemini-2.0-flash-lite`, `gemini-2.5-flash` | Fast | Do NOT enable billing — it removes the free tier on that project. |
| **Cloudflare Workers AI** | 10,000 Neurons/day | Llama 3.3, Mistral, Qwen | Medium | Runs on edge. 50+ open-source models. Best for background jobs. |
| **OpenRouter (free models)** | ~20 RPM · 200 RPD per model | `llama-3.3-70b:free`, `deepseek-v4-flash:free`, `qwen3:free` | Varies | 20–30 free models at any time. Availability fluctuates under load. |

### Tier 2 — Free Trial / Signup Credits

| Provider | Free Grant | Expiry | Best For |
|---|---|---|---|
| **DeepSeek** | 5M tokens on signup | 30 days | Cheapest paid rate after trial ($0.14/1M in) |
| **Mistral AI (La Plateforme)** | Experiment tier (free, throttled) | Perpetual | Mistral 7B, Mixtral 8×7B — 1 req/sec, may hit capacity errors |
| **Hugging Face Inference API** | Generous free credits | Account lifetime | Access to 100k+ open-source models via unified API |

### Tier 3 — Paid (Used for Premium Users)

| Provider | Model | Input $/1M | Output $/1M | User charge $/1M (×2.5) | Best For |
|---|---|---|---|---|---|
| **OpenAI** ✅ (current) | `gpt-4o-mini` | $0.15 | $0.60 | $0.375 / $1.50 | Best instruction-following, JSON reliability |
| **OpenAI** | `gpt-4.1-nano` | $0.10 | $0.40 | $0.25 / $1.00 | Cheap paid option, strong quality |
| **Groq (paid)** | `llama-3.3-70b-versatile` | $0.59 | $0.79 | $1.48 / $1.98 | Paid Groq — 10× rate limits vs free tier |
| **DeepSeek V4** | `deepseek-v4-flash` | $0.14 | $0.28 | $0.35 / $0.70 | Lowest cost paid option |
| **Google Gemini Flash** | `gemini-2.5-flash` | $0.50 | $3.00 | $1.25 / $7.50 | Long-context paid |

---

## Pricing Model

### Rule

```
User AI credit deducted = (actual LLM cost in USD) × 2.5
```

All AI actions are metered. Free plan users get a monthly token allowance (enforced by `EntitlementService.CheckAIRequest()`). Premium subscribers get a higher allowance and access to the paid provider chain.

### Provider Routing Strategy

```
Free plan user:
  Background jobs  → Cloudflare Workers AI  (free, no limits risk)
  User-facing jobs → Groq (fast) or Cerebras (fastest)
  Fallback chain   → Gemini Flash → OpenRouter free → mock

Premium plan user:
  User-facing jobs → OpenAI gpt-4o-mini (best quality)
  Background jobs  → DeepSeek V4 Flash (cheapest paid)
  Fallback chain   → Groq paid → Gemini Flash paid → mock
```

### Per-Action Cost Reference

All prices shown are **our infrastructure cost**. User-facing price is always ×2.5.

#### Free Tier — Groq `llama-3.1-8b-instant`

| Action | In tok | Out tok | Our cost | User cost |
|---|---|---|---|---|
| `insights` (background) | 2,000 | 400 | $0.00000 (free) | — |
| `explain` | 500 | 200 | $0.00000 (free) | — |
| `ask` | 1,500 | 300 | $0.00000 (free) | $0.000 |
| `summary/full` | 3,000 | 600 | $0.00000 (free) | — |
| `study/flashcards` | 2,500 | 800 | $0.00000 (free) | — |

> **Free tier:** We absorb the cost for Groq/Cerebras free-tier calls. User is still charged credits from their monthly allowance to prevent abuse — but our actual cash outflow is $0.

#### Paid Tier — OpenAI `gpt-4o-mini` (Premium users)

| Action | In tok | Out tok | Our cost | User cost |
|---|---|---|---|---|
| `insights` | 2,000 | 400 | $0.000540 | $0.00135 |
| `explain` | 500 | 200 | $0.000195 | $0.000488 |
| `ask` | 1,500 | 300 | $0.000405 | $0.00101 |
| `summary/full` | 3,000 | 600 | $0.000810 | $0.00203 |
| `study/flashcards` | 2,500 | 800 | $0.000855 | $0.00214 |

### Monthly Cost at Scale

| MAU | AI actions/user/month | Free tier usage | Paid tier usage | Monthly LLM cost | Revenue at ×2.5 |
|---|---|---|---|---|---|
| 1,000 | 20 | 18 (90%) | 2 (10%) | ~$1.08 | ~$2.70 |
| 10,000 | 20 | 16,000 free | 4,000 paid | ~$10.80 | ~$27.00 |
| 100,000 | 20 | mixed | mixed | ~$108 | ~$270 |

> At scale, free-tier providers (Groq, Cerebras, Gemini Flash) absorb the majority of the AI load at $0 cost to us. Rate limits are the constraint — the provider routing strategy is designed to spread load across multiple free pools.

### Rate Limit Budget

With all free providers combined (Groq + Cerebras + Gemini Flash + Cloudflare):

| Pool | Daily tokens | Suitable for |
|---|---|---|
| Groq | ~432M (30k TPM × 1440) | Fast user-facing requests |
| Cerebras | ~1,000M (1M/day quota) | High-volume background |
| Gemini Flash | Effectively unlimited TPM | Long-context background |
| Cloudflare | 10k Neurons/day | Edge fallback |

**Effective free daily capacity:** ~1.4B tokens — sufficient for ~70,000 AI actions/day before hitting any paid tier.

---

## Rollout Plan

### Phase 1 — Schema & Worker (Week 1)
- [ ] Create `llm_jobs` and `llm_traces` tables (migration)
- [ ] Build `backend/llm_worker/` service (main.py, router.py, db.py)
- [ ] Migrate all `runGroqAgent()` calls in `ai_agent.go` to `EnqueueLLMJob()`
- [ ] Add `GET /ai/jobs/:id` polling route

### Phase 2 — Multi-Provider Router (Week 2)
- [ ] Extract all prompts from `groq_agent.py` into versioned YAML files
- [ ] Implement `resolve_provider()` — routes by plan, priority, and provider health
- [ ] Add Cerebras client (`base_url=https://api.cerebras.ai/v1`, OpenAI-compatible)
- [ ] Add Gemini Flash client (via OpenAI-compatible endpoint)
- [ ] Add Cloudflare Workers AI client as background fallback
- [ ] Add DeepSeek client for cheapest paid routing

### Phase 3 — Observability & Billing (Week 3)
- [ ] Implement `tracer.py` writing to `llm_traces`
- [ ] Compute `cost_usd` from token counts × provider rate table
- [ ] Deduct user credits at ×2.5 via `EntitlementService.LogAIRequest()`
- [ ] Build internal `/admin/llm/metrics` endpoint on Go side

### Phase 4 — Async UX (Week 4)
- [ ] Update mobile `POST /ai/summary` flow to use job polling
- [ ] Add skeleton/progress UI states for AI feature screens
- [ ] Implement SSE for real-time job status updates (optional)

---

## Open Questions

1. **Where does the Python worker run?** Same machine as Go backend (Docker Compose sidecar), or separate service? If separate, the DB connection string and file path for PDF sentences must be shared.
2. **Should `GenerateDocumentInsights` still be a background goroutine in Go, or should it be a high-priority LLM job?** Recommend: keep it as a queued LLM job with `priority=10` to keep Go backend stateless.
3. **Gemini Flash data privacy:** Free-tier Gemini may use input data for model training. For user documents, this is a GDPR/privacy concern. Use paid Gemini or a non-Google provider for EU users.
4. **Cerebras context limit:** Free tier caps context at 65k tokens. Documents longer than ~50k words need chunking or a paid context window.
5. **OpenRouter stability:** Free models on OpenRouter can go offline under load. Should only be used as a 3rd-fallback, never primary.
6. **Sentence context window:** Currently capped at 50–100 sentences for context. Should pgvector embeddings be added for semantic retrieval on the `/ai/ask` action to improve answer quality without increasing token spend?
