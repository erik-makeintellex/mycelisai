# Mycelis V8 - Development State
> Navigation: [Project README](../README.md) | [Docs Home](../docs/README.md)

> Updated: 2026-12-30
> Canonical state file for active V8 grading and delivery tracking
> References: `INTENT.md`, `README.md`, `architecture/v8-2.md`, `docs/architecture-library/ARCHITECTURE_LIBRARY_INDEX.md`, `docs/architecture-library/TARGET_DELIVERABLE_V7.md`, `docs/architecture-library/mycelis_soma_updated_prd_v8_3_current_state_convergence.md`, `docs/architecture-library/V8_3_DURABLE_EXECUTION_AND_REPLAY_CONTRACT.md`, `docs/architecture-library/V8_3_MANIFESTATION_ASPECT_COMPOSITION_CONTRACT.md`, `docs/architecture-library/MYC_RC_003_PROOF_ENVELOPE_DELIVERY_PLAN.md`, `docs/architecture-library/MYC_RC_004_DELIVERY_EXPERIENCE_PLAN.md`, `docs/architecture-library/V8_MYCELIS_SEARCH_CAPABILITY_DELIVERY_PLAN.md`, `docs/architecture-library/V8_RUNTIME_CONTRACTS.md`, `docs/architecture-library/V8_CONFIG_AND_BOOTSTRAP_MODEL.md`, `docs/architecture-library/V8_1_LIVING_ORGANIZATION_ARCHITECTURE.md`, `.agents/reviews/2026-12-01-delivery.md`, `.state/V7_DEV_STATE.md` (legacy migration input)

## Table of Contents

<!-- toc -->
- [Purpose & Active Delivery Frame](#purpose--active-delivery-frame)
- [Active Delivery Scoreboard (v1.2.7 + dev)](#active-delivery-scoreboard-v127--dev)
- [Completed Recent Slices (2026-11-27 to 2026-12-07)](#completed-recent-slices-2026-11-27-to-2026-12-07)
- [Planned V8.2 Full Production Roadmap (Slices D5–D6)](#planned-v82-full-production-roadmap-slices-d5d6)
- [Architecture Synchronization Rule](#architecture-synchronization-rule)
- [Permanent Contract & Historical Checkpoint Ledger](#permanent-contract--historical-checkpoint-ledger)
- [Parallel Execution Overlay (2026-04-27)](#parallel-execution-overlay-2026-04-27)
<!-- /toc -->

## Purpose & Active Delivery Frame

`.state/V8_DEV_STATE.md` is the authoritative global state file for active V8 grading. Development is now operating in the V8.2/B2+ delivery frame while preserving the V8.1 Soma-primary compatibility baseline.

- V8.2/B2+ is the active delivery target.
- V8.1 remains the foundation and compatibility baseline for the default Soma-primary operator surface.
- Full pre-`v1.2.4` wave history (Waves 1–Z, `v0.8.0-rc1` through `v1.2.4`) is preserved verbatim in git history (`git show v1.2.4:.state/V8_DEV_STATE.md`) and `.state/V7_DEV_STATE.md`.
- GitHub Actions workflows (`.github/workflows/*.yaml`) remain intentionally disabled (`if: false`); verification runs through local WSL Stage 1 gates and Rancher Desktop Stage 2 cluster rollouts.

## Active Delivery Scoreboard (v1.2.7 + dev)

| Domain / Target | Status | Current Truth (Evidence-Backed) |
| :--- | :---: | :--- |
| **V8.1 / V8.3 Single-Cluster Self-Hosted Operator Product** | `COMPLETE` | Terminal outcomes (`answer`/`proposal`/`execution_result`/`blocker`), universal `OutputRef` + SHA-256 `OutputProofEnvelope`, 9-stage run timeline, `/playbooks`, 3-state adaptive executive workspace, plain-language Soma voice, multi-line/quoted paste, WCAG AA contrast & plain-language UI polish, WSL-first Stage 1 + Rancher Desktop Stage 2 Helm stack (`v1.2.7` + `dev`). |
| **Intake Hardening (Slices 1–5) & Slice D1 Trigger Safety** | `COMPLETE` | Zero hardcoded `swarm.*` literals in `logging.check-topics`, mutating-route `viewer` `403` RBAC, HS256 + RS256/JWKS OIDC bearer auth, SSE-only `?token=`, `interface`/`searxng` `NetworkPolicy` + non-root pods, fail-closed trigger conditions (`core/internal/triggers/condition.go`), `auto_execute` admin RBAC, and in-place trigger rule editing UI. |
| **V8.2 Phase 3 — Deny-by-Default Capability Enforcement (Slice D2)** | `COMPLETE` | Exported `exchange.CanUseCapability` / `CanUseCapabilityForTool` (`capability_gate.go`), flipped `core/config/policy.yaml` + `governance.Engine` + `governance.Guard` to fail-closed `DENY` with explicit safe read/chatter allowlists, removed `ScopedToolExecutor` `allowAll` backdoor (enforcing internal + MCP allowlists + exchange capability + guard checks), and replaced `"future_role_gate"` in `action_governance.go` with risk/role-aware approval chains. |
| **V8.2 Residual Hardening & Rollbacks (Slice D3)** | `COMPLETE` | Widened `ops/logging.py` `DEFAULT_TOPIC_PATHS` (`router`, `governance`, `triggers`), replaced hardcoded `swarm.*` literals in `router.go`/`guard.go` with `protocol.Topic*`, removed `values-k3d.yaml` hardcoded dev key, backfilled all 18 `002`–`019` `.down.sql` rollbacks (100% parity), and converged README/ops/testing/API/manifest docs. |
| **V8.2 Enterprise Identity & Multi-User Foundation (Slice D4)** | `COMPLETE` | Wired `core/internal/identity/` (`directory.go`) + `039_identity_auth_foundation.up.sql` into `AdminServer.Identity` (`/api/v1/identity/users`, `/api/v1/identity/users/{id}`, `/api/v1/identity/audit`) with `admin`/`owner` RBAC, fail-closed `503` without DB, `identity_audit_events` recording, and connected `UsersPage.tsx` / `UsersDirectorySection.tsx` in Enterprise tier (interactive SAML/Entra/Google/GitHub/SCIM adapters remain future enterprise federation modules). |
| **V8.3 Kernel Contracts & Composable Manifestation UI** | `COMPLETE` | Froze Contract #1 (`V8_3_DURABLE_EXECUTION_AND_REPLAY_CONTRACT.md`) and `V8_3_MANIFESTATION_ASPECT_COMPOSITION_CONTRACT.md`, refactored `SomaManifestationPanel` into registry-driven composable aspects (`interface/components/soma/manifestation/*`) with Default vs `[View Proof Details]` boundaries, and synchronized `ARCHITECTURE_LIBRARY_INDEX.md`, `V8_UI_*`, `README.md`, and `docsManifest.ts`. |
| **V8.3 / V9 Kernel Hardening Wave 1 (W1.1–W1.4)** | `COMPLETE` | **W1.1–W1.4 `COMPLETE`:** Split `cognitive/router.go` + `InferenceEngine`, Migration `042` (`run_steps`/`run_checkpoints`), `runs.Manager` + UI `runStatus.ts`, `core/internal/runtime/` (`JournalStore`, `PostgresJournalStore`, `Hydrator`, `ExecutionSession` with fail-closed divergence guard), `core/internal/replay/` (`ReplayCognitiveEngine`, `ReplayToolDispatcher`, `FaultInjector`, `Simulator` covering `mcp_timeout`, `memory_conflict`, `deceptive_delegate`), and fail-closed Private-to-Connected outbound inference disclosure guard (`disclosure_guard.go`, PR #9). |
| **V8.2 Phase 2 — Learning Evaluation & Procedure Formation (Slice D5)** | `COMPLETE` | Shipped `core/internal/learning/` (`Evaluator`, `ProcedureStore`, `LearningCandidate` exchange publishing) wired into `review_loops.go`, `review_loop_learning.go`, and RBAC-gated `/api/v1/organizations/{id}/learning-procedures` (`promote`/`reject`), plus backward-compatible epistemic `record_kind` refinements (`core/internal/memory/epistemic.go`: provenance vs. factual verification separation and anti-circumvention contradiction halts). |
| **Priority D — PostgreSQL RLS & Pre-Retrieval Scoping** | `COMPLETE` | Shipped Migration `044_rls_tenant_isolation.{up,down}.sql` (`ENABLE` + `FORCE ROW LEVEL SECURITY` + `mycelis_current_tenant()` across 11 tenant-scoped tables including `context_vectors.tenant_id` sync trigger), `core/internal/memory/rls_scope.go` (`AuthorizeRetrievalOptions`, `ApplySessionTenantTx`), `SemanticSearchOptions` project/channel/restricted filters, OIDC/AuthMiddleware tenant propagation (`runs.WithTenantID`), and fail-closed `403` cross-tenant/private enforcement in `HandleMemorySearch` (`tests/test_priority_d_rls_contract.py`). |
| **V8.2 Phase 1 — Distributed Execution Layer (Slice D6) & Wave 2** | `NEXT` | Priority D RLS unblocks safe multi-context Projects (P1–P3); next authorized delivery is Wave 2 (ephemeral per-run sandboxes + hierarchical economic circuit breakers, Migration `045`) and Slice D6 remote execution node registration/dispatch. |

## Completed Recent Slices (2026-11-27 to 2026-12-07)

1. `COMPLETE` **Intake Hardening (Slices 1–5, `v1.2.3` / `bbf2afa8`):** Restored `logging.check-topics`, fixed silent HTTP `200` on memory arbitration DB failures and `/refine` UI errors, fixed `HandleRunInterject` goroutine context leak, added mutating-route `viewer` `403` RBAC, added RS256/JWKS OIDC + SSE-only `?token=`, hardened `interface`/`searxng` Helm pods and `NetworkPolicy`, checked `nc.Subscribe` errors, backfilled 7 V7/V8 `.down.sql` migrations, and upgraded WSL Playwright to `1.65.1` (Ubuntu 26.04 Chromium `v1255`).
2. `COMPLETE` **Clean Front Door, `workspace_epoch` & Three-State Executive Workspace (`v1.2.4` / `a9e2af1e`):** Added DB-backed `meta.workspace_epoch` browser cache reconciliation, moved Playbooks & Deliverable Starters to `/playbooks`, codified `INTENT.md`, and shipped the 3-state adaptive workspace (`Intent formation` -> `Collaborative understanding` -> `Governed manifestation`), quiet expandable status, persistent organizational context selector, inline contextual activity, and collapsible `Builder & Admin` rail.
3. `COMPLETE` **Slice C — Emergent Organization & Shared-Understanding Loop (`v1.2.4` / `24b74399`):** Added exploratory collaborative-understanding guard (`isExploratoryUnderstandingRequest`) and first-class governed `create_organization` proposal/execution (`cognitive_emergent_org.go`, `templates_confirm_action.go` `data.organization`, State 3 **Formed Organizations** panel).
4. `COMPLETE` **Slice D1 — Fail-Closed Trigger Engine, Automation Edit UI & V8.2 State Reconciliation (`5c732d9c`, `14897c11`, `1bee9613`):**
   - Replaced the fail-open condition `TODO` in `core/internal/triggers/engine.go` with fail-closed `core/internal/triggers/condition.go` (`ValidateCondition`, `evaluateCondition`, `parseCTSEvalContext`), enforced `admin`/`owner` RBAC on `auto_execute` (`triggers.go`, `auth_rbac.go`), fixed the `HandleMemoryResolveConflict` error string, and wired in-place trigger editing (`TriggerRulesTab.tsx`, `TriggerRuleCard.tsx`, `CreateRuleForm.tsx`).
   - Added multi-line auto-resizing `<textarea>` composers with triple-backtick quote wrapping and backend fenced-quote parsing (`cognitive_quoted_input.go`), plus plain-language Soma voice and human-readable permission strips (`cognitive_human_language.go`, `permissionLabels.ts`).
   - Compacted `.state/V8_DEV_STATE.md` (retiring `323` superseded Sept–Nov 2026 markers), purged stale local test/temp artifacts (`interface/test-results/`, `core/bin/`), and verified live against `mother-brain` with host Ollama online.

5. `COMPLETE` **Slice D2 — Deny-by-Default Capability Enforcement (V8.2 Phase 3):** Exported `exchange.CanUseCapability` / `CanUseCapabilityForTool` (`capability_gate.go`), converted `core/config/policy.yaml`, `governance.Engine`, and `governance.Guard` to fail-closed `DENY` with explicit safe read/chatter allowlists, removed `ScopedToolExecutor` `allowAll` backdoor (enforcing internal + MCP allowlists wired through `exchange` + `governance.Guard`), propagated `Soma.guard` to teams, replaced `"future_role_gate"` in `action_governance.go` with deterministic risk/role approval steps, and locked invariants in `tests/test_slice_d2_capability_enforcement_contract.py`.
6. `COMPLETE` **Slice D3 — Residual Hardening, Rollback Parity & Docs Convergence:** Backfilled all 18 missing `002`–`019` `.down.sql` rollback migrations (100% parity across all 39 migrations), removed hardcoded `k3d-local-dev-key` from `charts/mycelis-core/values-k3d.yaml`, replaced hardcoded `swarm.*` literals in `router.go`/`guard.go` with `protocol.Topic*` constants, widened `ops/logging.py` `DEFAULT_TOPIC_PATHS` (`router`, `governance`, `triggers`), converged `README.md`/`ops/README.md`/`docs/README.md`/`docs/TESTING.md`/`docs/API_REFERENCE.md`/`docs/architecture/OPERATIONS.md`/`docs/user/governance-trust.md`/`ARCHITECTURE_LIBRARY_INDEX.md`/`docsManifest.ts` (`INTENT.md`), and added `tests/test_slice_d3_hardening_rollbacks_contract.py`.
7. `COMPLETE` **UI Polish Wave (P0.1–P0.3 + P1/P2, `v1.2.6` / `f2c4dd75`):** Fixed dark/light WCAG AA contrast (`SomaIntentInput`, `MissionControlAdvancedInput`, `ProposedActionBlock`, `Memory*`, `Automations*`, `Brains*`, `TurnCard`), extended `globals.css` 11px readability floor to `6px`–`8px`, scrubbed/gated remaining default-mode jargon (`DeploymentDetailPane`, `DeploymentOutputPreviewDrawer`, `SomaManifestationPanel`, `SomaInlineActivity`, `OutputWorkbench`, `somaCatalog`, `SomaCausalSummary`, `missionControlChatUi`), unified `/teams`/`/deployments` highlight + distinct collapsed-rail icons (`ZoneA_Rail`), added 1-click `Enable Advanced Mode` CTA (`AdvancedModeGate`), streamlined `/organizations/[id]` (`#soma-workspace`), made `MemoryExplorer`/tab strips/modals responsive + Escape/`aria-modal` accessible, added mission dropdown to `CreateRuleForm`, and hardened Playwright E2E (`13/13` built-server Chromium specs green, `136/136` Vitest / `617` tests, `22/22` `next build`).
8. `COMPLETE` **Slice D4 — Enterprise Identity & Multi-User Foundation:** Wired `core/internal/identity/` (`directory.go` + `directory_test.go`) and `039_identity_auth_foundation.up.sql` into `AdminServer.Identity` (`admin.go`, `admin_routes.go`, `identity_directory.go`, `identity_directory_test.go`) exposing `GET`/`POST`/`PATCH`/`DELETE /api/v1/identity/users` and `GET /api/v1/identity/audit` with `admin`/`owner` RBAC, fail-closed `503` without DB, self-delete guard, and `identity_audit_events` recording; connected `UsersPage.tsx`, `UsersDirectorySection.tsx`, and `AuthProvidersPage.tsx` in Enterprise tier while preserving the single-fetch release-tier contract; locked invariants in `tests/test_slice_d4_enterprise_identity_contract.py`.
9. `COMPLETE` **Wave 1 Durable Execution & Replay + Outbound Disclosure Guard (W1.1–W1.4, PRs #5, #8, #9, #11):** Landed Migration `042` (`run_steps`/`run_checkpoints`), `core/internal/runtime/` Hibernate/Hydrate, `core/internal/replay/` zero-leak `ReplayCognitiveEngine`/`ReplayToolDispatcher`/`FaultInjector`/`Simulator` (`mcp_timeout`, `memory_conflict`, `deceptive_delegate`), fail-closed Private-to-Connected outbound inference disclosure guard (`disclosure_guard.go`, blocking silent local-to-remote failover & private/background leaks), isolated `gh.*` profile tasks (`ops/gh_profile.py`), optional receive-only AetherRF connector (Migration `043`), and foundational intent codification (`INTENT.md`).
10. `COMPLETE` **Ollama `gpt-oss:20b` Upgrade (PR #12) & Slice D5 — Governed Learning Evaluation, Epistemic Memory & Procedure Formation (PR #14):** Upgraded local Ollama runtime to native `/api/chat` (`ollama.go`, string `low`/`medium`/`high` effort routing, pinned `keep_alive: -1`, native Harmony tools, 16 GB VRAM flags verified at 100% GPU residency at `num_ctx=16384`), added epistemic `record_kind` refinements (`core/internal/memory/epistemic.go`) separating provenance from factual verification with anti-circumvention contradiction halts, and replaced static learning-loop prose with `core/internal/learning/` run/outcome evaluation, `LearningCandidate` exchange publishing, and RBAC-gated `/api/v1/organizations/{id}/learning-procedures` promotion/rejection (`tests/test_slice_d5_learning_epistemic_contract.py`).
11. `COMPLETE` **Priority D — PostgreSQL Row-Level Security & Caller-Principal Pre-Retrieval Scoping:** Enabled and forced RLS (`mycelis_tenant_isolation` using `mycelis_current_tenant()`) across 11 core operational, organization, conversation, durable execution, and memory tables (`044_rls_tenant_isolation.{up,down}.sql`), added `core/internal/memory/rls_scope.go` (`AuthorizeRetrievalOptions`, `ApplySessionTenantTx`) and project/channel/restricted SQL filters in `service_vectors.go`, propagated caller tenant identity through `AuthMiddleware`/`auth_oidc.go` (`runs.WithTenantID`), and enforced fail-closed `403` pre-retrieval authorization in `HandleMemorySearch` (`tests/test_priority_d_rls_contract.py`).

## Planned V8.2 Full Production Roadmap (Wave 2, Projects P1–P4 & Slice D6)

1. `NEXT` **Wave 2 — Ephemeral Per-Run Sandboxes & Economic Circuit Breakers (Migration `045`):** Implement pluggable `SandboxProvider` (Git worktree Tier 1 + rootless container Tier 2) and parent-to-child `run_budget_ledgers` (`max_tokens`, `max_cost_usd`, `max_wall_time`) pausing to `INPUT_REQUIRED` before runaway spend.
2. `NEXT` **Projects P1–P4 & Slice D6 — Distributed Execution Layer:** Deliver intent-first contextual project navigation/continuity atop Priority D RLS and remote Execution Node registration/heartbeats/task dispatch.

## Architecture Synchronization Rule

Every slice must:
- update state
- verify README alignment
- verify V8.2 alignment

Policy:
- a slice is not complete unless tests pass, documentation is updated where meaning changed, and architecture alignment is verified
- `COMPLETE` records accepted delivered work
- `ACTIVE` records work in progress
- `NEXT` records the next committed follow-on slices
- slice close-out should explicitly report tests run, docs changed, and docs reviewed unchanged for the touched scope

## Permanent Contract & Historical Checkpoint Ledger

The entries below preserve permanent architecture contracts verified by automated repository doc-tests:

- **Fail-Closed Bundle Startup (`V8.1`):** startup now instantiates runtime organization truth directly from self-contained bundle data, retired the remaining no-bundle bootstrap fallback, and `MYCELIS_BOOTSTRAP_TEMPLATE_ID` must be set whenever more than one bundle is present.
- **Managed Exchange & Advanced Surface Separation (`V8.2`):** managed exchange security foundation now exists while enterprise identity, approval workflows, and multi-user access management remain deferred. `NEXT` advanced architecture/runtime configuration remains a separate contract and implementation lane.
### 17. Template and instantiation entry points definition

- the `Migration from V7 bootstrap assumptions` section now explains how fixed V7 startup assumptions collapse into explicit V8 configuration sources.
- `Task 004  Config and bootstrap model planning                       [COMPLETE]`
- `Task 008  Planning-integration validation pass                      [COMPLETE]`
- `Task 009  Next-execution/governance guidance migration              [NEXT]`
- `COMPLETE` run the planning-integration validation pass so README, the architecture-library index, docs manifests, and doc-tests all confirm the new V7-to-V8 bootstrap migration contract.

## Parallel Execution Overlay (2026-04-27)

Historical 4-lane V8.2 framing covers `Backend/Auth Architecture`, `Frontend/Auth UX`, `Workflow Testing`, and `Runtime/MCP/Web Capability`.
- **WSL Release-Proof Contract Record:** Historical WSL release validation uses the guarded `uv run inv wsl.validate --lane=release` path from the refreshed `mother-brain` checkout, maps `--lane=service` and `--lane=release` to `ci.release-preflight --lane=runtime --no-e2e`, and requires teams to keep the focused `/runs` and guided retry/recovery browser proofs green, refresh the WSL proof checkout from the committed slice, run `wsl.validate`, and then rerun broader headed certification from committed state (run `uv run inv wsl.validate` from the refreshed WSL proof checkout before accepting the new browser-gap evidence as authoritative; live MCP workflow correlation is now green from the refreshed WSL proof checkout; run `wsl.validate` from the refreshed proof checkout, keep the new `/runs` and guided Soma retry/recovery browser workflow proofs green, then rerun the broader headed Chromium certification pass from committed state).
