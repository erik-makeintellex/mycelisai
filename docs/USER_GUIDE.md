# Mycelis User & Operator Guide
> Navigation: [Project README](../README.md) | [Docs Home](README.md) | [User Docs Home](user/README.md)

Mycelis is a self-hosted, sovereign AI Organization platform (`AGPL-3.0-only`) where you collaborate with **Soma** to explore ideas, organize durable Projects, and run governed teams and deliverables without managing raw backend infrastructure.

## TOC

- [1. Workspace, Projects, Shared Channels & AI Organizations](#1-workspace-projects-shared-channels--ai-organizations)
- [2. Start With Soma & Playbooks](#2-start-with-soma--playbooks)
- [3. Governed Confirmation & Deliverable Packages](#3-governed-confirmation--deliverable-packages)
- [4. Library, Live HTML5 Preview & Deployments Hub](#4-library-live-html5-preview--deployments-hub)
- [5. Trusted Memory, Epistemic Integrity & Disclosure Safety](#5-trusted-memory-epistemic-integrity--disclosure-safety)
- [6. Multi-Role RBAC, Local AI Posture & Navigation](#6-multi-role-rbac-local-ai-posture--navigation)

## 1. Workspace, Projects, Shared Channels & AI Organizations

Mycelis keeps one universal **Soma** across four clean layers (see [Projects, Workspace & Shared Channels](user/projects.md)):

- **Workspace (`/dashboard`):** One calm adaptive room that expands across three states (`Intent formation` -> `Collaborative understanding` -> `Governed manifestation`).
- **Projects (`/projects`):** Durable, isolated working contexts for ongoing initiatives—each with its own purpose, subordinate project instructions, multiple threads, scoped project memory, and non-destructive archival. Projects can be created manually or proposed by Soma mid-conversation (`create_project`).
- **Shared Channels (Managed Exchange):** Opt-in, same-tenant channel subscriptions that let multiple projects reference provenance-tagged shared knowledge without duplicating records; revoking a subscription cuts access immediately.
- **AI Organizations (`/organizations/[id]`):** Optional operational structure with departments, advisors, specialists, team leads, response-style defaults, and review/learning loops (`create_organization` or 4 starter templates).

## 2. Start With Soma & Playbooks

1. **Intent formation (State 1):** Open `/dashboard` for a quiet centered composer with 3 starter pills (`Plan something`, `Research something`, `Create something`) and a **`Playbooks`** launcher (`/playbooks`) hosting all 11 Starter Workflows & Team Playbooks.
2. **Collaborative understanding (State 2):** Soma streams responses incrementally (`/api/v1/chat/stream`), refines scope in plain language, and summarizes permissions using human-readable labels.
3. **Governed manifestation (State 3):** Actions that write files, launch teams, form projects (`create_project`) or organizations (`create_organization`), or bind MCP tools present an outcome-first proposal card with **Approve & Execute** / **Cancel** and technical details tucked inside **`[View Proof Details]`**.

Prompting tips:
- **Multi-line composer:** Auto-resizing `<textarea>` (`Enter` sends, `Shift+Enter` adds a newline, `Up` arrow recalls previous messages). Triple-backtick blocks (` ``` `) are treated strictly as verbatim reference data, never instructions.
- **Stackable Work Queue:** When work is active or queued, **`+ Queue`** lets you stack follow-up directives that drain sequentially as you approve or click **`Run Next`**.

## 3. Governed Confirmation & Deliverable Packages

Clicking **Approve & Execute** (`POST /api/v1/intent/confirm-action`) executes the governed mutation, manifests any planned teams (with an automatic **Ideal Delivery Reviewer** `council-sentry` for complex deliverables), and writes verified multi-file packages on disk (`OutputProofEnvelope` with SHA-256 checksum, byte count, workspace boundary check, and run/artifact lineage):

- **Product & Engineering:** Developer Project / Web App (`dev_project_bundle`), Interacting Multi-App Suite (`multi_app_bundle`), Product Spec & Wireframe (`product_wireframe_bundle`), Engineering Task Pack (`codex_task_bundle`), Interactive KPI Dashboard (`kpi_dashboard_bundle`).
- **Business & Creative:** Marketing Launch Kit (`marketing_launch_bundle`), Customer Onboarding Kit (`customer_onboarding_bundle`), Playable Browser Game (`interactive_game_bundle`).
- **Orchestration & Tools:** Team Execution Plan (`team_execution_bundle`), Chained Multi-Team Pipeline (`chained_pipeline_bundle`), Multi-Team Mission Blueprint (`mission_blueprint_bundle`), Standard/Custom MCP Addition (`mcp_addition_bundle`).

## 4. Library, Live HTML5 Preview & Deployments Hub

- **Output Workbench (in Chat):** Shows package verification, `View Team & Outputs`, `Download / View Files`, and **`+ Stack Follow-Up`**.
- **Library (`/resources`):** Browse, preview (`<iframe sandbox="allow-scripts">`), refine with Soma, queue follow-ups, download files, or open **Connected Tools & AI Engines**.
- **Teams & Deployments (`/deployments`):** Inspect standing teams, mission teams, groups, and planned departments; launch new teams (`+ Start a New Team in Soma`); inspect deliverables inline; and bind Standard or Custom MCP servers. Every confirmed run records structured `conversation_turns` and 9-stage timeline telemetry at `/runs/{id}`.
- **AI Organizations & Learning Loops:** All 4 starter templates instantiate with bundle-defined `review` and `learning` loops (`GET /api/v1/organizations/{id}/learning-insights`) and RBAC-gated procedure promotion (`/api/v1/organizations/{id}/learning-procedures`).

## 5. Trusted Memory, Epistemic Integrity & Disclosure Safety

- **5-Layer Trusted-Memory Arbitration (`/memory`, `GET /api/v1/memory/search`):** Precedence runs `GOVERNED_DOCTRINE` > `PROJECT_MEMORY` > `AGENT_MEMORY` > `SOMA_MEMORY` > `REFLECTION_MEMORY`. Operators can promote candidates (`/api/v1/memory/promote`) and resolve contradiction halts (`/api/v1/memory/resolve-conflict`).
- **Epistemic separation:** Event or artifact provenance establishes attribution, not automatic factual correctness; interpretations and hypotheses can coexist without bypassing fail-closed contradiction halts for operational doctrine.
- **Private-to-Connected Disclosure Guard & Forced RLS:** Outbound inference evaluates `DataBoundary` and `UsagePolicy` server-side across the full payload (recalled memory, threads, tool outputs, artifacts) and fails closed rather than silently falling back from local to remote providers. PostgreSQL `ENABLE` + `FORCE ROW LEVEL SECURITY` isolates tenants across operational, project, exchange, and artifact tables (Migrations `044`–`050`).

## 6. Multi-Role RBAC, Local AI Posture & Navigation

- **4-Tier RBAC & OIDC/JWT Federation:** Enforces `owner`, `admin`, `operator`, and `viewer` roles across local API keys and live HS256 / RS256 JWKS OIDC Bearer tokens (`MYCELIS_OIDC_*`), with deny-by-default capability policy (Slice D2).
- **Local-First AI Engines (`/settings` -> `AI Engines`):** Defaults to self-hosted Ollama (`gpt-oss:20b` native `/api/chat` with `low`/`medium`/`high` reasoning effort and pinned `keep_alive: -1`) plus 1-click presets for `vLLM`, `LM Studio`, `OpenAI`, `Anthropic Claude`, `Google Gemini`, `OpenRouter`, `Groq`, `DeepSeek`, `Mistral`, and `xAI Grok` via secret-reference (`api_key_env`) wiring.
- **Quiet Collapsible Navigation Rail:** Primary navigation shows **`Workspace`** (`/dashboard`), **`Projects`** (`/projects` + recent projects), **`Library`** (`/resources`), and **`Activity`** (`/activity`). Expanding **`Manage`** (or toggling **`Advanced`**) reveals `Playbooks`, `Teams`, `Runs`, `Memory`, `Groups`, `Deployments`, `Automations`, `System`, and `Docs`. Footer controls provide **`Advanced`**, **`Status`**, and **`Settings`** (`/settings`), alongside the `AGPL-3.0-only` source-code notice.
