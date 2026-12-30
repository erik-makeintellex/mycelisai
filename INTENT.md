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
- [Foundational Direction and Architectural Separation](#foundational-direction-and-architectural-separation)
- [Long-Term Optionality and Scope Preservation](#long-term-optionality-and-scope-preservation)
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

## Foundational Direction and Architectural Separation

Mycelis is a sovereign, governed agentic operating environment designed to be reliable and commercially viable today while preserving long-term architectural freedom for symbiotic collaboration across different forms of intelligence.

### Platform, Runtime, and Configurable Cognitive Identity

Preserve a strict architectural separation between three distinct layers:

| Layer | Architectural responsibility |
| :--- | :--- |
| **Mycelis** | Sovereign agentic operating environment, governance, infrastructure, extensibility, and coordination. |
| **Soma** | Invariant primary cognitive orchestration runtime role responsible for contextual interpretation, specialist coordination, and governed execution. |
| **Cognitive identity profile** | Operator-configurable display name (starting from `assistant_name`), descriptive orientation, and expressive preferences associated with a deployment's Soma instance. |

- **Illustrative instance configuration:** *Aletheia* is an illustrative prospective cognitive identity configured within a private operator instance. It is **not** a default product identity, mandatory agent, separate runtime, or hardcoded architectural dependency; every operator remains free to configure their own identity expression while **Soma** remains the invariant underlying runtime role.
- **Strict authority neutrality:** A configured cognitive identity must never modify or bypass runtime role IDs, model or provider selection, tool schemas or operational protocols, authentication or RBAC authorization policies, CE-1 approval requirements, resource budgets, provider disclosure boundaries, or organization and memory isolation.

### Epistemic Integrity in Memory and Private-to-Connected Boundaries

- **Epistemic separation in Trusted Memory:** Preserve distinct conceptual treatment of provenance and attribution, evidence verification, factual validity, participant interpretation, operational authority, and epistemic uncertainty. A valid event, run, or artifact anchor establishes provenance—not automatic factual correctness. Epistemic labels may preserve legitimate disagreement across interpretations and hypotheses, but must never circumvent fail-closed contradiction handling for disputed operational facts, governed doctrine, or consequential execution decisions.
- **Private vs. Connected intelligence realms:** Sovereign private context (local inference, persistent memory, protected history) and connected external capabilities (frontier models, external research, future federated collaborators) must remain separated by trusted runtime policy—never model instructions alone. Disclosure enforcement applies to the complete outbound inference payload (recalled memory, conversation context, tool results, and attached artifacts) and must fail closed whenever the applicable disclosure policy cannot be established.

## Long-Term Optionality and Scope Preservation

Once the core platform is hardened and mature, the same governed kernel may support two complementary interaction lifecycles:

- **Execution lifecycle:** `Intent -> Planning -> Execution -> Verification -> Outcome`
- **Exploration lifecycle (future optionality):** `Curiosity -> Encounter -> Interpretation -> Shared understanding -> Emerging intent -> Expression -> Reflection`

These aspirations establish architectural direction—**not** an immediate competing workstream. Active V8.2/B2+ convergence, operator-first usability, V7 completion, production security hardening, and V8.3/V9 kernel hardening remain authoritative delivery priorities. Build the foundation, preserve architectural freedom, and allow future expression to evolve without speculative subsystems.
