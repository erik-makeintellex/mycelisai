# Automations
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md)

> Workflow control surface for trigger rules, approvals, and advanced workflow tools.

---

## Overview

Open `/automations`.

Current tabs:

| Tab | Purpose |
|-----|---------|
| Active Automations | Actionable hub (available now + coming soon scheduler state) |
| Trigger Rules | Event-driven mission routing rules |
| Approvals | Governance review queue and policy controls |
| Shared Teams (Advanced) | Operational shared-team visibility |
| Workflow Builder (Advanced) | Lower-level workflow structure editing |

---

## Active Automations (Automation Hub)

This tab is intentionally non-empty, even when scheduler is not active.

Layout:
- **Available Now** cards (Trigger Rules, Approvals, plus advanced Shared Teams and Workflow Builder when Advanced mode is on)
- **Coming Soon** scheduler panel (roadmap state, not an error)
- primary CTA: **Set Up Your First Automation Chain**

Default chain guidance:
1. Create Trigger
2. Set Propose Mode
3. Route to Team
4. Review Approval
5. Execute

### Team Instantiation Wizard

Use **Open Wizard** in Active Automations to launch a guided flow:
1. Objective
2. Profile
3. Readiness
4. Launch

The wizard is the fastest path when you want a new team scaffolded from intent instead of manual setup.

---

## Trigger Rules

Trigger rules evaluate mission/event activity and decide whether to route new work.

Typical fields:
- name
- event pattern/type
- condition predicate (fail-closed evaluation)
- target mission
- mode (`propose` or `auto_execute` when policy and role allow)
- cooldown/depth/concurrency guards

### Trigger Safety, Conditions & In-Place Editing (Slice D1)

- **Fail-closed condition evaluation:** Rules can guard execution using structured JSON predicates (`eq`, `neq`, `contains`, `in`) or inline clause syntax (`key=value`, `key!=value`, `key~=substring`). Malformed conditions or missing target fields always fail closed and skip firing rather than silently matching.
- **Role-gated `auto_execute` RBAC:** Creating or updating a rule in `auto_execute` mode requires `admin` or `owner` role. Requests from `operator` or `viewer` principals return `403 Forbidden`.
- **In-place rule editing:** Click the pencil edit button on any rule card to update its pattern, condition, target mission, guards, or mode directly in place (`PUT /api/v1/triggers/{id}`) without deleting and recreating the rule.

Safety posture:
- start in `propose`
- move to `auto_execute` only after validation and with `admin`/`owner` authority

---

## Approvals

Approvals is the governance queue.

You review:
- low-trust or governed mutation proposals
- propose-mode trigger outcomes
- manual mutation proposals from Workspace flows

### Deterministic Risk/Role-Aware Approval Chains (Slice D2)

Governed actions route through deterministic, risk- and role-aware approval chains rather than placeholder gates (replacing the legacy `"future_role_gate"` stub):

- `operator_review` — routine bounded mutations requiring operator confirmation
- `team_lead_approval` — team-scoped or multi-member workflow changes
- `admin_approval` — elevated policy, automation, or external-capability actions
- `owner_approval` — highest-risk security, auth, or organization-wide mutations

Core actions:
- approve
- reject
- inspect structured payload details and human-readable permission labels

If a fetch fails (Core unreachable, a non-OK response, or an unexpected payload), Trigger Rules, Approvals, Policy, and the Audit log now show a load-failure message with Retry instead of an empty list.

---

## Shared Teams (Advanced Mode)

Shared Teams surfaces operational readiness:
- online agent count
- heartbeat recency
- health indicators
- quick actions (chat/runs/wiring/logs)

Use this tab for fast diagnosis when execution paths degrade.

Quick actions on each team card:
- Open chat
- View runs
- View wiring
- View logs

---

## Workflow Builder (Advanced Mode)

Advanced Mode enables the Workflow Builder tab.
This is the graph-level authoring and editing surface for advanced workflow structure.

---

## Scheduler Status

Scheduler capabilities are represented as planned/coming-soon where applicable.
This should appear as roadmap context, not a dead error state.

---

## What "Healthy" Looks Like

For the current V8.2 / V8.3 (`v1.3.0`) UX baseline, `/automations` should show:
- Active Automations tab content with the Automation Hub
- **Set Up Your First Automation Chain** primary CTA
- **Open Wizard** control in the Guided Setup panel
- Trigger rule cards with fail-closed condition display, in-place pencil editing (`PUT /api/v1/triggers/{id}`), and 5-guard enforcement (cooldown, recursion depth, concurrency, condition, plus Wave 2 hierarchical Economic Budget Guard 5 pausing cleanly to `INPUT_REQUIRED`)

If those are missing, verify you are on the current build and then refresh the app session.
