# Mycelis Cortex - Frontend Specification
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md)

> Load this doc when: working on Next.js routes, React components, Zustand state, UI/API integration, or frontend delivery gates.
>
> Related:
> [Overview](OVERVIEW.md) |
> [Backend](BACKEND.md) |
> [Operations](OPERATIONS.md) |
> [UI Target + Transaction Contract](UI_TARGET_AND_TRANSACTION_CONTRACT_V7.md)

> Baseline source of truth for this document:
> code-audited against `interface/app/**`, `interface/components/**`, `interface/store/useCortexStore.ts`,
> `core/internal/server/admin.go`, and `core/cmd/server/main.go` on 2027-01-02 (`v1.3.0`).

---

## 1. Current Stack

| Component | Version | Notes |
| --- | --- | --- |
| Next.js | 16.1.6 | App Router, Turbopack |
| React | 19.2.3 | Client components for stateful/interactive surfaces |
| Tailwind CSS | v4 | Cortex tokenized theme (`aero-light` default, `midnight-cortex` alternate) |
| Zustand | 5.0.11 | Single shared app store |
| Vitest | 4.0.18 | Unit/component/store tests |
| Playwright | 1.65.1 | Browser e2e and live-backend checks |

---

## 2. Shell Architecture

Primary app layout is implemented in `interface/app/(app)/layout.tsx` and `interface/components/shell/ShellLayout.tsx`.

Default operator navigation (`ZoneA_Rail.tsx`, collapsible sidebar):
- primary links: `Workspace` (`/dashboard`), `Projects` (`/projects` + recent projects via `ZoneAProjectsSection.tsx`), `Library` (`/resources`), `Activity` (`/activity`), plus conditional active `Organization` (`/organizations/[id]`) when an AI Organization is remembered
- collapsible `Manage` rail section (`Playbooks`, `Teams`, `Runs`, `Memory`, `Groups`, `Deployments`, `Automations`, `System`, `Docs`)
- footer controls: `Advanced` mode toggle, `Status` drawer trigger (lazy-loaded via `next/dynamic`), and `Settings` (`/settings`), plus `AGPL-3.0-only` source-code link

| Shell area | Component | Purpose |
| --- | --- | --- |
| Rail | `ZoneA_Rail.tsx` + `ZoneAProjectsSection.tsx` | Quiet single-line navigation (`Workspace / Projects / Library / Activity`), collapsible `Manage` section, footer `Advanced`/`Status`/`Settings` |
| Main workspace container | `ZoneB_Workspace.tsx` | Hosts route content |
| Adaptive executive workspace | `SomaOperatingSurface.tsx` + `workspaceState.ts` + `SomaManifestationPanel.tsx` + `ActiveProjectBanner.tsx` | Calm 3-state executive workspace (borderless State 1 with 3 starter pills, active project/thread/channel banner, composable manifestation cards) |
| Multi-line intent input | `SomaIntentInput.tsx`, `MissionControlAdvancedInput.tsx` | Multi-line `<textarea>` input with `Up`-arrow message recall and triple-backtick quote wrapping |
| Plain-language permissions | `permissionLabels.ts` | Translates RBAC/policy/governance tiers into operator-readable labels |
| Global degraded feedback | `DegradedModeBanner.tsx` | Recovery-oriented degraded state messaging |
| Global status inspector | `StatusDrawer.tsx` (lazy-loaded) | Unified service/chat failure diagnostics (20s visibility-aware health polling) |

Implementation note:
- governed approval review is store-driven through `GovernanceModal.tsx` in advanced workspace contexts, not a legacy shell side rail
- stream/telemetry surfaces are route-local, with `NatsWaterfall.tsx` and `SignalDetailDrawer.tsx` carrying the active advanced inspection path
- Soma chat renders returned artifacts inline (images, audio, video, charts, code, documents); governed proposals surface execution cadence and team NATS lane binding

---

## 3. Full GUI Route Set

Current `page.tsx` route count: `21`.

### 3.1 Primary workflow routes

| Route | Source | Primary surface |
| --- | --- | --- |
| `/` | `app/(marketing)/page.tsx` | Product landing |
| `/dashboard` | `app/(app)/dashboard/page.tsx` | Universal `Workspace` 3-state executive canvas, active project banner, and AI Organization entry |
| `/projects` | `app/(app)/projects/page.tsx` | Durable Projects management, threads, archival, and `ProjectChannelsModal` shared-channel subscriptions |
| `/organizations/[id]` | `app/(app)/organizations/[id]/page.tsx` | Soma-primary AI Organization workspace |
| `/playbooks` | `app/(app)/playbooks/page.tsx` | Reusable playbooks and workflow templates |
| `/deployments` | `app/(app)/deployments/page.tsx` | Team roster, deployed leads, and specialization hub |
| `/teams` | `app/(app)/teams/page.tsx` | Teams entrypoint redirecting/routing to `/deployments` |
| `/teams/create` | `app/(app)/teams/create/page.tsx` | Guided team-creation workflow with Soma handoff |
| `/automations` | `app/(app)/automations/page.tsx` | Automation hub (`active`, `triggers`, `approvals`, `teams`, `wiring`) |
| `/resources` | `app/(app)/resources/page.tsx` | `Durable Files` + Advanced resources hub (7 tabs) |
| `/memory` | `app/(app)/memory/page.tsx` | Advanced memory explorer |
| `/docs` | `app/(app)/docs/page.tsx` | In-app markdown docs browser (`docsManifest.ts`, includes `product-intent`) |
| `/system` | `app/(app)/system/page.tsx` | Advanced diagnostics and quick checks |
| `/settings` | `app/(app)/settings/page.tsx` | Profile, mission profiles, people/access, auth, and advanced setup (6 tabs) |

### 3.2 Execution, inspection, and access routes

| Route | Source | Primary surface |
| --- | --- | --- |
| `/groups` | `app/(app)/groups/page.tsx` | Advanced group operations |
| `/activity` | `app/(app)/activity/page.tsx` | Unified operator activity feed |
| `/runs` | `app/(app)/runs/page.tsx` | Run list and status summary |
| `/runs/[id]` | `app/(app)/runs/[id]/page.tsx` | Run conversation and events tabs |
| `/runs/[id]/chain` | `app/(app)/runs/[id]/chain/page.tsx` | Causal execution chain inspector |
| `/missions/[id]/teams` | `app/(app)/missions/[id]/teams/page.tsx` | Mission team actuation view |
| `/access-denied` | `app/(app)/access-denied/page.tsx` | Role/RBAC access-denied posture screen |

### 3.3 Next.js App Router API handlers

| Route | Source | Purpose |
| --- | --- | --- |
| `/docs-api` | `app/docs-api/route.ts` | Docs manifest for in-app browser |
| `/docs-api/[slug]` | `app/docs-api/[slug]/route.ts` | Slug-validated doc content |
| `/api/chat` | `app/(app)/api/chat/route.ts` | Secondary proxy path to `/api/v1/chat` |
| `/api/v1/chat` | `app/api/v1/chat/route.ts` | Long-timeout proxy handler for Soma chat |
| `/api/v1/council/[member]/chat` | `app/api/v1/council/[member]/chat/route.ts` | Long-timeout proxy handler for direct council chat |

---

## 4. GUI Surface Inventory

Component files under `interface/components`: `208` (`.tsx` and `.ts`) across `28` folders, covering `dashboard/` (Soma 3-state workspace, intent input, manifestation panel, mission-control chat), `workspace/`, `settings/` (including RBAC/auth and 8 Web Agentry presets), `automations/`, `shell/` (`ZoneA_Rail`, `ZoneB_Workspace`, `StatusDrawer`, `DegradedModeBanner`), `teams/`, `runs/`, `memory/`, `resources/`, `playbooks/`, `wiring/`, `catalogue/`, `matrix/`, `organization/`, `stream/`, `system/`, and shared utility modules (`permissionLabels.ts`, `workspaceState.ts`).

---

## 5. Tab and Navigation Model

| Surface | Tabs / modes | Notes |
| --- | --- | --- |
| `/automations` | `active`, `triggers`, `approvals`, `teams`, `wiring` | `teams` and `wiring` are advanced-mode gated |
| `/deployments` (`/teams`) | direct route + `/teams/create` | Team roster, lead-entry hub, and guided team creation |
| `/resources` | `deliverables`, `tools`, `exchange`, `deployment-context`, `workspace`, `engines`, `roles` | `Durable Files` + 7 Advanced resource tabs |
| `/system` | `health`, `nats`, `database`, `services` | Advanced diagnostics |
| `/settings` | `profile`, `profiles`, `users`, `auth`, `engines`, `tools` | 6 tabs: preferences, access/RBAC, OIDC/key auth, and optional advanced setup |
| `/runs/[id]` | `conversation`, `events` + `/runs/[id]/chain` | Split run investigation and causal chain view |

Navigation policy:
- Default operator rail centers on `Workspace`, `Projects`, `Library`, `Activity`, and active `Organization`; `Manage` collapses `Playbooks`, `Teams`, `Runs`, `Memory`, `Groups`, `Deployments`, `Automations`, `System`, and `Docs` while `Advanced`, `Status`, and `Settings` anchor the rail footer.
- Retired legacy V7 redirect routes (`/wiring`, `/architect`, `/catalogue`, `/marketplace`, `/approvals`, `/telemetry`, `/matrix`, `/settings/brain`, `/settings/tools`) have been removed; use the canonical routes and tabs above.

---

## 6. GUI -> API Contract Map

Frontend API traffic primarily originates from:
- the composed Zustand entrypoint in `interface/store/useCortexStore.ts`
- slice modules under `interface/store/cortexStore*Slice.ts`
- route-level pages in `interface/app/(app)/**`
- targeted feature components (memory, matrix, teams, dashboard)

### 6.1 Core interaction and orchestration

| Capability | Frontend endpoint | Backend route owner |
| --- | --- | --- |
| Soma chat & streaming | `POST /api/v1/chat`, `POST /api/v1/chat/stream` | `AdminServer.HandleChat`, `HandleChatStream` |
| Projects, threads & shared channels | `/api/v1/projects*`, `/api/v1/projects/{id}/{threads,channels}` | `projects.go`, `project_subscriptions.go` |
| Direct council chat | `POST /api/v1/council/{member}/chat` | `AdminServer.HandleCouncilChat` |
| Council members | `GET /api/v1/council/members` | `AdminServer.HandleListCouncilMembers` |
| Intent negotiate/commit | `POST /api/v1/intent/negotiate`, `POST /api/v1/intent/commit` | `AdminServer` intent handlers |
| Confirm action | `POST /api/v1/intent/confirm-action` | `AdminServer.HandleConfirmAction` |

### 6.2 Operations and observability

| Capability | Frontend endpoint | Backend route owner |
| --- | --- | --- |
| Stream events | `GET /api/v1/stream` (EventSource) | `signal.StreamHandler` |
| Services status | `GET /api/v1/services/status` | `AdminServer.HandleServicesStatus` |
| Telemetry | `GET /api/v1/telemetry/compute` | `AdminServer.HandleTelemetry` |
| Runs list/events | `GET /api/v1/runs`, `GET /api/v1/runs/{id}/events` | `AdminServer` run handlers |
| Run conversation/interject | `GET /api/v1/runs/{id}/conversation`, `POST /api/v1/runs/{id}/interject` | conversation handlers |

### 6.3 Governance, teams, memory, and capabilities

| Capability | Frontend endpoint | Backend route owner |
| --- | --- | --- |
| Governance policy/pending/resolve | `/api/v1/governance/*` | governance handlers |
| Team/group surfaces | `/api/v1/teams`, `/api/v1/teams/detail`, `/api/v1/groups*` | identity and groups handlers |
| Memory | `/api/v1/memory/search`, `/api/v1/memory/sitreps`, `/api/v1/memory/stream` | memory handlers |
| Brains/providers | `/api/v1/brains*`, `/api/v1/cognitive/*` | brains + cognitive handlers |
| MCP | `/api/v1/mcp/servers*`, `/api/v1/mcp/library*`, `/api/v1/mcp/tools` | mcp handlers |
| Triggers/proposals/catalogue/artifacts | `/api/v1/triggers*`, `/api/v1/proposals*`, `/api/v1/catalogue/agents*`, `/api/v1/artifacts*` | corresponding domain handlers |

### 6.4 Route ownership notes

| Endpoint | Ownership note |
| --- | --- |
| `POST /api/v1/swarm/broadcast` | wired directly in `core/cmd/server/main.go` via `soma.HandleBroadcast` |
| `POST /api/v1/mcp/install` | intentionally returns `403`; the shipped UI now routes installs through the curated library flow at `/api/v1/mcp/library/install` |

---

## 7. State Orchestration Standard

All shared app state is composed through `interface/store/useCortexStore.ts`, with behavior split across bounded slice modules under `interface/store/`.

Rules:
1. execution-facing flows must classify terminal states as `answer`, `proposal`, `execution_result`, or `blocker`
2. Workspace defaults to Soma (`/api/v1/chat`) and only routes to direct council endpoint when user targeting demands it
3. stream and service health must feed shared status/failure models used by banner, drawer, and chat blockers
4. new UI flows must map API effects and failure affordances in `UI_TARGET_AND_TRANSACTION_CONTRACT_V7.md`
5. shared store helpers that carry graph/proposal/persistence behavior live in focused modules such as `interface/store/cortexStoreUtils.ts` and require direct test coverage (`interface/__tests__/store/cortexStoreUtils.test.ts`)

---

## 8. V8.2 / V8.3 Delivery Status (`v1.3.0`)

| Workstream | Current state | Status |
| --- | --- | --- |
| Adaptive executive workspace, RBAC & capability gates (`Slice C`–`D4`) | 3-state `SomaOperatingSurface`, `SomaManifestationPanel`, 4-tier RBAC + OIDC, enterprise users/audit, fail-closed triggers & capability policy | `COMPLETE` |
| Kernel hardening Waves 1–4, Slice D5–D6 & Security (`SEC-01`–`SEC-05`) | Durable step journal/replay, sandboxes/budgets, SSE streaming, A2A v1.0 & OTel GenAI, distributed nodes, forced RLS (`044`–`050`) | `COMPLETE` |
| Intent-First Projects (`P1`–`P4`) & Calm Initial UI (`v1.3.0`) | `/projects`, `cortexStoreProjects*` slices, isolated threads, `ProjectChannelsModal`, `create_project` proposals, lazy drawers & quiet State 1 home | `COMPLETE` |
| Full-App UX & Information Architecture Convergence | 16-route Midnight Cortex visual audit complete; unified context switcher & operator surface polish awaiting approval | `IN_REVIEW` |

---

## 9. Testing Alignment For GUI Delivery

Current baseline references live in `docs/TESTING.md`.

Required proof for UI-affecting changes:
1. Vitest component/store tests (`uv run inv interface.test`) for affected terminal states and failure behavior
2. production build and typecheck (`uv run inv interface.typecheck`, `uv run inv interface.build`)
3. Playwright flow proof (Playwright `1.65.1`) for user-critical paths (Workspace, Projects, Playbooks, Deployments/Teams, Automations, Settings, degraded/recovery)
4. live-backend Playwright proof when proxy/back-end contract is touched

---

## 10. Implementation Guardrails

1. Do not add new UI flows without explicit terminal-state mapping (`answer`, `proposal`, `execution_result`, `blocker`).
2. Do not introduce new API calls before confirming handler ownership in backend routes (`core/internal/server/**`) and updating `docs/API_REFERENCE.md`.
3. Keep `interface/lib/docsManifest.ts` in sync for any new authoritative architecture, intent, or user document.
4. Keep touched files under 300 lines (`uv run inv quality.max-lines --limit 300`) and use `uv run inv ...` for all task/test gates.
