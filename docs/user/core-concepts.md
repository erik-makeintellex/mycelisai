# Core Concepts
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md)

> Plain-language glossary for the terms you see in Workspace, Automations, Resources, and System.

---

## Soma

Soma is your executive orchestrator in a **three-state adaptive workspace** (`Intent formation` -> `Collaborative understanding` -> `Governed manifestation`). Every Workspace message goes to Soma first and receives **plain-language** responses paired with human-readable permission labels.

Soma can:
- reason through your request (ReAct loop, up to 10 iterations), stream incremental tokens, execute concurrent read-only tools, consult council specialists, and invoke governed internal or MCP tools
- return a direct answer, a governed proposal, form a durable Project (`create_project`), or form an emergent AI Organization (`create_organization`, surfaced in State 3 **Formed Organizations**)
- launch any of the Starter Workflows & Team Playbooks from **`Playbooks`** (`/playbooks`), generate inline images, and execute root-admin configuration across providers, policies, MCP, profiles, groups, and runtime settings

Workspace opens with Soma active and the live stream started automatically. You can rename Soma from `Settings -> Profile -> Assistant Name`, organize ongoing initiatives into isolated **Projects** (`/projects`) with optional **Shared Channels** (see [Projects, Workspace & Shared Channels](projects.md)), and configure organization-wide output-model routing (`single_model` or `detected_output_types`).

---

## Creating an AI Organization

The organization setup page offers four company starters, each with its own approval posture, so you pick the one that matches how cautious your organization should be by default:

| Starter | Who approves what | Team size |
|---------|--------------------|-----------|
| **Client delivery studio** | Every external send is held for your approval before anything leaves the organization | Delivery lead + Reviewer |
| **Product delivery team** | Proposed changes are built and verified with proof, then wait for your approval before deploy/write | Product lead, Builder, Verifier |
| **Operations desk** | Bounded read-only checks run on their own; anything that changes state (config, firmware, a runbook) waits for approval | Ops lead, Runbook operator, Monitor |
| **Governed enterprise program** | Every mutation is a proposal with proof, fully audited, and only local AI engines are used | Program lead, Analyst, Compliance reviewer |

Every starter retains its outputs with proof (see [Using Soma Chat](soma-chat.md#reading-responses)) and starts at a small team size (up to 3 members) rather than provisioning a large org up front. Unavailable starters are shown disabled with the reason (for example, a missing approval-policy group).

Selecting a starter prefills the organization name and purpose from a sample and copies its approval posture, audit level, and output-proof requirement onto the new organization. Departments start **planned**, not staffed — Soma proposes launching a department's team when the work needs it, and you approve that launch like any other governed mutation.

When you open an organization created from a starter for the first time, its home page opens with a short quoted line from Soma introducing the organization, followed by a one-line delivery summary (who has to approve what, whether finished work is kept with proof, and the team-size limit) and a note that departments are planned and Soma will propose launching teams for you to approve. Organizations created empty, or created before this feature existed, open exactly as before — no intro or summary line.

Advanced mode adds a fifth kind of starter: a **Custom** template, badged as such on its card. It is a file or bundle starter that an operator cloned and adjusted through a starter card's "View config" action (see [Clone and apply config](deployments.md#clone-and-apply-config-advanced)); it behaves like any other starter to pick from, but its configuration came from an operator edit instead of a shipped file.

---

## Team Leads

Created teams are entered through a focused lead counterpart, not through a generic shared chat bucket.

Team Leads:
- own the immediate lane context for that team
- work from scoped team memory and delivery context first
- can coordinate back through Soma when broader organization context, RAG retrieval, or cross-team direction is needed
- inherit the organization's default output model unless the admin has enabled detected output-type routing for planning, research, code, or vision work

Use Soma at the root workspace when you want to:
- create or manage teams
- reshape organization structure
- coordinate across multiple teams

Use a Team Lead workspace when you want to:
- work inside one team lane
- review that lane's inputs, deliveries, and agent roster
- keep interaction focused before escalating back to Soma

Use `Teams` (clicking `Teams` in the primary rail redirects `/teams` to `/deployments`) when you want to:
- review standing teams, mission teams, groups, and planned departments in one live hub
- open a specific lead workspace or preview retained team deliverables inline
- define reusable member templates or enter guided team creation at `/teams/create` (which can launch a temporary workflow group directly)

---

## Council

The council is a standing specialist set that Soma can consult:

| Member | Focus |
|--------|-------|
| Architect | system design and planning |
| Coder | implementation and debugging |
| Creative | writing and ideation |
| Sentry | security and risk review |

Consultations appear as Delegation Trace cards below Soma replies.
If you want direct specialist output, use the `Direct` selector in the chat header.

---

## Mission

A mission is a defined work objective and execution plan.
It is the "what" to execute.

---

## Run

A run is one concrete execution instance of a mission, with a unique `run_id`.
Runs are the audit anchor for:
- timeline events
- trigger chains
- artifacts

Mission : Run = definition : execution instance.

---

## Proposal & Capability Policy

When your request requires mutation (files, teams, emergent organizations, schedules, or external actions), Soma returns a governed proposal block with **human-readable permission labels**, intended action, tool path, risk context, and explicit **Approve & Execute** / **Cancel** controls. No mutation executes until confirmed.

Under **Slice D2 deny-by-default capability enforcement**, teams and agents can invoke only capabilities explicitly allowed by their policy and manifest, and governed mutations route through deterministic risk/role-aware approval steps (`operator_review`, `team_lead_approval`, `admin_approval`, `owner_approval`).

---

## AI Engine / Provider

An AI engine is a curated model-provider posture used by the product.
Role routing is managed through AI engines and mission profiles.

For AI Organizations, admins can also assign output models by delivery type:
- `single_model`: one default model for all team members
- `detected_output_types`: a shared default plus specialized models for general text, research and reasoning, code generation, and vision analysis

Current self-hosted starting points in the product:
- `gpt-oss:20b` (Ollama native `/api/chat`, `low`/`medium`/`high` effort routing, pinned `keep_alive: -1`) as the primary local planning and tool-calling default on 16 GB+ VRAM hosts
- `Qwen3 8B` for lightweight general text delivery
- `Llama 3.1 8B` for research and reasoning
- `Qwen2.5 Coder 7B` for code generation
- `LLaVA 7B` for vision analysis

The model inventory can include several models on the same Ollama, vLLM, or LM Studio host. When the admin has not pinned a model for a requested output, Soma should prefer installed self-hosted models that match the detected output type, use larger local candidates such as `Qwen3 14B`, `Qwen2.5 Coder 14B`, or `DeepSeek Coder V2 16B` when the host and latency budget fit, and ask the owner/admin before running a model-behavior review or changing the saved routing policy.

Ollama text and vision models do not automatically mean image or voice generation is configured. Soma can use them to plan prompts, write website/code artifacts, or critique images; actual pixel/audio output needs the configured media engine.

Primary management surfaces:
- `Resources -> AI Engines` (Advanced mode)
- `Settings -> Profiles`
- `AI Organization -> AI Engine Settings`

---

## Event

Every important step emits a structured event.
Events are persisted and used to build run timelines and causal traces.

Common examples:
- `mission.started`
- `tool.invoked`
- `tool.completed`
- `tool.failed`
- `mission.completed`
- `mission.failed`

---

## Operational Status UX

Current Mycelis (`V8.2`) includes global operator-recovery UX:

- **Degraded Mode Banner**: appears when critical subsystems degrade (`Retry`, `Open Status`, and `Switch to Soma` when off the Soma route)
- **Status Drawer**: global health panel with council reachability and service health (footer `Status` trigger)
- **Structured Council Error Card**: retry/reroute/copy diagnostics inline in chat
- **Focus Mode (`F`)**: collapse ops panel while keeping critical status strip
- **System Checks**: run targeted checks and copy diagnostics from `/system`

---

## Manage Section & Advanced Mode

Default Operator Mode keeps the left rail calm (`Workspace`, `Projects`, `Library`, `Activity`, plus footer `Advanced`, `Status`, and `Settings`). Expanding the collapsible **`Manage`** rail (or toggling `Advanced: On/Off` in the rail footer) reveals deeper operational surfaces:
- `Playbooks`, `Teams`, `Runs`, `Memory`, `Groups`, `Deployments`, `Automations` (including Workflow Builder), `System`, and `Docs`
- Workspace telemetry and live team activity stream (lazy-loaded and hidden in default mode to keep the State 1 canvas clean)

---

## Users and Groups

`Settings -> People & Access` provides:
- user management elements (role, remote-provider allowance, active/disabled state)
- environment ownership, identity posture, and shared-Soma governance posture
- deploy-owned edition/auth fields as read-only release posture unless the current edition enables management actions

See [Settings And Access](settings-access.md) for the current operator contract around Profile, People & Access, Auth Providers, connected-tool boundaries, and access-denied recovery.

Collaboration groups now have their own dedicated workflow surface:
- `Groups` for standing and temporary group creation, plus archived temporary-group review after closure
- compact group selection in a left rail, with the selected group's data, config posture, broadcast/review workflow, and retained outputs shown in the main panes
- focused group review, broadcast while active, output/contributing-lead summaries, and retained output visibility after archive
- quick entry into the attached team-lead lanes

The root Soma home also includes a filtered live interaction stream:
- review active team output from the admin surface
- filter by multiple teams
- filter by available activity aspects such as status, results, artifacts, tools, governance, and errors

---

## Trust Score and Governance

Agent outputs include trust context.
Lower-trust mutation paths are routed to approvals instead of auto-executed.

See:
- `Automations -> Approvals`
- `docs/user/governance-trust.md`

---

## NATS

NATS is the internal event spine and signaling bus.
Agents, triggers, runtime health, and mission events all depend on it.

If NATS degrades, UI enters degraded mode and offers recovery actions.

---

## Connected Tools

Connected tools extend agent capabilities (filesystem, fetch, memory, etc.).

Primary surfaces:
- `Resources -> Connected Tools` for server/tool visibility and install flows
- `Workspace` for actual tool usage via agent execution

Current baseline profile:
- curated library installs are the supported default path
- `filesystem` and `fetch` are common curated entries, not assumed bootstrap defaults in supported runtime lanes
- `memory` is curated install and remains distinct from Mycelis-governed memory/context layers
- `artifact-renderer` remains planned

---

## Standardized Resource API Contract

Mycelis resource surfaces are converging on one API envelope pattern:
- payloads may arrive as either `{ ok, data, error }` or raw data
- UI store/actions normalize both into typed state before rendering
- component-level parsing is minimized so new channels can reuse the same contract

Why this matters:
- adding new AI resource channels (tools, services, hardware, future RAG paths) does not require bespoke parsing logic per screen
- degraded/error behavior stays consistent across Workspace, Resources, and System surfaces

---

## Current UI Reliability Baseline

The in-app docs and UI now assume these interaction guarantees:
1. no dead-end empty states on Automations
2. structured council error recovery in chat
3. global degraded visibility from any page
4. quick diagnostic checks directly from `/system`
