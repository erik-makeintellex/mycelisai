# V8.2 Slice D6 Contract: Distributed Execution Layer (Control Plane & Execution Nodes)

> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [Architecture Library Index](ARCHITECTURE_LIBRARY_INDEX.md) | [V8.2 Architecture](../../architecture/v8-2.md) | [Sandbox & Budget Contract](V8_3_SANDBOX_AND_BUDGET_GUARD_CONTRACT.md) | [Dual-Protocol Edge Contract](V8_3_A2A_AND_OTEL_GENAI_CONTRACT.md)

## Table of Contents

<!-- toc -->
- [1. Control Plane <-> Execution Node Contract](#1-control-plane---execution-node-contract)
- [2. NATS Subjects & Event Spine Persistence](#2-nats-subjects--event-spine-persistence)
- [3. Security, Capability, Boundary & Idempotency Rules](#3-security-capability-boundary--idempotency-rules)
- [4. HTTP Control-Plane API](#4-http-control-plane-api)
<!-- /toc -->

## 1. Control Plane <-> Execution Node Contract

Mycelis Core acts as the governed Control Plane, dispatching task envelopes to specialized Execution Nodes (local GPU workers, edge hardware, or remote sandboxes) over NATS and aggregating structured results with optional learning signals:

- **Registry (`core/internal/distributed/registry.go`):** Tenant-scoped Execution Node registry tracking explicit allowlisted capabilities, compute resources (`gpu`, `os`, `arch`, `max_concurrency`), trust classification (`local_trusted` | `edge_governed` | `remote_untrusted`), data boundary (`local_only` | `leaves_org`), and heartbeat liveness TTLs (stale nodes automatically transition to `offline`).
- **Dispatcher (`core/internal/distributed/dispatcher.go`):** Enforces policy validation, idempotency deduplication, economic budget checks, and persistent `mission_events` emission before and after remote task execution.

## 2. NATS Subjects & Event Spine Persistence

All subjects are centralized in `core/pkg/protocol/topics.go` and event types in `core/pkg/protocol/events.go`:

- `swarm.exec.node.register`, `swarm.exec.node.heartbeat`
- `swarm.exec.node.<node_id>.dispatch` (Control Plane -> Execution Node)
- `swarm.exec.node.<node_id>.result` / `swarm.exec.node.*.result` (Execution Node -> Control Plane)
- Persistent audit events (`mission_events`): `exec.node.registered`, `exec.node.dispatched`, `exec.node.completed`, `exec.node.failed`.

## 3. Security, Capability, Boundary & Idempotency Rules

- **Deny-by-Default Capabilities:** Wildcards (`*`, `all`) are stripped fail-closed at registration; dispatch rejects any capability not explicitly allowlisted on the target node (`ErrCapabilityDenied`).
- **Multi-Tenant Isolation:** Nodes belong strictly to a single verified tenant (`ErrCrossTenantNode` on cross-tenant lookup, heartbeat, or dispatch); optional `project_id` is validated via `resolveValidatedProjectContext`.
- **Outbound Data Boundary Enforcement:** Restricted or unclassified payloads cannot be dispatched to a `leaves_org` Execution Node unless explicitly authorized by an `admin`/`owner` principal (`ErrBoundaryBlocked`).
- **Idempotency & Budget Protection:** Every dispatch requires a `4..128` character `idempotency_key` deduplicated per `(tenant_id, idempotency_key)` so retries never duplicate mutating work; optional `BudgetGuard` halts dispatch before execution when the run budget ceiling is reached.

## 4. HTTP Control-Plane API

- `GET /api/v1/execution-nodes` (`viewer`+, tenant-scoped inventory)
- `POST /api/v1/execution-nodes/register` (`admin`+, tenant-scoped node registration)
- `POST /api/v1/execution-nodes/{id}/heartbeat` (`operator`+, tenant-verified heartbeat)
- `POST /api/v1/execution-nodes/dispatch` (`operator`+, server-derived tenant, `admin`+ required for `authorized_external`)
