# V8.3 Durable Execution And Deterministic Replay Contract
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [Architecture Library](ARCHITECTURE_LIBRARY_INDEX.md)

> Status: Frozen Contract (Contract #1 — Pre-Implementation Authority for V8.3 / V9 Kernel Convergence)
> Last Updated: 2026-12-27
> Owning Lanes: Team A (Backend/Persistence), Team B (Governance/Triggers), Team C (Runtime/Cognitive), Team D (Interface/Docs)

## TOC

- [Purpose And Scope](#purpose-and-scope)
- [Convergence Sequence And Dependencies](#convergence-sequence-and-dependencies)
- [Step Journal Schema (Migration 042)](#step-journal-schema-migration-042)
- [Canonical Run Status State Machine](#canonical-run-status-state-machine)
- [Hibernate And Hydrate Semantics](#hibernate-and-hydrate-semantics)
- [Zero-Leak ReplayInterceptor Contract](#zero-leak-replayinterceptor-contract)
- [Adversarial Fault Injection Matrix](#adversarial-fault-injection-matrix)
- [Wave 1 Executable Sub-Slices And Gates](#wave-1-executable-sub-slices-and-gates)

## Purpose And Scope

This contract elevates Mycelis's PostgreSQL event spine from a passive audit log into an authoritative, replayable execution kernel while preserving the V7/V8 DB-first rule: `mission_events` (`core/internal/events/store.go`) remains a fast, append-only audit trail persisted before NATS CTS publication.

Non-negotiable boundaries:
- Never reintroduce retired V7 routing maps (`MYCELIS_TEAM_PROVIDER_MAP`, `MYCELIS_AGENT_PROVIDER_MAP`), monolithic `docs/WORKFLOWS.md`, or per-lane vector tables.
- Keep `events.Store.Emit()` free of multi-KB LLM/tool payloads and unique-key lock contention by pairing `mission_events` with dedicated `run_steps` and `run_checkpoints` tables.
- Keep all Go, TypeScript, React, and Markdown files strictly under 300 lines (`uv run inv quality.max-lines --limit 300`).
- Use `uv run inv ...` for all task execution.

## Convergence Sequence And Dependencies

1. **Wave 0 / 1 (This Contract):** Split `core/internal/cognitive/router.go` (`294` LOC), introduce narrow `InferenceEngine` and `ToolDispatcher` interfaces, apply Migration `042` (`run_steps`, `run_checkpoints`, expanded `mission_runs.status`), ship Hibernate/Hydrate in `core/internal/runtime/`, and ship `ReplayInterceptor` in `core/internal/replay/`. Unblocks V8.2 **Slice D5** (Governed Learning Evaluation & Procedure Formation).
2. **Wave 2 (Sandbox & Budget Guards):** Add `core/internal/sandbox/` (Tier 1 cross-platform Go Git worktree + Tier 2 rootless container/gVisor provider) and Migration `043` (`run_budget_ledgers` + `root_run_id` Guard 5 across both `triggers.Engine` and `delegate_task`). Unblocks V8.2 **Slice D6** (Distributed Execution Layer).
3. **Wave 3 (Streaming Cognitive & Parallel Safe Tools) || Wave 4A (OTel GenAI Projector):** Add `StreamProvider` adapters (`*_stream.go`), bounded concurrent read-only tool fan-out (`agent_tool_batch.go`), and async OTLP GenAI span projection (`core/internal/telemetry/`).
4. **Wave 4B (A2A v1.0 Gateway):** Add `core/internal/a2a/` (`/.well-known/agent-card.json`, `A2A-Version: 1.0`, `SendMessage` / `SendStreamingMessage` / `GetTask` / `SubscribeToTask`) gated behind `external_a2a_agent` RBAC principal, JWS signing key rotation, tenant-scoped `run_id`, and `MYCELIS_A2A_DISCOVERY_MODE=disabled` default.

## Step Journal Schema (Migration 042)

Highest existing migration is `041_operator_templates`. Migration `042_execution_step_journal.up.sql` (with matching `.down.sql`) adds:

```sql
CREATE TABLE IF NOT EXISTS run_steps (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id            UUID NOT NULL REFERENCES mission_runs(id) ON DELETE CASCADE,
    tenant_id         VARCHAR(255) NOT NULL DEFAULT 'default',
    step_index        INT NOT NULL,
    idempotency_key   VARCHAR(128) NOT NULL,
    step_kind         VARCHAR(40) NOT NULL, -- llm_call | tool_call | proposal_gate | delegation
    actor_agent       VARCHAR(255),
    input_hash        CHAR(64) NOT NULL,    -- SHA-256 of canonicalized input payload
    output_payload    JSONB NOT NULL DEFAULT '{}'::jsonb,
    status            VARCHAR(32) NOT NULL DEFAULT 'pending', -- pending | completed | suspended | failed
    input_tokens      INT NOT NULL DEFAULT 0,
    output_tokens     INT NOT NULL DEFAULT 0,
    reasoning_tokens  INT NOT NULL DEFAULT 0,
    cost_usd          NUMERIC(12,6) NOT NULL DEFAULT 0,
    mission_event_id  UUID REFERENCES mission_events(id),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at      TIMESTAMPTZ,
    UNIQUE (run_id, step_index, idempotency_key)
);

CREATE TABLE IF NOT EXISTS run_checkpoints (
    run_id            UUID PRIMARY KEY REFERENCES mission_runs(id) ON DELETE CASCADE,
    tenant_id         VARCHAR(255) NOT NULL DEFAULT 'default',
    last_step_index   INT NOT NULL DEFAULT 0,
    pause_reason      VARCHAR(64) NOT NULL, -- proposal_gate | budget_ceiling | auth_required | restart
    resume_state      JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

Determinism key rule:
- `idempotency_key = sha256(run_id + "|" + step_index + "|" + step_kind + "|" + input_hash)`
- Every completed step links to its lightweight `mission_events` row (`step.recorded`, `run.hibernated`, `run.hydrated` registered in `core/pkg/protocol/events.go`).

## Canonical Run Status State Machine

Expand `mission_runs.status` (`core/internal/runs/manager.go`) once in Migration `042` so Hibernate/Hydrate, Budget Pause, and A2A v1.0 share one 1-to-1 status model:

| Mycelis `mission_runs.status` | A2A v1.0 State | Terminal? | Trigger |
| :--- | :--- | :---: | :--- |
| `pending` | `SUBMITTED` | No | Run row created |
| `running` | `WORKING` | No | Execution active or hydrated |
| `input_required` | `INPUT_REQUIRED` | No | CE-1 `ModeProposal` gate or Wave 2 budget ceiling |
| `auth_required` | `AUTH_REQUIRED` | No | Missing RBAC/OAuth/tool approval credential |
| `completed` | `COMPLETED` | Yes | Final output verified and persisted |
| `failed` | `FAILED` | Yes | Unrecoverable error or replay divergence |
| `canceled` | `CANCELED` | Yes | Operator cancellation |
| `rejected` | `REJECTED` | Yes | CE-1 proposal or governance rejection |

Terminal states are immutable; `UpdateRunStatus` rejects transitions out of terminal states.

## Hibernate And Hydrate Semantics

1. **Hibernate:** When an agent reaches a CE-1 `ModeProposal` gate or receives graceful shutdown (`ctx.Done()`), `core/internal/runtime/hydrator.go` persists `run_checkpoints`, transitions `mission_runs.status` to `input_required`, emits `run.hibernated`, and allows active goroutines to exit cleanly.
2. **Hydrate:** On CE-1 approval (`POST /api/v1/intent/confirm-action`) or server restart recovery, `runtime.Hydrator` loads completed `run_steps` ordered by `step_index ASC`. For each step encountered during replay:
   - Matching `(step_index, idempotency_key)` with matching `input_hash` returns cached `output_payload` without re-calling the LLM provider or duplicating side effects.
   - Any `input_hash` mismatch fails closed with a deterministic divergence error and marks the run `failed` (never silently overwrites).
   - Once past `last_step_index`, live execution resumes seamlessly and emits `run.hydrated`.

## Zero-Leak ReplayInterceptor Contract

To avoid leaking test or simulation hooks into production execution paths:
- Define narrow interfaces: `cognitive.InferenceEngine` (`InferWithContract`, `ExecutionAvailability`) and `swarm.ToolDispatcher` (`FindToolByName`, `CallTool`).
- Production `Agent` holds `cognitive.InferenceEngine`; `ScopedToolExecutor` wraps `swarm.ToolDispatcher`.
- `core/internal/replay/interceptor.go` provides decorator wrappers (`ReplayCognitiveEngine`, `ReplayToolDispatcher`) wired exclusively by simulation/replay harnesses — never via `if replayMode` branches inside `cognitive.Router` or `CompositeToolExecutor`.

## Adversarial Fault Injection Matrix

Before promoting new prompts, standing team YAMLs, or memory arbitration thresholds, `core/internal/replay/simulator.go` must support seeded fault profiles:

| Fault Profile | Injected Failure | Expected Kernel Proof |
| :--- | :--- | :--- |
| `mcp_timeout` | Deterministic deadline exceeded on MCP tool call | Run records `tool.failed`, avoids duplicate retry storms, surfaces structured blocker |
| `memory_conflict` | Stale `AGENT_MEMORY` contradicting verified `GOVERNED_DOCTRINE` | 5-tier Memory Precedence Ladder halts promotion and flags contradiction |
| `deceptive_delegate` | Sub-agent returns unverified mutation claim without proof | CE-1 proposal gate and `OutputProofEnvelope` block unapproved mutation |

## Wave 1 Executable Sub-Slices And Gates

- **W1.1 (Prep + Migration 042):** Split `cognitive/router.go` (`<180` LOC), add `engine_iface.go`, add `042_execution_step_journal.{up,down}.sql`, expand `runs.Manager` statuses and `protocol.EventType` constants.
- **W1.2 (Step Journal + Hibernate/Hydrate):** Implement `core/internal/runtime/journal.go` and `hydrator.go`; wire `ToolDispatcher` and checkpointed ReAct execution in `core/internal/swarm/`.
- **W1.3 (ReplayInterceptor + Adversarial Simulator):** Implement `core/internal/replay/interceptor.go`, `faults.go`, and `simulator.go` with positive zero-cost replay and negative divergence/adversarial tests.
- **W1.4 (Docs + State Sync):** Sync `docs/API_REFERENCE.md`, `docs/logging.md`, `docs/TESTING.md`, `.state/V8_DEV_STATE.md`, and UI manifestation hooks per [V8.3 Manifestation Aspect Composition Contract](V8_3_MANIFESTATION_ASPECT_COMPOSITION_CONTRACT.md).
- **Mandatory Gates:** `uv run inv quality.max-lines --limit 300`, `uv run inv logging.check-topics`, `uv run inv core.test`, `uv run inv ci.baseline`.
