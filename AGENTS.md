# Repository Standards

This repository is Go-first for product/runtime work and Python-first for management automation.

## Language Ownership

- Go owns core runtime, orchestration, APIs, NATS integrations, and persistence-facing backend logic.
- TypeScript owns the interface, in-app docs browser, and operator-facing workflow surfaces.
- Python owns app management tasks, operator automation, CI task orchestration, and repo-local test harnesses.
- SQL owns schema and migration contracts.
- PowerShell is allowed only as a thin host wrapper when the local platform requires it. App-tied management logic must not live in PowerShell scripts.

## Task Runner Contract

- Use `uv run inv ...` for real task execution.
- Use `uvx --from invoke inv -l` only as a compatibility probe.
- Do not use bare `uvx inv ...`.
- When invoke task behavior or task names change, update `README.md`, `docs/TESTING.md`, `docs/architecture/OPERATIONS.md`, `ops/README.md`, and any affected in-app docs surface in `interface/lib/docsManifest.ts` in the same slice.

## README Navigation Contract

- Keep a structured `## README TOC` near the top of `README.md`.
- When adding, removing, or renaming major README sections, update the TOC links in the same change.
- Treat the README TOC as the stable navigation contract that future development agents should use before scanning the full file.

## Canonical Docs Location

- Keep user-shared root-level architecture entrypoints under `architecture/`.
- Put new canonical planning, target-delivery, UI-target, execution-model, and delivery-governance docs under `docs/architecture-library/`.
- Treat `architecture/mycelis-architecture-v7.md` as the stable PRD index and compatibility entrypoint, not the place to grow another giant monolithic spec.
- If a canonical doc is meant to be readable in the in-app `/docs` page, add or update its entry in `interface/lib/docsManifest.ts` in the same change.

## State Location

- Keep mutable delivery state under `.state/`, with `.state/V8_DEV_STATE.md` as the active scoreboard.
- Treat `.state/V7_DEV_STATE.md` as historical migration evidence only.
- `.state/` is ignored for new local/session artifacts, but tracked state files already under `.state/` remain part of the repository contract.
- Do not add transient run logs, browser reports, kubeconfigs, temporary plans, or local service snapshots to root.

## Documentation Synchronization Contract

- Every implementation slice that changes product behavior, runtime behavior, operator workflow, API contract, governance posture, or canonical terminology must include a documentation review in the same slice.
- Update the owning docs in the same change whenever meaning changed, not later as cleanup.
- At minimum review `README.md`, `.state/V8_DEV_STATE.md`, the owning canonical/user/ops docs for the touched surface, and any affected in-app docs entry in `interface/lib/docsManifest.ts`.
- When API behavior or payload meaning changes, review `docs/API_REFERENCE.md` in the same slice.
- When testing or task-running behavior changes, review `docs/TESTING.md`, `docs/architecture/OPERATIONS.md`, and `ops/README.md` in the same slice.
- Slice close-out should explicitly report which docs changed and which touched docs were reviewed but left unchanged.

## Runtime Config And Proof Boundary

- `.env` is the repo-local secret store across runtime paths. Use secret references in committed config and never store raw secrets in UI, logs, state files, or architecture docs.
- `.env.compose` is for Compose topology and non-secret runtime shape; secret-like values from `.env` are authoritative over stale Compose values.
- **WSL-First Linux Local Execution + Rancher Desktop Deployment:**
  - Active development, git operations, and **Stage 1 Local Execution & Testing** (`go test`, `uv run pytest`, `vitest`, `next build`, and local binary/UI checks) run on Linux-native WSL (`~/Projects/mycelisai`) using Linux-native `.venv`, `interface/node_modules`, and managed caches under `workspace/tool-cache/` (never mixing Windows and WSL caches or build artifacts).
  - **Stage 2 Containerization & Cluster Deployment** runs through Rancher Desktop (`rancher-desktop` Moby Docker daemon + `kubectl` + `helm` targeting `https://127.0.0.1:6443` via WSL integration) after Stage 1 local execution tests pass.

## Feature Status Standard

- Use these canonical status markers in planning and state docs: `REQUIRED`, `NEXT`, `ACTIVE`, `IN_REVIEW`, `COMPLETE`, `BLOCKED`.
- Preferred meanings:
  - `REQUIRED`: must exist for target delivery or gate pass, but not started/ready yet
  - `NEXT`: highest-priority upcoming implementation slice
  - `ACTIVE`: currently being worked
  - `IN_REVIEW`: implemented and awaiting validation/review/gate decision
  - `COMPLETE`: accepted and delivered
  - `BLOCKED`: cannot advance until a named dependency or defect is resolved
- Avoid inventing synonymous markers like "in progress", "done-ish", or "pending review" when one of the canonical markers fits.

## NATS Signal Standard

- Use canonical subject constants from Go protocol/topic definitions for product subjects. Do not hardcode `swarm.*` literals in runtime code.
- Every bus payload that represents product behavior must declare enough metadata to identify source, scope, and intended consumer.

Required metadata for governed product signals:
- `run_id` when the signal is execution-linked
- `team_id` when team-scoped
- `agent_id` when agent-scoped
- `source_kind`
- `source_channel`
- `payload_kind`
- `timestamp`

Canonical `source_kind` values:
- `workspace_ui`
- `web_api`
- `automation_trigger`
- `scheduler`
- `sensor`
- `iot`
- `internal_tool`
- `mcp`
- `system`

Preferred subject families:
- `swarm.team.{team_id}.internal.command` for directed team input
- `swarm.team.{team_id}.signal.status` for concise operator-readable status
- `swarm.team.{team_id}.signal.result` for bounded execution outcomes
- `swarm.team.{team_id}.telemetry` for high-volume machine telemetry
- `swarm.council.{agent_id}.request` for request-reply specialist calls
- `swarm.mission.events.{run_id}` for run-linked fanout
- `swarm.global.broadcast` for governed fanout

Channel rules:
- Web/API results must normalize to the standard API envelope before UI consumption.
- IoT and sensor payloads must identify device/feed origin and stay separated from operator-facing result channels until normalized.
- High-volume telemetry must not be reused as operator status or workflow-result channels.
- Mutating actions must emit persistent mission events in addition to transient bus signals.

## Infrastructure Development Channel Boundary

- Infrastructure-development or experimentation subjects are local-only and must not be committed as canonical orchestration channels.
- Do not add development-only infrastructure subjects to shared architecture docs, protocol constants, standing manifests, or operator UI flows unless they are intentionally promoted through architecture review.
- If temporary infrastructure-dev subjects are needed for local work, keep them out of the authoritative channel taxonomy and out of persisted workflow orchestration.

## Logging and Error Handling

- Go runtime logs should be structured and component-identified.
- Python task output should be operator-readable, fail fast on broken prerequisites, and avoid false-success messaging.
- UI surfaces should show normalized error states, not raw backend noise.


## Agentry Workspace, Cache & Delivery Hygiene Contract

- **Cache Routing:** Route all build, test, package, and browser caches through `ops/cache.py` (`workspace/tool-cache/` or the host-local `MycelisCache` directory). Never allow `.pytest_cache`, `GOCACHE`, `GOMODCACHE`, `.next/cache`, `node_modules/.cache`, or Playwright browser binaries to land inside tracked source directories or committed paths.
- **Ephemeral File Exclusion:** Temporary scratch scripts, ad-hoc debug harnesses, coverage profiles (`coverage.out`, `.coverage`), raw command dumps, `.log`/`.tmp`/`.bak` files, and intermediate agent work files do not belong to the ultimate delivery. Delete any self-created temporary files before subagent handoff or slice commit.
- **Clean Delivery Packages (`DeliveryPackage` / `OutputRef`):** When Soma, Team Leads, or coding agents generate a `DeliveryPackage` (such as `codex_task_bundle`) or retained `OutputRef` artifacts, include only canonical deliverables (task specs, validation checklists, affected-file summaries, recommended slices, `proof.md`, and intentional source/document outputs). Never bundle transient caches, temp files, or build intermediates into workspace deliverable folders.
- **Team & State Hygiene:** Terminate completed subagents immediately upon handoff (`manage_subagents` `kill`), verify `git status --short` shows zero untracked temp/cache artifacts before committing, and update `.state/V8_DEV_STATE.md` (`NEXT` -> `COMPLETE`) in the same slice so completed work is never re-executed.
- **Phase Close-Out Container, Code & Documentation Cleanup Rule:** At the end of every phase implementation, verify that all temporary or test app containers/services (`lifecycle.down`, `helm uninstall mycelis-core -n mycelis` when leaving the cluster idle, `docker ps --filter "name=mycelis"`) are cleaned up, old container images and dangling layers are pruned so **never more than 2 versions of any Mycelis image (`mycelis/core`, `mycelis/interface`, `mycelis-home-*`) remain stored locally** (`prune_old_mycelis_images(max_versions=2)`), all touched code passes `quality.max-lines --limit 300`, and all owning documentation and `.state/V8_DEV_STATE.md` are synchronized in the same release slice.

## Git Branching, Staging & Tagging Contract

- **Trunk-Based Development on `main`:** `main` is the single protected, always-deployable trunk; never commit directly to `main`. Long-lived `dev` and `coding` branches are retired.
- **Short-Lived Branches & Atomic Commits:** Pull latest `main` before starting work, create a descriptive short-lived branch (`feat/<task>`, `fix/<issue>`, `chore/<task>`, `perf/<task>`, or `docs/<task>`), use conventional commit messages, and merge cleanly into `main` via PR (use isolated GitHub CLI profile `gh-profile mycelis` / `uv run inv gh.status`).
- **Immediate Branch Pruning:** After a PR merges into `main`, immediately delete the temporary branch locally and on `origin` and run `git fetch --prune` (or `uv run inv release.prune-branches --remote`) so branch topology stays clean around `main`.
- **Semantic Versioning Tags:** Mark releases strictly via annotated SemVer git tags (`git tag -a v<MAJOR>.<MINOR>.<PATCH> -m "..."`) on `main` (create `release/vX.Y` only if patching an older deployed tag). Verify posture with `uv run inv release.status` and `uv run inv release.stage --tag=v1.3.0 --dry-run`.


## Multi-Agentry Swarm Standardization & Write-Isolation Contract

- **One-Writer-Per-File Partitioning:** Every multi-agent swarm wave (whether development subagents or runtime team leads/specialists) must assign strictly disjoint file ownership before execution begins. No two concurrent workers may create or modify the same file path in the same wave.
- **Lead-Owned Shared Indexes:** Shared state and index files (`.state/V8_DEV_STATE.md`, `VERSION`, `ops/quality_legacy_caps.txt`, `README.md`, `interface/lib/docsManifest.ts`) are modified exclusively by the Lead Coordinator after worker verification and termination.
- **Runtime Write-Collision Governance (`DetectTeamPackageCollisions`):** In `core/internal/server/team_delivery_package_collision.go`, any multi-agent `DeliveryPackage` where two or more agents write to the same normalized `FilePath` (or overwrite with differing content) automatically downgrades verification posture to `pending_review`, marks `OutputRef.Proof.PathBoundaryStatus = "collision_detected"` with `ReadbackStatus = "degraded"`, and emits a standardized `V8.2` `OperationalLogContext` (`review_scope: "central_review"`, `audiences: ["soma", "meta_agentry", "team_lead"]`).
- **Façade-Preserving Module Decomposition:** When decomposing Python `ops/*.py` modules under the 300-line cap, keep monkeypatched attributes on the primary module namespace and reference them dynamically (`import ops.<module> as _m`) from extracted helper files so existing unit test `monkeypatch.setattr` contracts never break.
