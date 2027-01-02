# V8.3 Wave 4 Contract: Dual-Protocol Edge (A2A v1.0 Gateway & OpenTelemetry GenAI Projector)

> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [Architecture Library Index](ARCHITECTURE_LIBRARY_INDEX.md) | [Durable Execution Contract](V8_3_DURABLE_EXECUTION_AND_REPLAY_CONTRACT.md) | [Sandbox & Budget Contract](V8_3_SANDBOX_AND_BUDGET_GUARD_CONTRACT.md) | [Streaming & Parallel Tools Contract](V8_3_STREAMING_AND_PARALLEL_TOOLS_CONTRACT.md)

## Table of Contents

<!-- toc -->
- [1. Scope & Nervous-System Separation](#1-scope--nervous-system-separation)
- [2. A2A v1.0 Gateway (`core/internal/a2a/`)](#2-a2a-v10-gateway-coreinternala2a)
- [3. OpenTelemetry GenAI Span Projector (`core/internal/telemetry/`)](#3-opentelemetry-genai-span-projector-coreinternaltelemetry)
- [4. Security, Scope & Privacy Invariants](#4-security-scope--privacy-invariants)
<!-- /toc -->

## 1. Scope & Nervous-System Separation

Wave 4 preserves **NATS JetStream + CTS** and **PostgreSQL (`mission_events`)** as Mycelis's internal nervous system while exposing standardized external interoperability and observability protocols at the edge:

1. **A2A v1.0 Gateway (`core/internal/a2a/`, `core/internal/server/a2a_gateway.go`)** — dynamic JWS-signable Agent Cards, unified `Part`/`Message`/`Task`/`Artifact` models, JSON-RPC 2.0 and HTTP+JSON SSE bindings, and mid-stream reconnect replay.
2. **OpenTelemetry GenAI Span Projector (`core/internal/telemetry/`)** — async subscriber on `events.Store` projecting `MissionEventEnvelope` records onto standard OTLP GenAI semantic convention spans (`invoke_agent`, `chat`, `execute_tool`, MCP spans).

## 2. A2A v1.0 Gateway (`core/internal/a2a/`)

- **Discovery (`GET /.well-known/agent-card.json`):** Dynamically derived from standing team manifests (`core/config/teams/*.yaml`) declaring `JSONRPC` (`/api/v1/a2a/rpc`) and `HTTP+JSON` (`/api/v1/a2a`) interfaces, `bearerAuth` security schemes, and optional detached HS256 JWS signatures (`MYCELIS_A2A_JWS_SECRET`). System prompts, internal NATS topics, and credentials are never emitted.
- **Fail-Closed Discovery Default:** `/.well-known/agent-card.json` requires bearer authentication by default; unauthenticated discovery is opt-in only when `MYCELIS_A2A_PUBLIC_CARD=true`.
- **Version Enforcement:** All operational A2A endpoints enforce `A2A-Version: 1.0` (`400` fail-closed when missing or unsupported).
- **1-to-1 Lifecycle Mapping (`runs.A2AStateForRunStatus`):**
  - `pending` -> `SUBMITTED`, `running` -> `WORKING`
  - `input_required` (CE-1 proposal / budget pause) -> `INPUT_REQUIRED`
  - `auth_required` -> `AUTH_REQUIRED`
  - Immutable terminal states: `completed` -> `COMPLETED`, `failed` -> `FAILED`, `canceled` -> `CANCELED`, `rejected` -> `REJECTED`
- **Operations:** `SendMessage` (`POST /api/v1/a2a/messages` & JSON-RPC), `SendStreamingMessage` (`POST /api/v1/a2a/messages:stream`), `GetTask` (`GET /api/v1/a2a/tasks/{id}` & JSON-RPC), and `SubscribeToTask` (`GET /api/v1/a2a/tasks/{id}:subscribe` with `Last-Event-ID` / `?after=` replay).

## 3. OpenTelemetry GenAI Span Projector (`core/internal/telemetry/`)

- **Async Event Spine Projection:** `events.Store.Subscribe(...)` invokes `Projector.HandleEvent` asynchronously after PostgreSQL persistence succeeds (never blocking `Emit()`).
- **Semantic Convention Attributes:** `gen_ai.operation.name`, `gen_ai.provider.name`, `gen_ai.request.model`, `gen_ai.usage.input_tokens`, `gen_ai.usage.output_tokens`, `gen_ai.usage.reasoning.output_tokens`, `gen_ai.agent.name`, `gen_ai.tool.name`, `mcp.method.name`, plus governed drill-down links (`mycelis.event_id`, `mycelis.run_id`, `mycelis.tenant_id`, `mycelis.project_id`).
- **Hierarchical Nesting:** Soma's root `invoke_agent` span anchors deterministic TraceIDs per `run_id`; Council and standing team delegations nest cleanly as child `invoke_agent` spans underneath Soma.
- **Export & Inspection:** Zero-dependency `OTLPHTTPExporter` (`OTEL_EXPORTER_OTLP_ENDPOINT` -> `POST /v1/traces`) paired with tenant-scoped `GET /api/v1/telemetry/genai`.

## 4. Security, Scope & Privacy Invariants

- **No Authority Expansion:** A2A callers inherit authenticated `tenant_id`, RBAC (`viewer` read, `operator` send/stream), validated `project_id` (`resolveValidatedProjectContext`), server-derived `AllowedChannelIDs`, and the fail-closed Private-to-Connected outbound disclosure guard (`InferWithContract` / `InferStreamWithContract`).
- **Default Telemetry Redaction:** `SanitizePayloadAttributes` strictly allowlists non-sensitive metadata keys; raw prompts, private memory, conversation transcripts, tool inputs/outputs, and credentials are never exported onto OTel spans by default.
