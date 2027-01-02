# Mycelis Cortex - Backend Specification
> Navigation: [Project README](../../README.md) | [Overview](OVERVIEW.md) | [Frontend](FRONTEND.md) | [Operations](OPERATIONS.md)

This file is the compact backend architecture index. It preserves stable anchors for existing docs and points implementation work toward code, API docs, and V8 contracts instead of duplicating full runtime detail.

## I. Package Structure

### Entry Points (`cmd/`)

Core service entrypoints live under `core/cmd/**`. The primary server owns HTTP startup, dependency wiring, graceful shutdown, and runtime config loading.

### Public API (`pkg/`)

Public packages expose reusable contracts and helpers. Keep product runtime behavior in Go-owned backend modules, not Python task code or UI-only state.

### Private Implementation (`internal/` - packages)

Private packages own API handlers, persistence, cognitive routing, governance, MCP integration, NATS orchestration, memory, and service glue.

### Go Dependencies (Direct)

Dependency changes should be intentional, reflected in `go.mod`/`go.sum`, and validated through `uv run inv core.test` plus the relevant build or runtime proof.

## II. Swarm Orchestration

### Soma (Executive Cell) - `swarm/soma.go`

Soma is the operator-facing orchestrator. It maps intent to answers, proposals, team activity, and retained outputs while respecting governance, propagating `Soma.guard` down to every standing and dynamically instantiated team so policy checks never bypass spawned workers.

### Axon (Messenger) - `swarm/axon.go`

Axon routes signals through canonical NATS subjects and event envelopes.

### Agent (LLM Reasoning Node) - `swarm/agent.go`

Agents execute role-scoped reasoning and tool loops under provider, capability, memory, and policy constraints.

### SensorAgent (Poll-Based) - `swarm/sensor_agent.go`

Sensor agents ingest external or device-like signals. They must keep device/feed origin explicit before normalization into operator-facing channels.

### Team - `swarm/team.go`

Teams coordinate agents for scoped work. Default team shaping should stay compact and reviewable, receiving `Soma.guard` on activation.

### Internal Tool Registry - `swarm/internal_tools.go`

Internal tools are governed runtime capabilities. Tool metadata must identify source, scope, and intended consumer.

### Composite & Scoped Tool Execution - `swarm/tool_executor.go`, `tool_executor_capability.go`

`CompositeToolExecutor` preserves bounded outputs, error normalization, and auditability. Slice D2 enforces deny-by-default `ScopedToolExecutor` (`tool_executor_capability.go`): `allowAll` is removed, `EnforceRole: true` is always active, and every internal or MCP tool call passes through exported `exchange.CanUseCapability` / `exchange.CanUseCapabilityForTool` (`capability_gate.go`) plus the team's fail-closed `governance.Guard`.

### Blueprint Activation - `swarm/activation.go`, `converter.go`, `seeds.go`

Blueprint activation turns approved intent into teams, agents, events, and persisted run state.

## III. Cognitive Layer

### Router - `cognitive/router.go`

The router resolves provider policy and profile routing into a concrete model call path. Deployment/env overrides configure endpoints and profiles; they do not replace instantiated organization truth.

### Adapters

Adapters normalize provider-specific request/response behavior for supported model backends.

### Discovery - `cognitive/discovery.go`

Discovery reports provider availability and health without leaking secrets.

### Architect & Soma Voice - `cognitive/architect.go`, `server/cognitive_*.go`

Architect behavior decomposes intent into structured plans, teams, and governed proposals. Slice C/UX adds emergent org synthesis (`cognitive_emergent_org.go`), triple-backtick quoted input parsing (`cognitive_quoted_input.go`), and plain-language Soma executive voice normalization (`cognitive_human_language.go`).

## IV. Execution Pipelines

### Pipeline 1: Intent -> Blueprint -> Activation

User intent enters through API/UI, is normalized, may become a blueprint/proposal, and activates only after policy allows it or the operator approves it.

### Pipeline 2: Council Chat (Request-Reply)

Council/member chat uses request-reply routing and returns normalized API envelopes for UI consumption.

### Pipeline 3: Agent ReAct Loop

Agents build context, call a model, parse tool/final output, execute approved tools, and publish bounded results.

### Pipeline 4: Memory Archival & Compression

Run and conversation events can be summarized, embedded, and stored for continuity. Memory promotion must stay explicit and reviewable.

### Pipeline 5: Governance & Zero-Trust Actuation

Mutating or protected actions flow through policy checks, proposals, approvals, proof envelopes, and persistent mission events.

### Pipeline 6: SSE Real-Time Streaming

Runtime events are streamed to the UI through normalized, route-safe state. High-volume telemetry must not substitute for operator status/result channels.

## V. Data Contracts & Protocols

### 1. The CTS Envelope (Cortex Telemetry Standard)

Product signals must include enough metadata to identify source, scope, payload kind, and intended consumer. Required governed metadata includes `run_id` when execution-linked, `team_id` when team-scoped, `agent_id` when agent-scoped, `source_kind`, `source_channel`, `payload_kind`, and `timestamp`.

### 2. The ChatResponsePayload

Chat responses normalize direct answers, proposals, execution results, blocker states, consultations, tools used, and trust/governance metadata for UI rendering.

### 3. The APIResponse Envelope

HTTP responses should use the standard `{ ok, data, error }` posture with stable errors and no raw backend noise in UI-facing payloads.

### 4. The MissionBlueprint

Blueprints describe decomposed work: teams, agents, constraints, resources, governance posture, and expected outputs.

### 5. The AgentManifest

Manifests define role identity, system prompt, model/profile, tools, inputs, outputs, and verification expectations.

### 6. The ProofEnvelope

Proof envelopes carry approval, execution, evidence, policy, and audit context for governed actions.

### 7. The SitRep Schema (Archivist Output)

SitReps are bounded summaries of run or memory-relevant activity for continuity and review.

### 8. API Graceful Degradation

Handlers should return normalized degraded/blocker states when dependencies are unavailable, not panic text or provider internals.

## VI. NATS Topic Architecture

Use canonical subject constants from Go protocol/topic definitions. Do not hardcode `swarm.*` literals in runtime code. Slice D3 widened `uv run inv logging.check-topics` to enforce canonical subject usage across `swarm`, `server`, `router`, `governance`, `triggers`, and `interface/store`.

### Global Control Plane

Global subjects are for governed broadcast/control only.

### Team Internal (per team)

Use directed team input, status, result, and telemetry families with explicit `team_id`.

### Wildcards

Wildcard subscriptions must not blur operator status with high-volume telemetry.

### Council Request-Reply

Council calls use bounded request-reply subjects for specialist/member interaction.

### Sensor Data Ingress

Sensor/IoT input must identify device/feed origin and stay separate until normalized.

### Mission DAG

Mission events are run-linked and persistent when tied to mutating or auditable work.

### Agent Output

Agent outputs must be bounded, typed, scoped, and safe for downstream consumers.

## VII. Database Schema

### Tables And Migrations

SQL owns schema and migration contracts. Runtime tables cover identity, organizations, runs, events, memory, artifacts, governance, teams/groups, MCP/tool activity, and configuration state.

### Migration Index

Use migration files as the source of exact DDL truth. Slice D3 achieved 100% `.up.sql`/`.down.sql` rollback parity across all 39 migrations (`001`–`041`). When API behavior or payload meaning changes, review [API Reference](../API_REFERENCE.md) and the affected migration docs/tests.

## VIII. API Surface (50+ Endpoints)

### Identity, RBAC & OIDC Auth (`auth_rbac.go`, `auth_oidc.go`, `auth_oidc_jwks.go`, `identity_directory.go`)
Shipped 4-tier RBAC API keys (`owner`, `admin`, `operator`, `viewer`), break-glass recovery, mutating-route `viewer` `403` enforcement, `auto_execute` admin/owner RBAC gating (`auth_rbac.go`), HS256 + RS256/JWKS OIDC bearer token validation (`auth_oidc.go`, `auth_oidc_jwks.go`), and Slice D4 DB-backed multi-user directory/membership/audit routes (`AdminServer.Identity` -> `core/internal/identity/directory.go` + `/api/v1/identity/users`, `/api/v1/identity/audit`).

### Chat & Council
Soma, council, and member chat/proposal routes.

### Mission Orchestration
Run, mission, proposal, approval, execution, and timeline routes.

### Cognitive Engine
Provider profile, health, discovery, and routing routes.

### Telemetry & Trust
Status, trust, event, and stream routes.

### Memory & RAG
Memory, semantic search, context, and continuity routes.

### Governance & Proposals
Policy, proposal, proof, and approval routes.

### Teams
Team, group, temporary workflow, and member routes.

### MCP Management
Connected Tools registry, library, install, activity, and health routes.

### Agent Catalogue
Agent/template catalogue and manifest routes.

### Artifacts
Generated output, file, media, and retained artifact routes.

### Provisioning & Registry
Bootstrap, templates, resource registry, and deployment-context routes.

### Health
Readiness, liveness, and dependency health routes.

## IX. Governance & Policy Engine

Deploy-owned identity posture is backend-owned: deploy-owned People & Access posture surfaced read-only, and settings PUT ignores/preserves those deploy-owned fields instead of persisting them.

### Guard & Engine - `governance/guard.go`, `governance/engine.go`, `server/action_governance.go`

The guard decides whether an action is allowed, blocked, or requires proposal/approval. Slice D2 hardens `governance.Engine` with `normalizePolicyAction` (unknown or missing actions fail closed to `DENY`), propagates `Soma.guard` to all teams, and replaces legacy `"future_role_gate"` placeholders in `action_governance.go` with deterministic risk/role `approval_steps`. Slice D1 also makes trigger rule conditions fail closed (`core/internal/triggers/condition.go`) and restricts `auto_execute` to `admin`/`owner` roles (`auth_rbac.go`).

### Default Rules (`core/config/policy.yaml`)

`core/config/policy.yaml` is fail-closed by default (`defaults.default_action: "DENY"`), pairing explicit safe read/chatter and standing-core allowlists with strict approval or block rules for mutating actions, external services, private data, and tool use.

## X. MCP Integration

### Architecture (`internal/mcp/`)

MCP integration covers server registry, library entries, installation, activation, activity, health, and governed tool calls.

### Transport: stdio or SSE

Supported transports should be explicit and observable. Curated stdio servers must run inside the configured output/workspace boundary.

### Curated Library (`core/config/mcp-library.yaml`)

Library changes require docs/tests when they affect operator workflow, capability posture, or task behavior.

## XI. Startup & Shutdown

### Startup Sequence

Startup resolves config, policy, bootstrap bundles, DB, NATS, providers, MCP posture, and HTTP services. Normal startup should fail closed when required bootstrap truth is missing.

### Graceful Shutdown

Shutdown should stop HTTP, streams, NATS consumers, background workers, and local service resources cleanly. Use `uv run inv lifecycle.down` or the matching runtime task for operator control.

## XII. V8.2 / V8.3 Kernel & Multi-Tenant Extensions (`v1.3.0`)

- **Durable Execution & Deterministic Replay (Wave 1):** `core/internal/runtime/` (`JournalStore`, `Hydrator`, `ExecutionSession`, Migration `042` `run_steps`/`run_checkpoints`) and zero-leak `core/internal/replay/` (`ReplayCognitiveEngine`, `ReplayToolDispatcher`, `FaultInjector`, `Simulator`).
- **Ephemeral Sandboxes & Economic Guards (Wave 2):** `core/internal/sandbox/` (`WorktreeProvider` Tier 1, `ContainerProvider` Tier 2 with `LOCAL`/`LEAVES_ORG` egress rules, Artifact Promotion) and hierarchical `triggers.BudgetManager` + Guard 5 (Migration `045` `run_budget_ledgers`).
- **Streaming Router & Parallel Read-Only Tools (Wave 3):** `cognitive.StreamingLLMProvider`, `POST /api/v1/chat/stream` (`chat_stream.go`), fail-closed `disclosure_guard.go` + server-derived `cognitive_infer.go`, and bounded concurrent read-only tool fan-out (`swarm/parallel_tools.go`).
- **Durable Projects, Shared Channels & Emergent Formation (P1–P4):** `core/internal/projects/` (`Store`, `threads.go`, `subscriptions.go`), `server/project_context.go`, `server/project_subscriptions.go`, and `server/cognitive_emergent_project.go` (Migrations `046`, `048`, `049`).
- **Dual-Protocol Edge & Distributed Execution (Wave 4 & Slice D6):** `core/internal/a2a/` + `server/a2a_gateway.go`/`a2a_streaming.go`, `core/internal/telemetry/` (default-redacted OTel GenAI spans), `core/internal/distributed/` + `server/distributed_nodes.go`, `core/internal/learning/` + `memory/epistemic.go` (Slice D5), and optional `core/internal/aetherrf/`.
- **Forced Multi-Tenant PostgreSQL RLS (`044`–`050`):** `ENABLE` + `FORCE ROW LEVEL SECURITY` (`mycelis_tenant_isolation`) across operational, memory, budget, project, Managed Exchange (`047`), subscription (`049`), and artifact (`050`) tables via transaction-local `ApplySessionTenantTx`. See [API V8.2 / V8.3 Extensions](../API_V8_3_REFERENCE.md).
