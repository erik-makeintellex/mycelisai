# Mycelis Product Intent

> Navigation: [Project README](README.md) | [V8.2 Architecture](architecture/v8-2.md) | [UI & Operator Contract](docs/architecture-library/V8_UI_API_AND_OPERATOR_EXPERIENCE_CONTRACT.md)

## Table of Contents

<!-- toc -->
- [North Star Principle](#north-star-principle)
- [Three States of the Same Workspace](#three-states-of-the-same-workspace)
- [Emergent Organization Principle](#emergent-organization-principle)
- [What This Demands of Soma](#what-this-demands-of-soma)
- [What This Demands of the Interface](#what-this-demands-of-the-interface)
- [What This Demands of Architecture and Delivery](#what-this-demands-of-architecture-and-delivery)
<!-- /toc -->

## North Star Principle

The user is not responsible for translating their intentions into the operational language of the system. Soma is responsible for developing a shared understanding of those intentions and manifesting the appropriate capabilities, expertise, organization, and execution necessary to realize them.

The interface reveals complexity as it becomes meaningful, rather than demanding that the user understand complexity before they can begin.

Soma is an executive intelligence, not another chatbot. The interface evolves in response to the depth and nature of the user's intent: a simple question should not require an executive dashboard, and a complex initiative should not be confined to a chat window.

## Three States of the Same Workspace

1. **Intent formation** — A quiet workspace centered on the user's directive (`What do you want to accomplish?` with a large, central directive composer and optional whisper-quiet contextual guidance beneath). No requirement to select a workflow, agent, organization, or deliverable before speaking.
2. **Collaborative understanding** — Soma and the user refine objectives, challenge assumptions, consult relevant expertise, and establish a shared direction. The composer docks cleanly beneath the thread and contextual activity stays inline within the conversation.
3. **Governed manifestation** — When intent requires action, structure, or deliverables, the workspace expands smoothly to expose active agents, teams, approvals, execution progress, artifacts, and decisions alongside the live conversation.

## Emergent Organization Principle

Users should not need to explicitly create an AI Organization before expressing purpose. Through conversation, Soma identifies when a persistent organization, specialized team, or durable initiative would be valuable and proposes its formation for approval.

**The organization becomes a consequence of purpose, rather than a prerequisite for expressing it.**

A persistent organizational context selector stays quietly available for switching or creating contexts on demand without dominating initial entry.

## What This Demands of Soma

1. **Meet the user in plain human language.** Never require a user to know NATS subjects, agent manifests, MCP tool IDs, workflow modes, or team topologies before they can ask for an outcome.
2. **Develop shared understanding before manifesting structure.** When intent is ambiguous or high-impact, clarify calmly in conversation; once aligned, Soma selects or composes the right capabilities, specialists, teams, review gates, and governance posture automatically.
3. **Own the translation from goal to execution.** Capabilities, expertise, organizations, and deliverables are manifested by Soma on the user's behalf—never pushed onto the user as upfront configuration homework.

## What This Demands of the Interface

1. **Direct engagement on entry.** Center the screen on the user's directive (`What do you want to accomplish?`) with a large central composer—never ask the user to choose how to engage before they can simply engage.
2. **Quiet, expandable operational chrome.** Operational status stays quiet and expandable unless degraded or offline; the queue action appears only when concurrent execution becomes relevant; contextual activity lives within the conversation rather than in a detached footer card.
3. **Adaptive depth and collapsible administration.** Simple questions stay uncluttered; complex initiatives expand into the Governed Manifestation workspace; Playbooks (`/playbooks`), Teams (`/teams`), Durable Files (`/resources`), and the collapsible Builder & Administration workspace stay reachable in the left rail without crowding the conversation.

## What This Demands of Architecture and Delivery

1. **Governed manifestation with durable proof.** Every real mutation remains policy-gated, auditable, and backed by verifiable `OutputRef` / `OutputProofEnvelope` artifacts.
2. **Self-hosted sovereignty with enterprise posture.** Local-first WSL/Linux + Rancher Desktop / Kubernetes Helm deployment, multi-role RBAC + OIDC/JWKS, and clean fresh-environment isolation (including browser cache reconciliation via `workspace_epoch`).
3. **Every slice is measured against the North Star.** Before adding any new UI element, prompt chrome, or operator knob to the default surface, ask whether the user needs it before they begin—or whether Soma should manifest it only when meaningful.
