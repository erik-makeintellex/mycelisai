# Mycelis

Mycelis is an AI Organization platform for creating, operating, and evolving governed multi-role systems through a Soma-primary operator experience.

This README is the development-swarm inception document. It points to current authority, defines the command and documentation contracts, and avoids duplicating the deeper architecture specs.

Canonical ownership:
- `INTENT.md`: product North Star and progressive-disclosure intent contract
- `README.md`: inception, navigation, and repo-wide working rules
- `architecture/v8-2.md`: active V8.2/B2+ production target
- `docs/architecture-library/V8_1_LIVING_ORGANIZATION_ARCHITECTURE.md`: V8.1 compatibility baseline
- `docs/architecture-library/V8_UI_API_AND_OPERATOR_EXPERIENCE_CONTRACT.md`: operator UX and screen/API truth
- `docs/architecture-library/V8_CONFIG_AND_BOOTSTRAP_MODEL.md`: V7-to-V8 bootstrap migration truth
- `.state/V8_DEV_STATE.md`: live implementation scoreboard

## README TOC

- [Fresh Agent Start Here](#fresh-agent-start-here)
- [User Guidance](#user-guidance)
- [Agent Guidance](#agent-guidance)
- [What Mycelis Is](#what-mycelis-is)
- [Active Delivery Target (V8.2 B2+)](#active-delivery-target-v82-b2)
- [V8.1 Foundation And Compatibility Baseline](#v81-foundation-and-compatibility-baseline)
- [Current Implementation State](#current-implementation-state)
- [Default And Advanced Surfaces](#default-and-advanced-surfaces)
- [Architecture Terms To Operator Terms](#architecture-terms-to-operator-terms)
- [Feature Status Standard](#feature-status-standard)
- [Review Targets](#review-targets)
- [Command Contract](#command-contract)
- [Development Contract](#development-contract)
- [Playwright Contract](#playwright-contract)
- [Testing Gate](#testing-gate)
- [Fastest Start](#fastest-start)
- [Cross-Platform Setup](#cross-platform-setup)
- [Development Workflow](#development-workflow)
- [Licensing And Releases](#licensing-and-releases)
- [Documentation Responsibilities](#documentation-responsibilities)
- [Status](#status)

## Fresh Agent Start Here

Review these before planning or editing:

1. [Product Intent](INTENT.md)
2. [AGENTS.md](AGENTS.md)
3. [Architecture Library Index](docs/architecture-library/ARCHITECTURE_LIBRARY_INDEX.md)
4. [V8 Development State](.state/V8_DEV_STATE.md)
5. [V8.3 Current-State Convergence PRD](docs/architecture-library/mycelis_soma_updated_prd_v8_3_current_state_convergence.md), [V8.3 Durable Execution & Replay Contract](docs/architecture-library/V8_3_DURABLE_EXECUTION_AND_REPLAY_CONTRACT.md), [V8.3 Manifestation Aspect Composition Contract](docs/architecture-library/V8_3_MANIFESTATION_ASPECT_COMPOSITION_CONTRACT.md), [MYC-RC-003 Proof Envelope Delivery Plan](docs/architecture-library/MYC_RC_003_PROOF_ENVELOPE_DELIVERY_PLAN.md), and [MYC-RC-004 Delivery Experience Plan](docs/architecture-library/MYC_RC_004_DELIVERY_EXPERIENCE_PLAN.md)
6. [V8.2 Production Architecture Target](architecture/v8-2.md)
7. [V8.1 Living Organization Architecture](docs/architecture-library/V8_1_LIVING_ORGANIZATION_ARCHITECTURE.md)
8. [V8 Runtime Contracts](docs/architecture-library/V8_RUNTIME_CONTRACTS.md)
9. [V8 Config and Bootstrap Model](docs/architecture-library/V8_CONFIG_AND_BOOTSTRAP_MODEL.md)
10. [V8 UI/API and Operator Experience Contract](docs/architecture-library/V8_UI_API_AND_OPERATOR_EXPERIENCE_CONTRACT.md)
11. [Operations](docs/architecture/OPERATIONS.md)
12. [Testing](docs/TESTING.md)
13. [Remote User Testing](docs/REMOTE_USER_TESTING.md)
14. [Target Deliverable V7](docs/architecture-library/TARGET_DELIVERABLE_V7.md)
15. [Execution And Manifest Library V7](docs/architecture-library/EXECUTION_AND_MANIFEST_LIBRARY_V7.md)
16. [UI And Operator Experience V7](docs/architecture-library/UI_AND_OPERATOR_EXPERIENCE_V7.md)
17. [UI Target And Transaction Contract V7](docs/architecture/UI_TARGET_AND_TRANSACTION_CONTRACT_V7.md)
18. [V7 Development State](.state/V7_DEV_STATE.md)
19. [Docs Manifest](interface/lib/docsManifest.ts)

Fresh-agent rules:
- V8 docs override V7 migration inputs when they conflict.
- The V8.3 convergence PRD is candidate authority for the MYC-RC convergence slices; use `.state/V8_DEV_STATE.md` to determine which implementation slice is active or in review.
- V7 documents remain useful migration evidence, not current product authority.
- `.state/V8_DEV_STATE.md` is the implementation truth for what is actually complete.
- Keep user-facing docs and engineering docs cross-linked but distinct.

## User Guidance

For product use rather than implementation, start with [Docs Navigation](docs/README.md), [User Guide](docs/USER_GUIDE.md), and the user docs under `docs/user/`.

The in-app `/docs` surface should expose the same canonical operator-facing documents through `interface/lib/docsManifest.ts`. When a docs-only slice requires a manifest change outside ownership, report it rather than editing interface files.

## Agent Guidance

For implementation, review in this order:

1. [AGENTS.md](AGENTS.md)
2. [Architecture Library Index](docs/architecture-library/ARCHITECTURE_LIBRARY_INDEX.md)
3. [V8 Development State](.state/V8_DEV_STATE.md)
4. [Testing](docs/TESTING.md)
5. [Operations](docs/architecture/OPERATIONS.md)

Before changing runtime, API, operator workflow, governance, testing, or task behavior, identify the owning doc and update or explicitly review it in the same slice.

## What Mycelis Is

In operator language, Mycelis lets someone create an AI Organization, work through Soma, inspect advisors/departments/automations/memory, and keep action bounded by policy. In architecture language, Mycelis is built around instantiated organizations as runtime truth, a Soma coordination layer, governed execution, memory/continuity contracts, and auditable automation.

## Active Delivery Target (V8.2 B2+)

The active target is [V8.2 Production Architecture Target](architecture/v8-2.md), the full actuation architecture. V8.2 B2+ is the active delivery target.

Delivery rule:
- advance V8.2 modules only with a named boundary, proof lane, promotion rule, and documentation review
- do not grow V8.1 docs with new B2+ target scope

## V8.1 Foundation And Compatibility Baseline

[V8.1 Living Organization Architecture](docs/architecture-library/V8_1_LIVING_ORGANIZATION_ARCHITECTURE.md) defines the Soma-primary compatibility baseline: AI Organizations, Team Leads, Advisors, Departments, Specialists, runtime capabilities, response contracts, continuity, and bundle-defined `review` + `learning` loop automations across all 4 company starters (`GET /api/v1/organizations/{id}/learning-insights`).

V8.1 remains the foundation and compatibility baseline. Actual implementation state lives in [.state/V8_DEV_STATE.md](.state/V8_DEV_STATE.md).

## Current Implementation State

Use `.state/V8_DEV_STATE.md` for the active scoreboard and `.state/V7_DEV_STATE.md` only as historical migration evidence.

Status changes in planning/state docs must use the canonical markers: `REQUIRED`, `NEXT`, `ACTIVE`, `IN_REVIEW`, `COMPLETE`, `BLOCKED`.

## Default And Advanced Surfaces

Default surfaces should read as product workflows, not raw system internals (see [Product Intent](INTENT.md)):
- The user is not responsible for translating their intentions into the operational language of the system; Soma develops shared understanding and manifests the needed capabilities, expertise, organization, and execution.
- The interface reveals complexity as it becomes meaningful, rather than demanding that the user understand complexity before they can begin.
- Soma is the primary counterpart.
- Dashboard and organization workspaces share the same Soma operating surface.
- Intent suggestions live inside Soma, not as competing panels or separate front doors.
- Meaningful actions must show a causal summary: understood intent, coordination, outputs, state changes, and next step.
- AI Organizations are governed work contexts.
- Teams and groups are visible when they help the operator review or steer work.
- Advanced controls expose runtime depth, MCP/resources, deep memory, groups, runs, settings, auth, and docs without polluting first-run or default use.

Use [V8 UI/API and Operator Experience Contract](docs/architecture-library/V8_UI_API_AND_OPERATOR_EXPERIENCE_CONTRACT.md) for screen/API expectations and [V8 UI Team Full Test Set](docs/architecture-library/V8_UI_TEAM_FULL_TEST_SET.md) for browser proof.

Default Operator Surface:
- the default UX must stay simple and intent-first
- Soma, AI Organizations, teams/groups, activity, memory, resources, and settings are the operator-visible product surfaces

Advanced Architecture / Runtime Surface:
- the advanced architecture/runtime surface is now defined as a contract, but it is not fully implemented yet
- the advanced architecture/runtime surface must stay separate, make inheritance legible, and make config origin legible

source-of-truth layers remain separate:
- guided UI settings
- bundle/file configuration
- deployment/env overrides
- runtime state
- state and architecture docs

managed exchange foundation: channels, threads, schemas, and normalized outputs remain the governed substrate. managed exchange is permissioned; normalization into managed exchange does not imply unrestricted trust. The free-node release now includes foundational security boundaries, multi-role RBAC (`owner`, `admin`, `operator`, `viewer`), and retrieval-time Trusted-Memory Arbitration on `GET /api/v1/memory/search` (`GOVERNED_DOCTRINE`, `PROJECT_MEMORY`, `AGENT_MEMORY`, `SOMA_MEMORY`, `REFLECTION_MEMORY` + `/memory` UI layer filter, verification badges, and contradiction warnings).

## Architecture Terms To Operator Terms

| Architecture term | Operator term |
| --- | --- |
| Inception | AI Organization |
| Soma Kernel | Soma |
| Central Council | Advisors / governance support |
| Provider Policy | AI Engine Settings |
| Identity and Continuity State | Memory & Continuity |
| Mission / run events | Activity / Run timeline |
| Capability and tool policy | Resources / Connected Tools |

## Feature Status Standard

Use only these markers in planning and state docs:
- `REQUIRED`: must exist for delivery or gate pass, but not started or ready
- `NEXT`: highest-priority upcoming slice
- `ACTIVE`: currently being worked
- `IN_REVIEW`: implemented and awaiting validation/review/gate decision
- `COMPLETE`: accepted and delivered
- `BLOCKED`: cannot advance until a named dependency or defect is resolved

## Review Targets

At minimum review these when the touched surface changes:
- `README.md`
- `.state/V8_DEV_STATE.md`
- the owning canonical/user/ops docs
- `docs/API_REFERENCE.md` for API behavior or payload meaning
- `docs/TESTING.md`, `docs/architecture/OPERATIONS.md`, and `ops/README.md` for testing/task-running behavior
- `interface/lib/docsManifest.ts` when an in-app docs entry is added, removed, or moved

## Command Contract

Use `uv run inv ...` for real task execution.

Allowed compatibility probe:

```bash
uvx --from invoke inv -l
```

Do not use bare `uvx inv ...`.

Common commands:

```bash
uv run inv install
uv run inv lifecycle.up --frontend
uv run inv lifecycle.health
uv run inv lifecycle.down
uv run inv compose.up --build --wait-timeout=240
uv run inv compose.health
uv run inv service.plan
uv run inv service.up --tier=data --target=compose
uv run inv ci.baseline
uv run inv ci.entrypoint-check
uv run inv ci.service-check
uv run inv lifecycle.memory-restart
uv run inv team.architecture-sync
uv run inv quality.max-lines --limit 300
uv run inv release.status
uv run inv release.stage --tag=v1.3.0 --dry-run
uv run inv release.prune-branches --dry-run
```

## Development Contract

A slice is not complete unless:
- tests pass
- documentation is updated where meaning changed
- architecture alignment is verified across the layered truth surfaces
`README.md` is the primary architecture inception document. `architecture/v8-2.md` is the canonical full architecture. `.state/V8_DEV_STATE.md` is the source of actual implementation truth. all slices must update these surfaces when implementation, release posture, or target meaning changes.
end-of-slice reporting must explicitly state which tests ran, which docs changed, and which scoped docs were reviewed but left unchanged.
every implementation slice must include a docs review for the touched surface, even when the result is "reviewed, no content change required". Review `docs/API_REFERENCE.md` when API behavior, payload meaning, or endpoint contract changes.

Go owns runtime, orchestration, API, NATS, and backend persistence-facing logic. TypeScript owns the interface and in-app docs browser. Python owns repo management, operator automation, CI orchestration, and local test harnesses. SQL owns migrations. PowerShell may only be a thin host wrapper when the platform requires it.

Keep secrets in `.env`. Use `.env.compose` for Compose topology and non-secret runtime shape.

Env override contract: `MYCELIS_PROVIDER_<PROVIDER_ID>_*`, `MYCELIS_PROFILE_<PROFILE>_PROVIDER`, and `MYCELIS_MEDIA_*` are supported deployment-time knobs. The retired `MYCELIS_TEAM_PROVIDER_MAP` / `MYCELIS_AGENT_PROVIDER_MAP` must not return. `Bundle -> Instantiated Organization -> Inheritance -> Routing` remains the runtime truth. env overrides are deployment-time infrastructure wiring, not runtime organization behavior and do not replace bundle-defined runtime organization truth.

Deployment guidance by host architecture: Windows x86_64, Linux x86_64, Linux arm64, and Mixed-architecture deployments are supported through the lane-specific guidance in local dev and operations docs. The deployed Core image resolves runtime config from `/core/config`.

Supported user access lanes: WSL-integrated Rancher Desktop Kubernetes (`rancher-desktop`, primary Stage 2 lane), Windows Docker Desktop Compose, Windows + WSL Docker Compose, and Kubernetes / Helm clustered deployment. For local proof, open `http://localhost:3000` from the Windows browser; for clustered proof, prove the real ingress/hostname/IP from the operator machine.

Deployment target contract: Kubernetes / Helm: target self-hosted and enterprise deployment contract using standard Kubernetes resources. Docker Compose: rapid local development, demo, and same-machine proof runtime; it is not the target clustered deployment contract. Run `uv run inv k8s.standards --helm --values-file=charts/mycelis-core/values-enterprise.yaml` and cover Deployment, Service, ServiceAccount, Secret, ConfigMap, PVC, Ingress, NetworkPolicy.

AI endpoint contract: use a reachable host/IP like `http://192.168.x.x:11434/v1`, not `localhost` (or `http://host.rancher-desktop.internal:11434/v1` on Rancher Desktop); for Compose point it at a host-reachable endpoint such as `http://host.docker.internal:11434`; optional WSL proof may auto-start a WSL-host relay for the AI endpoint when needed.

Kubernetes values contract: on Windows / WSL2 use Rancher Desktop (`rancher-desktop`), and on native Linux prefer `k3d` as the local Kubernetes backend when it is available; set `MYCELIS_K8S_BACKEND=kind` only as fallback. `MYCELIS_K8S_VALUES_FILE` may select `charts/mycelis-core/values-k3d.yaml`, `charts/mycelis-core/values-enterprise.yaml`, or `charts/mycelis-core/values-enterprise-windows-ai.yaml`.

Runtime packaging contract: the supported Core container image includes Node/npm/npx for curated stdio MCP servers, and manual `filesystem` library install must be able to launch and bind to the configured `/data/workspace` output block.

Release proof contract: run Stage 1 local verification on WSL Linux (`uv run inv ci.baseline`, `uv run inv logging.check-topics`, `uv run inv quality.max-lines --limit 300`, `uv run inv ci.release-preflight --lane=release`) followed by Stage 2 Rancher Desktop deployment (`uv run inv k8s.up`, `uv run inv k8s.status`). Guarded cross-host WSL helper tasks (`uv run inv wsl.status`, `uv run inv wsl.refresh`, `uv run inv wsl.validate`, `uv run inv wsl.cycle`) remain available when coordinating from a Windows shell.

## Playwright Contract

Invoke-managed Playwright owns the local Next.js server lifecycle. Run `uv run inv interface.e2e ...` sequentially for a workspace and port. Merge-readiness proof uses the built production Interface server path, covers chromium firefox webkit where relevant, and `uv run inv ci.baseline` now includes Playwright by default. Use `uv run inv ci.service-check`, headed Chromium, and live-backend proof when the delivered operator path, proxy, runtime, retained outputs, or governance behavior changes.

## Testing Gate

Canonical testing guidance lives in [Testing](docs/TESTING.md). Browser proof depth lives in [V8 UI Testing Agentry Product Contract](docs/architecture-library/V8_UI_TESTING_AGENTRY_PRODUCT_CONTRACT.md) and [V8 UI Team Full Test Set](docs/architecture-library/V8_UI_TEAM_FULL_TEST_SET.md).

End-of-slice reporting should name evidence commands run, docs changed, and touched docs reviewed unchanged.

## Fastest Start

```bash
uv run inv install
uv run inv auth.dev-key
uv run inv lifecycle.up --frontend
uv run inv lifecycle.health
```

For the supported home-runtime stack:

```bash
uv run inv compose.up --build --wait-timeout=240
uv run inv compose.status
uv run inv compose.health
```

Bootstrap reminder: normal startup fails closed unless a valid bootstrap bundle is present, and `MYCELIS_BOOTSTRAP_TEMPLATE_ID` must choose a bundle when more than one is mounted.

## Cross-Platform Setup

WSL2 Linux (`~/Projects/mycelisai`) is the primary source-edit, git, and Stage 1 local testing surface, with Stage 2 containerization and clustered Kubernetes deployment via Rancher Desktop (`rancher-desktop` WSL integration). Keep Linux-native `.venv`, `interface/node_modules`, and `workspace/tool-cache/` isolated from any Windows checkout. Guarded cross-host WSL tasks (`uv run inv wsl.status`, `uv run inv wsl.refresh`, `uv run inv wsl.validate --lane=release`) remain available for Windows-initiated parity checks (always sync via git; never copy source trees across the host boundary).

## Development Workflow

Use [Local Development Workflow](docs/LOCAL_DEV_WORKFLOW.md) for first-time setup, deployment selection, ports, health checks, cognitive engine setup, and troubleshooting. Use [Operations](docs/architecture/OPERATIONS.md) for task ownership, lifecycle, Compose, Kubernetes, CI, and release-lane sequencing.

Branching and staging: Mycelis follows **Trunk-Based Development on `main`** (short-lived `feat/*`, `fix/*`, `chore/*`, `perf/*`, and `docs/*` branches merged via PR into `main`, then pruned locally and remotely; long-lived `dev` and `coding` branches are retired). Releases are marked on `main` with annotated SemVer git tags (`v0.8.0-rc1` through `v1.3.0`) via `uv run inv release.status`, `uv run inv release.stage`, and `uv run inv release.prune-branches`, with `0` legacy line-limit caps remaining across the repository.

## Licensing And Releases

Copyright (C) 2026 Makeintellex, LLC.

Mycelis is licensed under the [GNU Affero General Public License 3.0 (`AGPL-3.0-only`)](LICENSE), and no other version. You may use, modify, and share Mycelis (including commercially); if you distribute a modified version or let others use a modified version over a network, you must offer them its corresponding source under the same license. See [Licensing](docs/licensing.md) for what that means, how to publish fork source links, third-party dependency compatibility, and separate commercial licensing for Self-Hosted Enterprise (full enterprise multi-user IAM, federated SAML/OIDC/SSO, optional lifecycle sync, and delegated enterprise admin/recovery flows) and the optional hosted admin control plane. Binary release and packaging commands live in [Local Development Workflow](docs/LOCAL_DEV_WORKFLOW.md#binary-release-process) and [Operations](docs/architecture/OPERATIONS.md).

## Documentation Responsibilities

Every implementation slice that changes product behavior, runtime behavior, operator workflow, API contract, governance posture, canonical terminology, task execution, or validation must include documentation review in the same slice. When adding, removing, or renaming major README sections, update this README TOC in the same change.

## Status

The repo is in active V8.2/B2+ delivery with a protected V8.1 compatibility baseline. Treat this README as a compact navigation contract; do not re-expand it into a duplicate architecture monolith.
