# Cognitive Architecture
> Navigation: [Project README](../README.md) | [Docs Home](README.md)

> Back to [README](../README.md) | See also: [Swarm Operations](SWARM_OPERATIONS.md) | [API Reference](API_REFERENCE.md) | [Agent Source Instantiation Template](architecture/AGENT_SOURCE_INSTANTIATION_TEMPLATE_V7.md)

## TOC

- [Provider Registry](#provider-registry)
- [Provider Auth Contract](#provider-auth-contract)
- [Profile Routing](#profile-routing)
- [AI Engines UI](#ai-engines-ui)
- [Live Health Probing](#live-health-probing)
- [Configuration File](#configuration-file)
- [Local Model Switching](#local-model-switching)
- [Embedding](#embedding)
- [Hardware Grading](#hardware-grading)

Mycelis supports **multiple self-hosted and commercial inference engines** — configure any combination of local (`Ollama`, `vLLM`, `LM Studio`) and commercial/OpenAI-compatible providers (`OpenAI`, `Anthropic Claude`, `Google Gemini`, `OpenRouter`, `Groq Cloud`, `DeepSeek`, `Mistral AI`, `xAI Grok`) via `cognitive.yaml` or the AI Engines settings surface.

## Provider Registry

| Provider ID | Type | Default Endpoint | Description |
| :--- | :--- | :--- | :--- |
| `ollama` | `ollama` (native `/api/chat`) | `http://127.0.0.1:11434` | Ollama — default local model runner (`gpt-oss:20b` with `low`/`medium`/`high` effort, Harmony tools, pinned `keep_alive: -1`) |
| `vllm` | `openai_compatible` | `http://127.0.0.1:8000/v1` | vLLM inference server — high throughput, GPU-optimized |
| `lmstudio` | `openai_compatible` | `http://127.0.0.1:1234/v1` | LM Studio — GUI-based local inference |
| `production_gpt4` | `openai` | `https://api.openai.com/v1` | OpenAI (`gpt-4o`, requires `OPENAI_API_KEY`) |
| `production_claude` | `anthropic` | `https://api.anthropic.com/v1/messages` | Anthropic Claude (requires `ANTHROPIC_API_KEY`) |
| `production_gemini` | `google` | `https://generativelanguage.googleapis.com/v1beta/models` | Google Gemini (requires `GEMINI_API_KEY`) |
| `openrouter` | `openai_compatible` | `https://openrouter.ai/api/v1` | OpenRouter gateway (requires `OPENROUTER_API_KEY`) |
| `groq` | `openai_compatible` | `https://api.groq.com/openai/v1` | Groq Cloud inference (requires `GROQ_API_KEY`) |
| `deepseek` | `openai_compatible` | `https://api.deepseek.com/v1` | DeepSeek API (requires `DEEPSEEK_API_KEY`) |

Web Agentry UI presets (`/settings` → **AI Engines**) ship **8 hosted presets** (`OpenAI`, `Anthropic Claude`, `Google Gemini`, `OpenRouter`, `Groq Cloud`, `DeepSeek`, `Mistral AI`, `xAI Grok`) alongside local `Ollama`, `vLLM`, and `LM Studio` presets. All `openai_compatible` providers can point to **any host on the network** — they are not restricted to localhost. Configure endpoints via `/settings` → **AI Engines** (Advanced mode) or edit `core/config/cognitive.yaml` directly.

Startup behavior:
- Mycelis only performs startup connectivity calibration against default `ollama` plus providers explicitly routed by active profiles.
- Declared-but-unrouted backends are not startup-probed unless you route profiles to them.

## Provider Auth Contract

Current supported auth patterns:

| Provider | Runtime type | Auth used by Mycelis | Notes |
| :--- | :--- | :--- | :--- |
| Ollama | `openai_compatible` | Bearer-style client key is sent, but Ollama ignores the placeholder value | Default local engine, `/v1` endpoint on `11434` |
| vLLM | `openai_compatible` | Bearer-style client key is sent; vLLM can enforce it when started with `--api-key` | Optional local engine, `/v1` endpoint on `8000` |
| LM Studio | `openai_compatible` | Bearer-style client key is sent; LM Studio compatibility mode may ignore it | Optional local engine, `/v1` endpoint on `1234` |
| OpenAI | `openai` | `Authorization: Bearer $OPENAI_API_KEY` | Remote hosted provider |
| Anthropic | `anthropic` | `x-api-key: $ANTHROPIC_API_KEY` plus `anthropic-version` | Remote hosted provider |
| Google Gemini | `google` | `x-goog-api-key: $GEMINI_API_KEY` | Remote hosted provider |
| OpenRouter / Groq / DeepSeek / Mistral AI / xAI Grok | `openai_compatible` | `Authorization: Bearer $<PROVIDER>_API_KEY` | Remote hosted OpenAI-compatible presets |

Secret-handling rules:
- prefer `api_key_env` for hosted providers so secrets stay in env or deployment secret stores
- local engines can use `api_key` directly when a local compatibility server expects a simple static token
- provider reads and browser inventory views never return stored secrets
- View config team documents show provider and model ids only, never provider blocks; any literal key elsewhere is redacted (see [API Reference: View Config](API_REFERENCE.md#view-config))

Official provider references:
- OpenAI API auth: <https://platform.openai.com/docs/api-reference/authentication>
- Anthropic Messages API: <https://docs.anthropic.com/en/api/messages-examples>
- Google Gemini API: <https://ai.google.dev/api/generate-content>
- Ollama OpenAI compatibility: <https://docs.ollama.com/api/openai-compatibility>
- vLLM OpenAI-compatible server: <https://docs.vllm.ai/en/latest/serving/openai_compatible_server.html>

## Profile Routing

Profiles map agent roles to providers. Each profile routes to a provider ID:

```yaml
profiles:
  admin: "ollama"       # Could be "vllm", "lmstudio", "production_gpt4", "openrouter", etc.
  architect: "ollama"
  coder: "vllm"
  creative: "ollama"
  sentry: "ollama"
  chat: "ollama"
  embed: "ollama"
  overseer: "ollama"
```

- **Default Model:** `gpt-oss:20b` via Ollama native `/api/chat` (`OLLAMA_FLASH_ATTENTION=1`, `OLLAMA_KV_CACHE_TYPE=q8_0`, `OLLAMA_CONTEXT_LENGTH=16384`, `OLLAMA_NUM_PARALLEL=2`, `keep_alive: -1`; string reasoning effort `low`/`medium` for routine routing and `high` for complex planning).
- **Streaming & Outbound Disclosure Guard (`v1.3.0`):** `Router.InferStreamWithContract` and `POST /api/v1/chat/stream` stream incremental tokens and mid-stream tool calls while enforcing fail-closed server-derived `OutboundDisclosurePolicy` (`disclosure_guard.go`, `cognitive_infer.go`)—preventing silent local-to-remote failover or private context egress.
- **Agent Overrides:** Each agent can specify a custom `model` field to override the profile default.

## AI Engines UI

Navigate to `/settings` → **AI Engines** (Advanced mode):

- Click a **profile** to change which provider it routes to
- Click a **provider** to configure endpoint, model ID, and API keys
- Changes persist to `cognitive.yaml` via `PUT /api/v1/cognitive/profiles` and `PUT /api/v1/cognitive/providers/{id}`

AI Organizations also expose an operator-facing output-model routing layer from the organization workspace. That layer does not replace provider configuration; it selects which configured local models are used for delivery types such as general text, research and reasoning, code generation, and vision analysis.

Current self-hosted starting points surfaced in product:
- `Qwen3 8B`
- `Llama 3.1 8B`

## Live Health Probing

`GET /api/v1/cognitive/status` returns real-time health for all providers:

- **Text engines** (vLLM, Ollama, LM Studio): probed via `LLMProvider.Probe()` — checks endpoint reachability
- **Media engines**: local/self-hosted endpoints are probed via HTTP GET to the configured endpoint and returned with typed provider metadata (`provider_id`, `type`, `location`, `data_boundary`, `usage_policy`, `enabled`) so local/self-hosted and hosted providers stay explicit in status output
- Hosted media providers report `configured` once endpoint/model/credentials posture is expressible; live upstream errors are handled during generation so APIs without a local-style `/health` endpoint are not mislabeled as offline
- Status: `online` / `offline` / `configured` / `disabled` / `error`

Frontend cognitive-status surfaces can poll this endpoint on a short interval to keep operator-visible engine health current.

## Configuration File

`core/config/cognitive.yaml`:

```yaml
providers:
  vllm:
    type: "openai_compatible"
    endpoint: "http://127.0.0.1:8000/v1"
    model_id: "qwen2.5-coder"
    api_key: "mycelis-local"
    enabled: false

  ollama:
    type: "openai_compatible"
    endpoint: "http://127.0.0.1:11434/v1"
    model_id: "qwen2.5-coder:7b-instruct"
    api_key: "ollama"
    enabled: true

  lmstudio:
    type: "openai_compatible"
    endpoint: "http://127.0.0.1:1234/v1"
    model_id: "default"
    api_key: "lm-studio"
    enabled: false

  production_gpt4:
    type: "openai"
    endpoint: "https://api.openai.com/v1"
    model_id: "gpt-4o"
    api_key_env: "OPENAI_API_KEY"

  openrouter:
    type: "openai_compatible"
    endpoint: "https://openrouter.ai/api/v1"
    model_id: "anthropic/claude-3.7-sonnet"
    api_key_env: "OPENROUTER_API_KEY"

  groq:
    type: "openai_compatible"
    endpoint: "https://api.groq.com/openai/v1"
    model_id: "llama-3.3-70b-versatile"
    api_key_env: "GROQ_API_KEY"

  deepseek:
    type: "openai_compatible"
    endpoint: "https://api.deepseek.com/v1"
    model_id: "deepseek-chat"
    api_key_env: "DEEPSEEK_API_KEY"

profiles:
  sentry: "ollama"
  architect: "ollama"
  creative: "ollama"
  coder: "ollama"
  chat: "ollama"
  admin: "ollama"
  embed: "ollama"
  overseer: "ollama"

media:
  provider:
    provider_id: "media-local"
    type: "openai_compatible"
    location: "local"
    data_boundary: "local_only"
    usage_policy: "local_first"
    api_key_env: ""
    enabled: true
  endpoint: "http://127.0.0.1:8001/v1"
  model_id: "stable-diffusion-xl"
```

The media block keeps a legacy `endpoint` and `model_id` surface for compatibility, but the typed `media.provider` record is the preferred contract when you want local-hosted or hosted media behavior to be explicit.

## Local Model Switching

Default local posture:
- `ollama` is the default shipped provider and profile target
- `vllm` and `lmstudio` stay available but disabled until you opt in

To switch from Ollama to another local engine:
1. start the target engine
2. enable its provider entry in `core/config/cognitive.yaml` or `/settings` -> **AI Engines**
3. confirm the endpoint matches the real server:
   - `ollama` -> `http://127.0.0.1:11434/v1`
   - `vllm` -> `http://127.0.0.1:8000/v1`
   - `lmstudio` -> `http://127.0.0.1:1234/v1`
4. set `model_id` to the served model name
5. re-route the desired profiles from `ollama` to the new provider

For optional repo-local vLLM:
1. `uv run inv install --optional-engines`
2. `uv run inv cognitive.install`
3. `uv run inv cognitive.llm`
4. switch one or more profiles in `cognitive.yaml` from `ollama` to `vllm`

Host support note:
- repo-local `cognitive.*` helpers are intended for supported Linux GPU hosts
- in WSL2 Linux local execution (`~/Projects/mycelisai`), Stage 1 tests run natively in WSL while local inference can target either WSL-native Ollama/vLLM or Windows-hosted Ollama bridged via mirrored networking (`http://127.0.0.1:11434/v1`) or the configured host address in `.env` (`MYCELIS_COMPOSE_OLLAMA_HOST` / `MYCELIS_PROVIDER_OLLAMA_ENDPOINT`)
- on Windows, keep Ollama as the local default or point the `vllm` provider at a remote OpenAI-compatible vLLM server

For local model changes without touching YAML by hand, you can also use env overrides such as:

```bash
MYCELIS_PROVIDER_VLLM_MODEL_ID=Qwen/Qwen2.5-Coder-7B-Instruct-AWQ
MYCELIS_PROVIDER_VLLM_ENABLED=true
MYCELIS_PROFILE_CODER_PROVIDER=vllm
```

## Embedding

Mycelis uses `nomic-embed-text` (768 dimensions) for semantic vector operations:

- **Archivist auto-embed:** SitReps → `context_vectors` table (pgvector, cosine distance)
- **Memory tools:** `remember` writes scoped durable memory records and recall metadata, while semantic search surfaces candidate memories across Soma/team/governed lanes using scope-aware retrieval
- **Trusted recall boundary:** semantic relevance is not final authority by itself; governed doctrine and deterministic evidence outrank lower-order recalled memory when they conflict
- **Promotion boundary:** automatic planning continuity stays in temporary continuity channels; durable lessons and reflection should cross the `LearningCandidate` boundary before governed promotion into long-term recall
- **Fallback chain:** `Router.Embed()` tries each provider that implements `EmbedProvider`

## Hardware Grading

| Tier | RAM | Supported Models | Use Case |
| :--- | :--- | :--- | :--- |
| **Tier 1 (Min)** | 16 GB | 7B Models (Q4) | Basic Coding, CLI |
| **Tier 2 (Rec)** | 32 GB | 14B - 32B Models | Complex Architecture, Deep Reasoning |
| **Tier 3 (Ultra)** | 64 GB+ | 70B+ or Multi-Model | **Enterprise Core** (Current Dev Host) |

The system auto-detects resources but defaults to the 7B model for speed.
