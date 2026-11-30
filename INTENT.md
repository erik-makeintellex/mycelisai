# Mycelis Product Intent

> Navigation: [Project README](README.md) | [V8.2 Architecture](architecture/v8-2.md) | [UI & Operator Contract](docs/architecture-library/V8_UI_API_AND_OPERATOR_EXPERIENCE_CONTRACT.md)

## Table of Contents

<!-- toc -->
- [North Star Principle](#north-star-principle)
- [What This Demands of Soma](#what-this-demands-of-soma)
- [What This Demands of the Interface](#what-this-demands-of-the-interface)
- [What This Demands of Architecture and Delivery](#what-this-demands-of-architecture-and-delivery)
<!-- /toc -->

## North Star Principle

The user is not responsible for translating their intentions into the operational language of the system. Soma is responsible for developing a shared understanding of those intentions and manifesting the appropriate capabilities, expertise, organization, and execution necessary to realize them.

The interface reveals complexity as it becomes meaningful, rather than demanding that the user understand complexity before they can begin.

## What This Demands of Soma

1. **Meet the user in plain human language.** Never require a user to know NATS subjects, agent manifests, MCP tool IDs, workflow modes, or team topologies before they can ask for an outcome.
2. **Develop shared understanding before manifesting structure.** When intent is ambiguous or high-impact, clarify calmly in conversation; once aligned, Soma selects or composes the right capabilities, specialists, teams, review gates, and governance posture automatically.
3. **Own the translation from goal to execution.** Capabilities, expertise, organizations, and deliverables are manifested by Soma on the user's behalf—never pushed onto the user as upfront configuration homework.

## What This Demands of the Interface

1. **Clean front door first.** Opening Mycelis leads directly to a calm, focused conversation with Soma—free of idle status cards, operational telemetry streams, playbook walls, or internal system jargon (`Standing Council`, `Executive Workspace`, raw channel names).
2. **Reveal complexity only as it becomes meaningful.** Proposals, approval gates, active teams, causal summaries, and verified outputs appear when Soma actually creates or acts on them.
3. **Dedicated navigation for deeper windows.** Playbooks & Deliverable Starters (`/playbooks`), Teams (`/teams` -> `/deployments`), Durable Files (`/resources`), and builder/runtime depth (`Advanced: On` -> `/activity`, `/runs`, `/memory`, `/groups`, `/automations`, `/system`, `/docs`) stay one click away in the left navigation rail without crowding the conversation.

## What This Demands of Architecture and Delivery

1. **Governed manifestation with durable proof.** Every real mutation remains policy-gated, auditable, and backed by verifiable `OutputRef` / `OutputProofEnvelope` artifacts.
2. **Self-hosted sovereignty with enterprise posture.** Local-first WSL/Linux + Rancher Desktop / Kubernetes Helm deployment, multi-role RBAC + OIDC/JWKS, and clean fresh-environment isolation (including browser cache reconciliation via `workspace_epoch`).
3. **Every slice is measured against the North Star.** Before adding any new UI element, prompt chrome, or operator knob to the default surface, ask whether the user needs it before they begin—or whether Soma should manifest it only when meaningful.
