# API Reference — V8.2 / V8.3 Extensions (`v1.3.0`)
> Navigation: [API Reference](API_REFERENCE.md) | [Project README](../README.md) | [Docs Home](README.md)

This companion document covers the **V8.2 / V8.3** endpoints introduced through **`v1.3.0`** (Projects P1–P4, Streaming Chat & Disclosure Policy, Learning Procedures, Dual-Protocol Edge A2A v1.0 & OTel GenAI, Distributed Execution Nodes, AetherRF Station Connector, and Multi-Tenant Forced RLS). Core V7/V8 endpoints remain in [API Reference](API_REFERENCE.md).

## TOC

- [Durable Projects, Threads & Shared Channels (P1–P4)](#durable-projects-threads--shared-channels-p1p4)
- [Streaming Cognitive Chat & Outbound Disclosure Policy](#streaming-cognitive-chat--outbound-disclosure-policy)
- [Governed Learning Procedures (Slice D5)](#governed-learning-procedures-slice-d5)
- [Dual-Protocol Edge: A2A v1.0 & OTel GenAI (Wave 4)](#dual-protocol-edge-a2a-v10--otel-genai-wave-4)
- [Distributed Execution Nodes (Slice D6)](#distributed-execution-nodes-slice-d6)
- [Optional AetherRF Station Connector](#optional-aetherrf-station-connector)
- [Security & Multi-Tenant RLS Summary (Migrations 044–050)](#security--multi-tenant-rls-summary-migrations-044050)

## Durable Projects, Threads & Shared Channels (P1–P4)

All project routes enforce authenticated caller tenant propagation (`ApplySessionTenantTx` + PostgreSQL forced RLS), role-appropriate RBAC (`viewer` read-only `403` on writes), and same-tenant validation on organizations and channels.

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/api/v1/projects` | GET | List tenant-scoped durable projects (`?include_archived=true` optional). |
| `/api/v1/projects` | POST | Create a durable project (`name`, `purpose`, `instructions`, optional same-tenant `organization_id`). |
| `/api/v1/projects/{id}` | GET | Read one authorized project (`404` for missing or cross-tenant IDs). |
| `/api/v1/projects/{id}` | PATCH | Update project `name`, `purpose`, `instructions`, or same-tenant `organization_id`. |
| `/api/v1/projects/{id}/archive` | POST | Non-destructively archive a project while preserving threads, memory, and artifacts. |
| `/api/v1/projects/{id}/threads` | GET | List conversation threads belonging to the project. |
| `/api/v1/projects/{id}/threads` | POST | Create a new thread scoped to the project (`title`). |
| `/api/v1/projects/{id}/channels` | GET | List active Managed Exchange channel subscriptions for the project. |
| `/api/v1/projects/{id}/channels` | POST | Subscribe the project to a same-tenant Managed Exchange channel (`channel_id`). |
| `/api/v1/projects/{id}/channels/{channelId}` | DELETE | Immediately revoke the project's subscription to that shared channel (cuts shared recall immediately without duplicating or deleting channel items). |

- **Intent-Driven Project Formation (P4):** `POST /api/v1/intent/confirm-action` supports `create_project`, persisting confirmed projects through RLS-enforced `projects.Store.Create` and returning `data.project`.
- **Scoped Recall:** Passing `project_id` (and optional `thread_id`) to `POST /api/v1/chat` or `POST /api/v1/chat/stream` validates project ownership server-side, injects labeled subordinate `[PROJECT CONTEXT]` / `[PROJECT INSTRUCTIONS]` / `[PROJECT KNOWLEDGE]`, and derives `AllowedChannelIDs` strictly from active subscriptions.

## Streaming Cognitive Chat & Outbound Disclosure Policy

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/api/v1/chat/stream` | POST (SSE) | Incremental token & mid-stream tool-call streaming over Server-Sent Events (`Ollama` NDJSON and `OpenAI` SSE adapters). Enforces fail-closed `evaluateOutboundDisclosure` before streaming; external disclosure requires `admin`/`owner` with `project_id` unset. |
| `/api/v1/cognitive/infer` | POST | Direct profile-routed inference. Disclosure policy (`OutboundDisclosurePolicy`) is derived strictly server-side (`cognitive_infer.go`); returns `403` when blocked (`IsDisclosureBlocked`) rather than failing over silently to a remote provider. |

## Governed Learning Procedures (Slice D5)

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/api/v1/organizations/{id}/learning-insights` | GET | Read organization learning loop insights and evaluated run outcomes. |
| `/api/v1/organizations/{id}/learning-procedures` | GET | List candidate and promoted learning procedures formed from `LearningCandidate` items. |
| `/api/v1/organizations/{id}/learning-procedures/{procId}/promote` | POST | RBAC-gated promotion of an evaluated learning procedure into durable memory/doctrine. |
| `/api/v1/organizations/{id}/learning-procedures/{procId}/reject` | POST | RBAC-gated rejection of a candidate learning procedure. |

## Dual-Protocol Edge: A2A v1.0 & OTel GenAI (Wave 4)

See [V8.3 Dual-Protocol Edge Contract](architecture-library/V8_3_A2A_AND_OTEL_GENAI_CONTRACT.md).

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/.well-known/agent-card.json` | GET | Dynamic, JWS-signable A2A v1.0 `AgentCard` generated from standing team YAMLs. Fail-closed (`401`) by default unless `MYCELIS_A2A_PUBLIC_CARD=true`. |
| `/api/v1/a2a/rpc` | POST | A2A v1.0 JSON-RPC transport (`A2A-Version: 1.0`) supporting `SendMessage`, `SendStreamingMessage`, `GetTask`, and `SubscribeToTask`. |
| `/api/v1/a2a/messages` | POST | A2A v1.0 HTTP+JSON `SendMessage` inheriting tenant, project, channel, and disclosure boundaries. |
| `/api/v1/a2a/messages:stream` | POST (SSE) | A2A v1.0 HTTP+JSON `SendStreamingMessage` backed by `mission_events` replay. |
| `/api/v1/a2a/tasks/{id}` | GET | Canonical A2A v1.0 task view (`SUBMITTED`, `WORKING`, `INPUT_REQUIRED`, `AUTH_REQUIRED`, `COMPLETED`, `FAILED`, `CANCELED`, `REJECTED`). Also dispatches `{id}:subscribe`. |
| `/api/v1/a2a/tasks/{id}/subscribe` | GET (SSE) | Mid-stream reconnect subscription backed by persisted `mission_events`. |
| `/api/v1/telemetry/genai` | GET | Tenant-scoped view of projected OpenTelemetry GenAI spans (`invoke_agent`, `chat`, `execute_tool`, MCP spans) with strict default payload redaction. |

## Distributed Execution Nodes (Slice D6)

See [V8.2 Slice D6 Distributed Execution Contract](architecture-library/V8_3_DISTRIBUTED_EXECUTION_CONTRACT.md).

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/api/v1/execution-nodes` | GET | List registered remote/edge Execution Nodes visible to the caller's tenant. |
| `/api/v1/execution-nodes` | POST | Register a remote Execution Node (`admin`/`owner` RBAC) with declared capabilities, `LOCAL`/`LEAVES_ORG` boundary posture, and NATS subject binding. |
| `/api/v1/execution-nodes/{id}/heartbeat` | POST | Update node liveness, load metrics, and health state. |
| `/api/v1/execution-nodes/{id}/dispatch` | POST | Idempotently dispatch a capability-allowlisted, boundary-checked execution task to the node over NATS (`TopicExecNode*`). |
| `/api/v1/execution-nodes/{id}` | DELETE | Deregister an Execution Node (`admin`/`owner` RBAC). |

## Optional AetherRF Station Connector

See [AetherRF Station Connector Contract](architecture-library/AETHERRF_CONNECTOR_CONTRACT.md). All routes remain cleanly degraded/informational when `AETHERRF_URL` / `AETHERRF_SECRET` are unconfigured.

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/api/v1/aetherrf/status` | GET | Station reachability, live vs. `simulation` mode label, receiver state, broker scopes, and discussion-model availability. |
| `/api/v1/aetherrf/grants` | POST | Mint a least-privilege short-lived per-agent/run grant (revoked automatically on run completion). |
| `/api/v1/aetherrf/discussions` | POST | Ask the station's own agent (`ask_radio_station`) and return cited sources, marked unsupported claims, and scan proposals (`operate: true` requires explicit approval). |

## Security & Multi-Tenant RLS Summary (Migrations 044–050)

- **Forced PostgreSQL RLS (`ENABLE` + `FORCE ROW LEVEL SECURITY`):** Enforced via `mycelis_tenant_isolation` (`tenant_id = mycelis_current_tenant()`) across operational, organization, conversation, durable execution, memory, budget (`045`), projects (`046`), Managed Exchange (`047`), project threads (`048`), project channel subscriptions (`049`), and artifacts (`050`).
- **Transaction-Local Tenant Propagation (`SEC-02`):** Non-default tenant queries run inside `ApplySessionTenantTx` (`SELECT set_config('app.current_tenant', $1, true)`), with caller tenant ownership checks on runs, timelines, conversations, and artifact downloads.
- **Admin RBAC & Secret Redaction (`SEC-04`):** Cognitive provider/profile/brain policy and governance mutations require `admin`/`owner` when authenticated, and `MediaProviderConfig.AuthKeyEnv` is omitted from JSON serialization (`json:"-"`).
