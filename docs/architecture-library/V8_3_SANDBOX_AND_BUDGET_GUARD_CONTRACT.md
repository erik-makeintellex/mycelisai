# V8.3 Ephemeral Execution Sandboxes & Economic Circuit Breakers Contract
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [Architecture Library](ARCHITECTURE_LIBRARY_INDEX.md)

> Status: Canonical (Wave 2 Implemented)
> Last Updated: 2026-12-31
> Owners: Team A (Persistence), Team B (Triggers/Governance), Team C (Runtime)

## Table of Contents

- [Purpose](#purpose)
- [Pluggable SandboxProvider Contract](#pluggable-sandboxprovider-contract)
- [Artifact Promotion Contract](#artifact-promotion-contract)
- [Hierarchical Economic Circuit Breakers](#hierarchical-economic-circuit-breakers)
- [PostgreSQL Schema & RLS Isolation](#postgresql-schema--rls-isolation)
- [Verification Gates](#verification-gates)

## Purpose

Wave 2 hardens multi-agent workspace mutation and runaway spend safety:
1. Workspace writes are isolated per `(run_id, agent_id)` through a pluggable `sandbox.Provider` interface so concurrent sub-agents never collide in a shared workspace.
2. Root runs carry kernel-enforced economic ceilings (`max_tokens`, `max_cost_usd`, `max_wall_time`) shared across all delegated and trigger-spawned child runs, pausing cleanly to `INPUT_REQUIRED` before runaway billing.

## Pluggable SandboxProvider Contract

Implemented in `core/internal/sandbox/`:
- **Tier 1 — Zero-Ops Git Worktree (`WorktreeProvider`):** Provisions an isolated cross-platform Git worktree and ephemeral branch (`mycelis-sandbox/<run_id>/<agent_id>`) from workspace `HEAD` using direct `os/exec` calls (no shell scripts).
- **Tier 2 — Rootless Container / gVisor (`ContainerProvider`):** Implements the identical `Provider` interface with `--read-only`, `--cap-drop=ALL`, `--security-opt=no-new-privileges:true`, `--cpus`, `--memory`, `--pids-limit`, optional `--runtime=runsc`, and fail-closed `LOCAL` (`--network=none`) vs explicitly authorized `LEAVES_ORG` egress enforcement.

## Artifact Promotion Contract

Files written inside an ephemeral sandbox never become durable files in the workspace or `/resources` automatically:
1. `Diff(ctx, handle)` returns a clean, operator-readable file list and unified diff without touching the workspace.
2. `Promote(ctx, handle, approvedBy)` fails closed with `ErrApprovalRequired` when `approvedBy` is empty, rejects symlinks and workspace escapes, and atomically commits/merges (Tier 1) or copies (Tier 2) approved outputs.
3. `Destroy(ctx, handle)` removes ephemeral worktrees, temporary branches, containers, and staging directories cleanly.

## Hierarchical Economic Circuit Breakers

Implemented in `core/internal/triggers/` (`budget_ledger.go`, `budget_guard.go`, `engine.go`):
- `BudgetManager` attaches `BudgetLimits` (`MaxTokens`, `MaxCostUSD`, `MaxWallTime`) to each root `run_id`.
- `ResolveRootRunID` walks `parent_run_id` links so every child run spawned by delegation or Trigger Rules decrements the shared parent ledger (`RecordUsage`).
- Exceeding any ceiling pauses the ledger (`paused_input_required`), transitions the affected runs to `runs.StatusInputRequired` (`INPUT_REQUIRED`), emits `protocol.EventBudgetPaused`, and trips **Trigger Engine Guard 5** (`budget_exhausted_input_required`) to prevent further automated child runs until an operator calls `ApproveBudgetExtension`.

## PostgreSQL Schema & RLS Isolation

Migration `045_wave2_budget_ledgers.{up,down}.sql` adds:
- `run_budget_ledgers` keyed by `root_run_id`
- `run_budget_charges` audit trail per root/child charge
- Both tables enforce `ENABLE` + `FORCE ROW LEVEL SECURITY` with `mycelis_tenant_isolation` using `mycelis_current_tenant()`.

## Verification Gates

- `cd core && go test -count=1 ./internal/sandbox/... ./internal/triggers/... ./pkg/protocol/...`
- `uv run pytest tests/test_wave2_sandbox_budget_contract.py`
- `uv run inv quality.max-lines --limit 300`
- `uv run inv logging.check-topics`
