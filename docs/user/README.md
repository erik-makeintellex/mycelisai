# User Docs Home
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md)

Use this page when you want to operate Mycelis through the product instead of reading backend or implementation details.

## TOC

- [Start Here](#start-here)
- [Core Workflows](#core-workflows)
- [Setup And Recovery](#setup-and-recovery)
- [Advanced User Surfaces](#advanced-user-surfaces)

## Start Here

For most user testing and daily operation, start with Soma in the **three-state adaptive workspace** (`Intent formation` -> `Collaborative understanding` -> `Governed manifestation`):

1. Open the Soma **Workspace** (`/dashboard`), select or create a **Project** (`/projects`), or pick a starter from **Playbooks** (`/playbooks`).
2. Ask for the outcome you want in plain language (or pick a quiet starter pill).
3. Let Soma propose the smallest useful team, direct answer path, durable Project (`create_project`), or emergent AI Organization formation (`create_organization`).
4. Review visible outputs in chat, **Formed Organizations**, team lead workspaces, or retained deliverables.
5. Use Settings, Resources, or Memory only when the workflow calls for them.

The normal product path is not "configure every backend component first." It is "tell Soma the goal, review the proposed execution shape, and inspect outputs."

For a single-page product walkthrough, see the [User & Operator Guide](../USER_GUIDE.md). For product direction and boundaries, see [Intent](../../INTENT.md).

Concrete requests Soma should understand when the matching capability is configured:

- "Search the web for the latest changes in self-hosted AI agent products, summarize the findings, and cite sources."
- "Create a small temporary team for this review and bring the retained output back here."
- "Ask the active teams for blockers and tell me which workflow needs attention first."
- "Use host data under `workspace/shared-sources` and list which files shaped the answer."
- "Review the current MCP tool structure and recommend which agents should have which tools."
- "Review my request against prior context, infer the action, and ask me to confirm before you execute."
- "Review private service or private data boundaries, name the protection reason, and ask before using credentials, customer data, or recurring behavior."

## Core Workflows

- [User & Operator Guide](../USER_GUIDE.md): concise end-to-end overview of Soma, Projects & Shared Channels, `/playbooks`, deliverable packages, emergent organizations, and RBAC posture.
- [Projects, Workspace & Shared Channels](projects.md): durable project contexts, isolated threads, opt-in shared channel subscriptions, and intent-driven project formation (`create_project`).
- [Using Soma Chat](soma-chat.md): central Soma chat, three-state workspace, multi-line prompting, concrete search/team/host-data prompts, generated outputs, team handoffs, and failure recovery.
- [Workflow Variants And Plan Memory](workflow-variants-and-plan-memory.md): when direct Soma is enough, when a team matters, and how to keep plans through a reboot.
- [Deployments](deployments.md): unified live hub (`/deployments`, also reached via `Teams` in the primary rail) for standing teams, mission teams, groups, planned departments, and deliverable previews.
- [Teams](teams.md): compact team creation, lead-centered workflow, and broad-ask lane splitting.
- [Core Concepts](core-concepts.md): operator-language explanation of Soma, Council, teams, memory, and governance.
- [Resources](resources.md): Durable Files deliverables, private/context content, MCP tool structure, workspace files, AI engines, Knowledge, and Connected Tools activity.
- [Memory](memory.md): semantic search across all five canonical layers, promote/resolve-conflict controls, retained knowledge, and continuity boundaries.
- [Settings And Access](settings-access.md): profile, People & Access, 4-tier RBAC, AI Engines presets, auth-provider posture, access-denied recovery, and connected-tool/search management boundaries.
- [Authentication Modes](auth-modes.md): 4-tier local API keys, break-glass recovery, live HS256 & RS256/JWKS OIDC bearer validation, plus planned SAML/Entra/Google/GitHub/SCIM enablement.

## Setup And Recovery

- [Deployment Method Selection](deployment-methods.md): choose Docker Compose, local `k3d`, enterprise self-hosted Kubernetes, or edge/binary deployment by target environment.
- [System Status & Recovery](system-status-recovery.md): health checks, degraded states, and recovery expectations.
- [Governance & Trust](governance-trust.md): approval posture, risk classes, and audit visibility.
- [Run Timeline](run-timeline.md): reading workflow activity, message-bus summaries, execution timelines, and outcome history.

## Advanced User Surfaces

- [Automations](automations.md): inspect active reviews, checks, triggers, and approval-facing automation behavior.
- [Meta-Agent & Blueprints](meta-agent-blueprint.md): advanced blueprint and mission planning language when you need graph-level detail.
