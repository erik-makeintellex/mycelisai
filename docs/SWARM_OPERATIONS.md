# Swarm Operations
> Navigation: [Project README](../README.md) | [Docs Home](README.md)

> Back to [README](../README.md) | See also: [API Reference](API_REFERENCE.md) | [Cognitive Architecture](COGNITIVE_ARCHITECTURE.md)

Mycelis uses a **Blueprint → Manifest → Activation** pipeline. Users define what they want in natural language; the system decomposes it into teams and agents, then activates them as live processes on the NATS bus.

## Hierarchy

```
Admin (generic user proxy — always on)
  └── Council Member (specialist: architect, coder, creative, sentry — always on)
        └── Agentry Team (1+ agents — mission-scoped, created on demand)
```

- **Soma** is the default operating interface and coordinates directives through governed execution.
- **Council Members** are standing specialists available for broadcast and consultation.
- **Agentry Teams** are spawned per-mission with specific roles, inputs, and outputs.

## Standing Teams (Always-On)

Defined as **7 YAML manifests** in `core/config/teams/` (`admin.yaml`, `council.yaml`, `genesis.yaml`, `telemetry.yaml`, `prime-architect.yaml`, `prime-development.yaml`, `agui-design-architect.yaml`). Loaded by `Registry.LoadManifests()` at `Soma.Start()` with `Soma.guard` propagated to every team. No blueprint generation required.

| Team / Manifest | ID | Members & Iterations | Purpose |
| :--- | :--- | :--- | :--- |
| **Admin** (`admin.yaml`) | `admin-core` | `admin` (`max_iterations: 10`) | Orchestrator — routes Soma chat, consults council, delegates to teams, creates teams, senses bus |
| **Council** (`council.yaml`) | `council-core` | `architect`, `coder`, `creative`, `sentry` | Standing specialists, individually addressable via `swarm.council.<id>.request` |
| **Genesis & Telemetry** (`genesis.yaml`, `telemetry.yaml`) | standing system teams | system bootstrap & telemetry specialists | Bootstrap organization continuity and runtime telemetry ingestion |
| **Prime & Design** (`prime-architect.yaml`, `prime-development.yaml`, `agui-design-architect.yaml`) | standing build/design teams | architecture, delivery, and AG-UI design specialists | Standing engineering and interface-design execution lanes |

Default ReAct iteration budgets: `admin-core` uses `max_iterations: 10`, dynamically created teams default to `6`, and base agent fallback is `3`.

To add a standing team: create a YAML file in `core/config/teams/` following the manifest schema:

```yaml
id: my-team-id
name: My Team
type: action
description: "Purpose of this team"
members:
  - id: agent-one
    role: cognitive
    system_prompt: "You are a specialist in..."
    model: ""  # blank = use default
inputs:
  - swarm.global.broadcast
deliveries:
  - swarm.team.my-team-id.signal.status
```

## Runtime Context Injection

Every agent receives **live system state** injected into its system prompt before processing any message. This is built by `InternalToolRegistry.BuildContext()` and includes:

1. **Active Teams** — roster with member IDs and counts
2. **Agent Identity & NATS Topology** — agent ID, team ID, trigger/respond bus subjects, direct address topic, team inputs/deliveries
3. **Cognitive Engine** — active providers with endpoints, models, and profile routing
4. **Installed MCP Servers** — server names, transport, status, and discovered tools
5. **Interaction Protocol** — pre-response checklist (recall, context loading, Managed Exchange learning candidates, consult, delegate, MCP tools) and post-response protocol (classified candidate capture, reviewed memory promotion, store artifact, report)

This ensures agents are never "context-blind" — they know what teams exist, what tools are available, and how to reach other agents.

## Internal Tool Registry (39 Registered Tools)

Built-in tools (`39` registered in `InternalToolRegistry`) available to agents without external MCP servers. Key capability groups include:

| Tool / Group | Description | Primary Users |
| :--- | :--- | :--- |
| `consult_council`, `delegate_task`, `broadcast`, `create_team` | Council request-reply (30s timeout), directed team delegation, governed broadcast, and dynamic team instantiation | Admin / Soma |
| `search_memory`, `remember`, `recall` | Scoped durable memory search, write, and candidate recall across Soma, team, and governed lanes | Admin, Council, All |
| Temp memory & deployment context tools | Scoped ephemeral working-memory checkpoints and read/write access to governed deployment context entries | Admin, Council, Team Leads |
| `publish_exchange_item` & exchange tools | Publish/inspect structured governed outputs, channels, threads, and classified `LearningCandidate` items in Managed Exchange | Soma, Team Leads |
| `web_search`, `list_teams`, `list_missions`, `get_system_status`, `list_available_tools`, `list_catalogue` | Governed web search, active team/mission inspection, runtime metrics, tool inventory, and role catalogue | Admin, Council |
| `generate_blueprint`, `store_artifact`, `generate_image` | Meta-Architect blueprint synthesis, persistent code/doc/data artifacts, and media generation | Architect, Creative, All |
| `publish_signal`, `read_signals`, `read_file`, `write_file`, `local_command` | Canonical NATS bus pub/sub, workspace-bounded file I/O (32KB read cap), and allowlisted host commands (no shell interpolation) | Scoped by role/manifest |
| `store_conversation_template`, `instantiate_conversation_template` | Store and render reusable Soma/Council/team ask templates without executing them | Admin, Council |

Tool execution and Slice D2 capability enforcement:
- `CompositeToolExecutor` wraps `InternalToolRegistry` and `mcp.ToolExecutorAdapter` behind `MCPToolExecutor` (internal tools checked first, MCP fallback).
- Every agent executes through **deny-by-default `ScopedToolExecutor`** (`tool_executor_capability.go`, `allowAll` removed, `EnforceRole: true`): only explicitly allowlisted internal and MCP tools may run, every call is checked against `exchange.CanUseCapabilityForTool` (`capability_gate.go`), and calls pass through the team's fail-closed `governance.Guard`.

Current memory/governance posture:
- `AGENT_MEMORY` is the canonical team-shared execution lane
- governed deployment context and promoted reflection remain separate from ordinary Soma memory
- `publish_exchange_item` with `LearningCandidate` is the candidate-first boundary before durable memory promotion
- trusted recall should yield to deterministic evidence and governed doctrine when they conflict with lower-order memory

### MCP Intent Translation Contract

When a request should be handled through MCP, Soma/Council must:
1. parse intent into operation + target + constraints + expected output
2. use current installed tool inventory (`list_available_tools`) as source of truth
3. select the narrowest matching MCP tool and execute with minimal valid arguments
4. if no tool matches, return explicit missing dependency + credential requirements

Do not stop at schema/tutorial responses when execution is feasible.

## Agent Blueprints (`/resources?tab=roles`)

Before building missions, populate the Agent Catalogue with reusable role templates.

Each **AgentTemplate** defines:

| Field | Purpose |
| :--- | :--- |
| `name` | Human-readable identifier (e.g., "Email Analyst") |
| `role` | Category — `cognitive`, `sensory`, `actuation`, or `ledger` |
| `system_prompt` | LLM persona instructions |
| `model` | Model override (blank = use profile default from `cognitive.yaml`) |
| `tools` | Allowlisted internal/MCP tool names this agent can invoke |
| `inputs` | NATS topics this agent listens to |
| `outputs` | NATS topics this agent publishes to |
| `verification_strategy` | `semantic` (LLM-graded) or `empirical` (script-validated) |
| `verification_rubric` | Grading criteria for proof-of-work |

**CRUD via UI:** Navigate to `/resources?tab=roles` (Advanced mode) → create, edit, or delete agent cards via the editor drawer.
**CRUD via API:** `GET/POST /api/v1/catalogue/agents`, `PUT/DELETE /api/v1/catalogue/agents/{id}`.

## Negotiate a Mission Blueprint (`/automations?tab=wiring`)

The advanced **ArchitectChat** surface translates natural-language intent into a structured **MissionBlueprint**.

1. Enable Advanced mode and navigate to `/automations?tab=wiring`.
2. Type a mission goal: *"Build a team that monitors weather data and sends email summaries."*
3. The Meta-Architect decomposes the intent into teams, agents, and constraints.
4. The blueprint renders as a **ghost-draft DAG** on the CircuitBoard (ReactFlow canvas).

**Blueprint structure:**

```
MissionBlueprint
├── mission_id: "mission-<timestamp>"
├── intent: "Monitor weather and send email summaries"
├── teams[]
│   ├── Team: "Weather Sensors"
│   │   └── agents[]: weather-poller (sensory), weather-parser (cognitive)
│   └── Team: "Email Dispatch"
│       └── agents[]: email-sender (actuation)
└── constraints[]
```

## Instantiate the Swarm

1. Click **INSTANTIATE SWARM** (green button, bottom-center of CircuitBoard).
2. The system executes `commitAndActivate()`:
   - **Persist:** Inserts mission, teams, and agent manifests into the database.
   - **Activate:** Soma converts the blueprint into `TeamManifest` objects and spawns live teams.
3. Ghost-draft nodes solidify — status dots turn green, badge changes to `ACTIVE`.

| Step | System Action |
| :--- | :--- |
| Blueprint → Manifests | `ConvertBlueprintToManifests()` — generates team IDs, aggregates topics |
| Manifest → Team | `NewTeam(manifest)` — creates team with NATS subscriptions |
| Team → Agents | For each member: spawn `Agent` (cognitive) or `SensorAgent` (poll-based) |
| Agent subscriptions | Team trigger bus + personal `swarm.council.<id>.request` |
| Heartbeat | Protobuf `MsgEnvelope` to `swarm.global.heartbeat` every 5s |

## Team I/O Contracts

```
External Signal → Team.Inputs[] → handleTrigger()
    → internal bus: swarm.team.<id>.internal.trigger
    → All agents process (LLM inference or HTTP poll)
    → Agent responds: swarm.team.<id>.internal.respond
    → handleResponse() → Team.Deliveries[] (external output)
```

Cross-team wiring: connect one team's deliveries to another team's inputs.

## Agent Execution Modes

| Mode | Trigger | Processing | Output | Trust |
| :--- | :--- | :--- | :--- | :--- |
| **Cognitive** | NATS message (push) | LLM `InferWithContract()` + ReAct tool loop (configurable max iterations) | Response text → team respond bus | Variable (0.5–1.0) |
| **Sensor** | Timer (poll interval, default 60s) | HTTP fetch or heartbeat-only | `CTSEnvelope` → agent output topics | 1.0 (fully trusted) |

**ReAct Tool Loop:**
1. LLM receives trigger + system prompt (with runtime context + tools block).
2. If response contains `{"tool_call": {...}}`: validate via `ScopedToolExecutor` (`exchange.CanUseCapabilityForTool` + `governance.Guard`), execute through `CompositeToolExecutor`, and re-infer.
3. Repeat up to `MaxIterations` (`admin-core`: `10`, created teams: `6`, default fallback: `3`).
4. Final response published to team respond bus.

## Global Broadcast

- **Toggle mode:** Click the Megaphone icon → header switches to `BROADCAST`.
- **Prefix shortcut:** Type `/all <message>` in Admin mode.
- **API:** `POST /api/v1/swarm/broadcast` with `{"content": "...", "source": "mission-control"}`.

Broadcasts to each team's `swarm.team.<id>.internal.trigger` topic.

## Governance, Triggers & Artifacts

- **Fail-closed default policy (Slice D2):** `core/config/policy.yaml` sets `defaults.default_action: "DENY"` with explicit safe read/chatter and standing-core allowlists; `governance.Engine` (`normalizePolicyAction`) fails closed on unknown actions.
- **Deterministic approval steps (Slice D2):** `action_governance.go` computes deterministic risk/role `approval_steps` instead of placeholder gates, and `Soma.guard` propagates down to every instantiated team.
- **Fail-closed trigger conditions (Slice D1):** `core/internal/triggers/condition.go` fails closed on invalid or missing condition predicates, and `auto_execute` requires `admin`/`owner` RBAC (`auth_rbac.go`).
- **Artifact approval loop:**
  1. Artifact wrapped in `CTSEnvelope` with `TrustScore`.
  2. If `TrustScore < AutoExecuteThreshold` or policy requires approval: Overseer halts and emits `governance_halt` via SSE.
  3. **DeliverablesTray** surfaces pending artifacts for operator review in **GovernanceModal** → Approve & Dispatch or Reject & Rework.

## Symbiotic Seed (Quick Start)

For testing without LLM negotiation:

```bash
curl -X POST http://localhost:8081/api/v1/intent/seed/symbiotic \
  -H 'Content-Type: application/json'
```

Creates a pre-built Gmail + Weather sensor mission with `SensorAgent` instances.

## Bus Topology

| Level | Pattern | Purpose |
| :--- | :--- | :--- |
| Global | `swarm.global.*` | Public, guarded, high-level (user input, broadcast, heartbeat) |
| Team internal | `swarm.team.<id>.internal.*` | Private team chatter (trigger, respond) |
| Team signal | `swarm.team.<id>.signal.*` | Public team outputs |
| Council | `swarm.council.<id>.request` | Personal request-reply (direct addressing) |
| Audit | `swarm.audit.trace` | Enforced logging of all traffic |
