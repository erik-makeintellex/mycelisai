# Mycelis V8.3 — Security Review & Current Target Delivery Assessment

> Date: 2027-01-02
> Audited Branches: `dev` (`21a15333`, post-PR #24 Wave 4) | `main` (`437b6cee`, post-PR #22)
> Live Cluster Baseline: Rancher Desktop Helm Revision 20 (`v1.2.7-2871289e`, Migrations `001`–`048`)
> Reviewer Posture: Adversarial code-and-contract verification (direct inspection of `core/`, `interface/`, `charts/`, and `tests/`; claims in state docs verified against source)

## Table of Contents

<!-- toc -->
- [1. Executive Decision Summary](#1-executive-decision-summary)
- [2. Current Target Delivery State (Evidence-Backed)](#2-current-target-delivery-state-evidence-backed)
- [3. Security Findings Matrix (Prioritized)](#3-security-findings-matrix-prioritized)
- [4. Detailed Finding Analysis & Remediation Specs](#4-detailed-finding-analysis--remediation-specs)
- [5. Verified Hardened Controls](#5-verified-hardened-controls)
- [6. Recommended Pre-Multi-Tenant Remediation Slice](#6-recommended-pre-multi-tenant-remediation-slice)
<!-- /toc -->

## 1. Executive Decision Summary

- **Single-Tenant Self-Hosted Posture (`READY` with 2 fast fixes):** Core local-first operation, bearer/OIDC auth, deny-by-default capability governance, Tier 2 container sandboxes, AGPL-3.0 compliance, and OTel GenAI default redaction are solid and verified by automated suites. However, **`SEC-01` (`HIGH`)** and **`SEC-05` (`MEDIUM`)** allow an authenticated `operator` to self-declare `authorized_external: true` on `/api/v1/cognitive/infer` and `/api/v1/chat/stream`, bypassing external disclosure policy, and **`SEC-04` (`MEDIUM`)** lets an `operator` mutate global provider/governance policy.
- **Multi-Tenant Enterprise Posture (`BLOCKED` until `SEC-02` + `SEC-03` land):** Forced PostgreSQL RLS is enforced end-to-end on `projects`, `project_threads`, `project_channel_subscriptions`, and `exchange_*` via `ApplySessionTenantTx`, but legacy operational stores (`runs`, `events`, `conversations`, `organizations`, `memory/service_vectors`) do not yet pin `app.current_tenant` per transaction, `runs.go`/`conversations.go` do not enforce caller `TenantID`, and `artifacts` has no `tenant_id` or RLS.
- **Live Cluster Parity:** Rancher Desktop runs `v1.2.7-2871289e` (Migrations `001`–`048`); `dev` (`21a15333`) is ahead by **PR #23 (Slice P3 + Migration `049`)** and **PR #24 (Wave 4)**.

## 2. Current Target Delivery State (Evidence-Backed)

| Track / Slice | Git Status (`dev` `21a15333`) | Deployed (`v1.2.7-2871289e`) | Security Posture |
| :--- | :---: | :---: | :--- |
| **V8.2 Slices D1–D5** (Triggers, Deny-by-Default, Rollbacks, Identity, Learning + Epistemic) | `MERGED` (`main` + `dev`) | `LIVE` | Hardened; `SEC-04` admin RBAC gap on policy/provider mutations |
| **Priority D — PostgreSQL Forced RLS & Pre-Retrieval Scoping (`044`)** | `MERGED` (`main` + `dev`) | `LIVE` (`044` applied) | DB RLS active; `SEC-02` Go-layer `ApplySessionTenantTx` gap on legacy stores |
| **Private-to-Connected Outbound Disclosure Guard (PR #9)** | `MERGED` (`main` + `dev`) | `LIVE` | Strong router policy; `SEC-01` & `SEC-05` HTTP caller trust gaps |
| **Wave 1–3 Kernel Hardening** (Replay `042`, Sandboxes & Budgets `045`, Streaming & Parallel Tools) | `MERGED` (`main` + `dev`) | `LIVE` (`042`, `045` applied) | Hardened; container caps & mutating-tool exclusion verified |
| **Slices P1–P2 & Managed Exchange RLS (`046`, `047`, `048`)** | `MERGED` (`main` + `dev`) | `LIVE` (`046`–`048` applied) | Strongest tenant boundary in repo (`ApplySessionTenantTx` + forced RLS) |
| **AGPL-3.0-only Licensing (PR #19)** | `MERGED` (`main` + `dev`) | `LIVE` | Verified (`LICENSE`, OCI labels, Section 13 UI footer) |
| **Slice P3 — Shared Channels & Subscriptions (`049`, PR #23)** | `MERGED` (`dev` only) | `PENDING DEPLOY` | Hardened; same-tenant checks, server-derived `AllowedChannelIDs`, instant revoke |
| **Wave 4 — A2A v1.0 Gateway & OTel GenAI Projector (PR #24)** | `MERGED` (`dev` only) | `PENDING DEPLOY` | Fail-closed auth/version/redaction; `SEC-07` asymmetric JWS & task persistence noted |
| **Slice P4 (Intent-Driven Project Formation) & Slice D6 (Distributed Execution)** | `NEXT` | `NOT STARTED` | Recommended to land `SEC-01`–`SEC-05` hardening slice before P4/D6 |

## 3. Security Findings Matrix (Prioritized)

| ID | Severity | Component | Summary | Exploitable Today? |
| :--- | :---: | :--- | :--- | :--- |
| **SEC-01** | `HIGH` | `core/internal/server/cognitive_status_config.go:120` | `POST /api/v1/cognitive/infer` decodes client-supplied `disclosure` (`authorized_external`, `caller_role`), bypassing outbound disclosure & role policy | Yes (any `operator`) |
| **SEC-02** | `MEDIUM` | `runs/manager.go`, `events/store.go`, `conversations/store.go`, `runs.go`, `organization_store_postgres.go` | Legacy operational stores omit `ApplySessionTenantTx`; `runs.go` & `conversations.go` omit caller `TenantID` checks; `organizations` pins `"default"` | Multi-tenant OIDC (`HIGH`); single-tenant (`LOW`) |
| **SEC-03** | `MEDIUM` | `core/internal/server/artifacts.go` | `artifacts` table & `/api/v1/artifacts/*` routes lack `tenant_id` column, forced RLS, and caller tenant ownership checks (cross-tenant IDOR) | Multi-tenant OIDC (`HIGH`); single-tenant (`LOW`) |
| **SEC-04** | `MEDIUM` | `cognitive_status_config.go`, `brains.go`, `admin.go`, `governance` | Provider/profile/brain policy & `/admin/approvals/*` allow `operator` mutation instead of requiring `admin`/`owner` RBAC | Yes (any `operator`) |
| **SEC-05** | `MEDIUM` | `core/internal/server/chat_stream.go:81` | `POST /api/v1/chat/stream` trusts client `authorized_external: true` from any `operator` on `ClassificationRestricted` payloads | Yes (if remote provider enabled) |
| **SEC-06** | `LOW` | `charts/mycelis-core/values.yaml:249` & live cluster | Bitnami Postgres subchart sets `allowPrivilegeEscalation: true`; live DB is at Migration `048` while `dev` has `049` | Config / drift only |
| **SEC-07** | `LOW` | `core/internal/a2a/agent_card.go`, `a2a_gateway.go` | Agent Card JWS uses symmetric HS256 (not Ed25519/ES256 for public federation); sync `SendMessage` task ID is not persisted in `mission_runs` | Design limit only |

## 4. Detailed Finding Analysis & Remediation Specs

### SEC-01 (`HIGH`): Client-Controlled Disclosure Policy Bypass on `POST /api/v1/cognitive/infer`
- **Evidence:** `core/internal/server/cognitive_status_config.go:129-136` decodes the HTTP request directly into `cognitive.InferRequest` (`core/internal/cognitive/types.go:155-169`), where `Disclosure` (`json:"disclosure,omitempty"`) exposes `AuthorizedExternal` and `CallerRole`.
- **Attack Path:** An authenticated `operator` posts `{"provider":"remote_openai","prompt":"...","disclosure":{"authorized_external":true,"caller_role":"owner"}}`, bypassing `UsagePolicy` (`require_approval`, `local_first`, `allow_escalation`) and `RolesAllowed` in `EvaluateOutboundDisclosure`.
- **Fix:** Replace `cognitive.InferRequest` JSON binding in `handleInfer` with a dedicated HTTP request DTO (excluding `Disclosure`), construct `Disclosure` strictly server-side from verified `RequestIdentity`, require `admin`/`owner` (or CE-1 approval) for external escalation, and return `403` on `cognitive.IsDisclosureBlocked(err)`.

### SEC-02 (`MEDIUM`): Missing `ApplySessionTenantTx` & Tenant Checks on Legacy Operational Stores
- **Evidence:** `ApplySessionTenantTx` is called only in `core/internal/projects/store.go:42` and `core/internal/exchange/tenant_scope.go:54`. Meanwhile, `runs/manager.go`, `events/store.go`, `conversations/store.go`, `memory/service_vectors.go`, and `organization_store_postgres.go` query `s.db` directly without setting `app.current_tenant`; `server/runs.go:49` hardcodes `"default"` in `handleListRuns`; `handleGetRunEvents`, `handleGetRunChain`, `HandleGetRunConversation`, and `HandleGetSessionConversation` do not verify `run.TenantID == identity.EffectiveTenantID()`.
- **Impact:** Under PostgreSQL forced RLS (`044`), non-default tenants fail to read/write their own runs, events, turns, organizations, and vectors; without DB-enforced RLS (e.g., owner role), cross-tenant UUID lookups succeed on `/api/v1/runs/{id}/*` and `/api/v1/conversations/{session_id}`.
- **Fix:** Introduce a shared `withTenantTx` helper wrapping `ApplySessionTenantTx` for non-default tenants across `runs`, `events`, `conversations`, `memory`, and `organizations`, derive organization tenant per-request from `runs.TenantIDFromContext(ctx)`, and verify `run.TenantID == identity.EffectiveTenantID()` in `runs.go` and `conversations.go`.

### SEC-03 (`MEDIUM`): Unscoped `artifacts` Table & Download Endpoints
- **Evidence:** `core/internal/server/artifacts.go:17-271` queries `s.Artifacts` with zero `tenant_id` filter; `artifacts` was omitted from Migration `044` forced RLS; error responses interpolate raw strings via `fmt.Sprintf` instead of `respondAPIError`.
- **Fix:** Ship Migration `050` adding `tenant_id TEXT NOT NULL DEFAULT 'default'` + forced RLS on `artifacts`, pass caller tenant through `artifacts.Service` with `ApplySessionTenantTx`, enforce `viewer`/`operator` RBAC via `RequireMinimumRole`, and replace `fmt.Sprintf` JSON errors with `respondAPIError`.

### SEC-04 (`MEDIUM`): `operator` Can Mutate Global Provider, Brain Policy & Governance Controls
- **Evidence:** `AuthMiddleware` (`auth.go:216`) blocks `viewer` on mutating `/api/v1/*` and `/admin/*`, but `HandleUpdateProfiles`, `HandleUpdateProvider`, `HandleUpdateBrainPolicy`, `HandleAddBrain`, `HandleDeleteBrain`, `handleUpdatePolicy`, and `handleApprovalAction` do not require `admin`/`owner`.
- **Fix:** Enforce `RequireMinimumRole(w, r, "admin", "")` on all cognitive provider/profile/policy mutations, governance policy updates, and `/admin/approvals/*`. Also tag `MediaProviderConfig.AuthKeyEnv` (`cognitive/types.go:39`) as `json:"-"` to match `ProviderConfig.AuthKeyEnv`.

### SEC-05 (`MEDIUM`): Self-Authorized External Escalation on `POST /api/v1/chat/stream`
- **Evidence:** `core/internal/server/chat_stream.go:88` sets `AuthorizedExternal: reqBody.AuthorizedExt` directly from caller JSON while classifying the request as `ClassificationRestricted` + `ContainsPrivateContext: true`.
- **Fix:** Allow `AuthorizedExternal: true` only when `HasMinimumRole(identity, "admin")` AND `ContainsPrivateContext` is false (or backed by a verified CE-1 approval + audit event).

### SEC-06 (`LOW`) & SEC-07 (`LOW`): Hardening & Federation Polish
- Evaluate setting `allowPrivilegeEscalation: false` on the Postgres subchart (or document Bitnami entrypoint requirement), apply Migration `049` when redeploying `dev`, add asymmetric `Ed25519`/`ES256` JWKS signing for public A2A Agent Card federation, and persist synchronous A2A `SendMessage` calls as `mission_runs` rows so `GetTask` always resolves them.

## 5. Verified Hardened Controls

- **OIDC / JWT Verification (`core/internal/server/auth_oidc.go`):** Strict `alg` allowlist (`HS256`/`RS256` only), constant-time `hmac.Equal`, mandatory `exp`/`sub` + `nbf`/`iss`/`aud` enforcement, default-least-privilege `viewer` role.
- **Auth Middleware (`core/internal/server/auth.go`):** Fail-closed `401`, constant-time `subtle.ConstantTimeCompare` for API keys, SSE `?token=` limited to `GET /api/v1/stream` and `GET /api/v1/memory/stream`, `/.well-known/agent-card.json` fail-closed behind auth unless `MYCELIS_A2A_PUBLIC_CARD=true`.
- **Projects & Managed Exchange Isolation (`046`–`049`):** Forced RLS + `ApplySessionTenantTx`, same-tenant org/channel checks, server-derived `AllowedChannelIDs`, immediate revocation, zero record duplication.
- **Secret Serialization (`core/internal/cognitive/types.go:57-58`):** `ProviderConfig.AuthKey` and `AuthKeyEnv` tagged `json:"-"` (never serialized in `/api/v1/cognitive/config` or `/api/v1/brains`).
- **Execution & Sandbox Isolation (`sandbox/container.go`, `swarm/parallel_tools.go`, `triggers/budget_ledger.go`):** Deny-by-default `policy.yaml`, mutating tools excluded fail-closed from parallel fan-out, Tier 2 container enforces `--read-only`, `--cap-drop=ALL`, `--security-opt=no-new-privileges:true`, `--network none` on `LOCAL`, CPU/mem/PID caps, fail-closed Artifact Promotion.
- **OTel GenAI Telemetry Redaction (`telemetry/genai_types.go`, `projector_test.go`):** Strict metadata allowlist blocks raw prompts, private memory, tool args/outputs, and credentials from exported spans; `GET /api/v1/telemetry/genai` enforces tenant scoping.
- **Frontend & Helm Baseline (`interface/`, `charts/mycelis-core/`):** Zero `dangerouslySetInnerHTML`, zero `eval()`/`innerHTML`, zero secret `NEXT_PUBLIC_*` env vars, sandboxed `<iframe sandbox="allow-scripts">`, `NetworkPolicy` + non-root `securityContext` on `core`, `interface`, and `searxng`.

## 6. Recommended Pre-Multi-Tenant Remediation Slice

1. **Immediate Hardening PR (`fix/security-audit-sec01-sec05`):** Close `SEC-01`, `SEC-04`, `SEC-05` first (removes all single-tenant `operator` privilege/disclosure escalations in ~1 focused PR), then `SEC-02` + `SEC-03` (Migration `050` + tenant TX wrappers across legacy stores) before turning on multi-tenant OIDC.
2. **Cluster Sync:** Apply Migration `049` (and `050` if included) to live Postgres and redeploy `dev` (`Slice P3 + Wave 4 + Security Hardening`).
3. **Resume Roadmap:** Proceed to **Slice P4 (Intent-Driven Project Formation)** -> **Slice D6 (Distributed Execution Layer)**.
