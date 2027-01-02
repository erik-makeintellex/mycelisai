# V8 UI API and Operator Experience Contract
> Navigation: [Project README](../../README.md) | [Architecture Library Index](ARCHITECTURE_LIBRARY_INDEX.md)

Status: canonical V8 operator/UI contract.

This index keeps the current UI/API contract stable and delegates durable detail to:
- [V8 UI Operator Workspace Contract](V8_UI_OPERATOR_WORKSPACE_CONTRACT.md)
- [V8.3 Manifestation Aspect Composition Contract](V8_3_MANIFESTATION_ASPECT_COMPOSITION_CONTRACT.md)
- [V8 UI API Screen Contracts](V8_UI_API_SCREEN_CONTRACTS.md)
- [V8 UI Delivery And Governance Contract](V8_UI_DELIVERY_AND_GOVERNANCE_CONTRACT.md)
- [V8 UI Team Full Test Set](V8_UI_TEAM_FULL_TEST_SET.md)

Compatibility note: [V8 Universal Soma And Context Model PRD](V8_UNIVERSAL_SOMA_AND_CONTEXT_MODEL_PRD.md) defines the next product correction where Soma and Council are universal entities and AI Organizations are governed work contexts.

## 1. Why this document exists

V8 UI must feel like creating and operating an AI Organization, not a generic chat app with architecture labels. This contract protects terminology, source-of-truth layering, screen state, and proof expectations.

The default product experience must feel like creating and operating an AI Organization.

## 2. Canonical terminology

- AI Organization: instantiated operator-visible work context
- Soma: primary operator counterpart and orchestrator
- Team Leads: operational coordinators for focused work
- Advisors/Council: advisory and governance support
- Departments/Specialists: scoped execution structure
- AI Engine Settings: provider and routing controls
- Memory & Continuity: retained knowledge, outputs, identity, and response posture

UI copy should use these terms directly unless a screen is explicitly compatibility/developer-only.

## 3. Product guardrails

### 3.1 Anti-generic-chat rule

The product must not open as a raw assistant shell. First-run creates or explores AI Organizations; re-entry opens the last or selected organization and leads to Soma.

### 3.2 Progressive disclosure rule

The user is not responsible for translating their intentions into the operational language of the system. Soma is responsible for developing a shared understanding of those intentions and manifesting the appropriate capabilities, expertise, organization, and execution necessary to realize them. The interface reveals complexity as it becomes meaningful, rather than demanding that the user understand complexity before they can begin. See [Product Intent](../../INTENT.md).

The default Soma workspace adapts across three states: **Intent formation** (centered directive composer with optional contextual guidance), **Collaborative understanding** (conversation-first with inline contextual activity), and **Governed manifestation** (expanded workspace revealing active agents, teams, approvals, progress, and artifacts alongside conversation). The organization becomes a consequence of purpose rather than a prerequisite for expressing it, with a persistent organizational context selector and collapsible builder/administration navigation available on demand.

### 3.3 Two explicit UX and control layers

Default operator surface:
- create/re-enter AI Organization
- Soma workspace
- intent-driven interaction
- guided teams/groups
- activity, memory, resources, and settings

Default Operator Surface:

Advanced architecture/runtime surface:
- config origin
- inheritance and overrides
- policy/capability posture
- deployment influence
- runtime availability

Advanced Architecture / Runtime Surface:

### 3.4 Source-of-truth layers

The product must keep these layers distinct:
1. guided UI settings
2. bundle/file configuration
3. deployment/env overrides
4. runtime state
5. state and architecture docs

Deployment/env overrides wire runtime endpoints and profiles; they do not replace organization truth. deployment/env overrides must not replace bundle-defined runtime organization truth. advanced UI may explain deployment/env influence, but it must not become a second source of runtime truth.

### 3.5 Primary orchestration flow

```text
User -> Soma -> routing/council -> team leads -> departments/specialists -> reviews/memory/activity -> Soma
```

### 3.6 API normalization rule

Every screen expects normalized envelopes with stable IDs, labels, role/type metadata, loading/error/empty states, and no raw backend leakage.

## 4. Screen and flow contracts

### 4.1 First-run flow

The product must not open into a raw assistant conversation as its primary identity.

### 4.2 Create AI Organization flow

Create ends with an instantiated organization and an Open Soma Workspace action.

### 4.3 Choose template vs empty start

Template and empty-start paths both produce runtime organization truth.

### 4.4 AI Organization home and header contract

The header keeps organization identity, status, and navigation legible.

### 4.5 Soma-primary workspace behavior

Soma owns answers, proposals, execution results, blockers, and recovery.

The dashboard Soma surface and the AI Organization Soma surface use one shared operating model. Intent suggestions live inside Soma: the `Start with Soma` suggestion bar includes `Popular deliverable starters` (`Marketing Launch Kit`, `Playable Puzzle Game`, `Customer Onboarding Kit`, `Interactive KPI Dashboard`, `Product Spec & Wireframe`, `Engineering Task Pack`). Governed confirmation (`POST /api/v1/intent/confirm-action`) materializes multi-file deliverable bundles (`marketing_launch_bundle`, `interactive_game_bundle`, `customer_onboarding_bundle`, `kpi_dashboard_bundle`, `product_wireframe_bundle`, `codex_task_bundle`, plus fallback `deliverables/soma-draft.md`) with `proof.md` and `OutputProofEnvelope` verification. After meaningful actions, the interface shows a causal summary that connects what Soma understood, what teams/tools were coordinated, what outputs were produced, what state changed, and what the user can do next.

### 4.6 Advisor, Department, and Specialist visibility rules

Advisors, Departments, and Specialists stay visible without becoming a flat default chat roster.

### 4.7 Advanced-mode boundaries

Advanced mode exposes inheritance, config origin, groups, resources/MCP, deep memory, runs/bus state, settings, auth, and docs without becoming required for first use.

- **Default Operator Rail (`advancedMode === false`):** Exposes only `Soma Work` (`/dashboard`), `Teams` (`/teams`), `Durable Files` (`/resources`), and `Settings` (`/settings`), while revealing `Activity History` (`/activity`), `Runs` (`/runs`), `Memory & Continuity` (`/memory`), `Groups` (`/groups`), `Deployments` (`/deployments`), `Automations` (`/automations`), `System` (`/system`), and `Docs` (`/docs`) when `advancedMode === true`.
- **Outcome-First Proposal & Activity Disclosure:** Proposal cards highlight plain-English intent, deliverable preview/download cards, and Confirm/Cancel actions while keeping cost, risk badges, capability IDs, tokens, and `run_id` UUIDs behind `[View Proof Details]`. Activity and run events render human-readable sentences (`formatHumanActivityEvent`) and keep raw JSON inside `"View Technical Envelope"`.
- **Calm Operator Views & Live HTML5 Preview (`/resources` and `/system`):** In default mode, `/resources` (`DurableFilesOperatorView`) renders a **Durable Files & Deliverables** browser with Preview/Open/Download, **`Export Bundle`**, and **`Ask Soma to Refine`** inline iteration controls plus a **`Play / Live Preview`** button that mounts a sandboxed `<iframe sandbox="allow-scripts">` so users can interact with HTML5 games, dashboards, and wireframes directly in-app. `/system` renders a calm **System Status Summary Card** with 1-click access to Advanced Diagnostics.
- **Trusted-Memory Arbitration, Promotion, Learning Loops & RBAC:** `GET /api/v1/memory/search` enforces retrieval-time Trusted-Memory Arbitration across `GOVERNED_DOCTRINE`, `PROJECT_MEMORY`, `AGENT_MEMORY`, `SOMA_MEMORY`, and `REFLECTION_MEMORY`, paired with the `/memory` UI layer filter, verification badges, contradiction warnings, and operator promotion/conflict resolution controls (`POST /api/v1/memory/promote` and `POST /api/v1/memory/resolve-conflict` in `MemoryDetailPanel.tsx`). All 4 company starters ship bundle-defined `review` and `learning` loop profiles (`GET /api/v1/organizations/{id}/learning-insights`). Multi-role RBAC (`owner`, `admin`, `operator`, `viewer`) is enforced across settings and mutations, and `0` UI component legacy line-limit caps remain.
- **Durable Projects, Scoped Continuity, Shared Channels & Intent Formation (Slices P1–P4):** Primary sidebar navigation (`ZoneA_Rail.tsx` + `ZoneAProjectsSection.tsx`) is organized around **Workspace** (`/dashboard`), **Projects** (`/projects` + recent context switcher + quick create), **Library** (`/resources`), **Activity** (`/activity`), and collapsible **Manage** (`Playbooks`, `Teams`, `Runs`, `Memory`, `Groups`, `Deployments`, `Automations`, `System`, `Docs`). Selecting a project shows `ActiveProjectBanner` with thread creation/switching (`GET/POST /api/v1/projects/{id}/threads`) and governed shared-channel subscriptions (`ProjectChannelsModal.tsx`, `GET/POST /api/v1/projects/{id}/channels`, `DELETE /api/v1/projects/{id}/channels/{channelId}`), swaps the browser chat scope cleanly to prevent cross-project bleed, preserves configured `assistant_name`, and wires validated `project_id` through `POST /api/v1/chat` and `POST /api/v1/chat/stream` with labeled `[PROJECT CONTEXT]`, subordinate `[PROJECT INSTRUCTIONS]`, `AuthorizeRetrievalOptions`-scoped `[PROJECT KNOWLEDGE]`, and provenance-tagged `[SHARED CHANNEL KNOWLEDGE — EXPLICITLY SUBSCRIBED CHANNELS]` recall derived strictly from server-side active channel subscriptions (`046_projects_foundation`, `048_project_continuity`, `049_project_channel_subscriptions`). Explicit project formation intent in chat routes through governed CE-1 `create_project` proposals (`cognitive_emergent_project.go`, `templates_confirm_action.go`, `cortexStoreProposalExecutionSlice.ts`) returning `data.project` and verified `output_refs` while keeping exploratory prompts in State 2 Collaborative Understanding.

Current screen contract families:
- first-run and organization creation
- AI Organization home/re-entry
- Soma workspace
- direct answer
- proposal/cancel/execute
- teams/groups and retained outputs
- resources/Connected Tools
- memory and activity
- settings and advanced boundaries

See [V8 UI API Screen Contracts](V8_UI_API_SCREEN_CONTRACTS.md).

managed exchange items and artifact schemas remain inspectable. The UI includes inspect-only managed exchange surfaces for Channels, Threads, and Recent Artifacts. It also shows inspect-only trust, sensitivity, and review labels for managed exchange items where they matter operationally. managed exchange security labels stay inspectable in advanced surfaces without leaking forbidden/internal-only security implementation detail into the default Soma-first UX.

## 5. API/UI contract mapping by screen and action

UI-facing routes must normalize:
- `answer`
- `proposal`
- `execution_result`
- `blocker`
- `loading`
- `empty`
- `error`

Backend/API changes require the plan block in [Testing](../TESTING.md#backendapi---ui-target-plan).

## 6. Delivery proof

Use [V8 UI Team Full Test Set](V8_UI_TEAM_FULL_TEST_SET.md) for full browser proof and [Remote User Testing](../REMOTE_USER_TESTING.md) for delivered-topology human walkthroughs.

Minimum product proof covers:
- organization entry/re-entry
- Soma direct answer
- governed proposal cancel/execute
- team/group creation and retained output review
- settings persistence or clear blocker
- activity/audit review
- recovery from dependency failure

## 7. Current boundary

Do not expand this file into another route matrix. Add durable details to the split docs and update this index only when the contract set changes.
