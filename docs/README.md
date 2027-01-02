# Documentation
> Navigation: [Project README](../README.md)

Use this page as the clean navigation layer between user guidance, developer guidance, testing guidance, and historical references.

## Docs TOC

- [User Guidance](#user-guidance)
- [Agent and Developer Guidance](#agent-and-developer-guidance)
- [Product and Licensing Guidance](#product-and-licensing-guidance)
- [Testing and Release Guidance](#testing-and-release-guidance)
- [Historical and Migration Inputs](#historical-and-migration-inputs)

## User Guidance

These are the best entry points for someone using Mycelis through the product:

- **User & Operator Guide**: `./USER_GUIDE.md` for end-to-end Soma workspace, Projects & Shared Channels, deliverable packages, live HTML5 preview, memory arbitration, and RBAC
- **User Docs Home**: `./user/README.md`
- **Projects, Workspace & Shared Channels**: `./user/projects.md` for how Workspace, Projects, Shared Channels, and AI Organizations work together
- **Deployment Method Selection**: `./user/deployment-methods.md`
- **Core Concepts**: `./user/core-concepts.md`
- **Using Soma Chat**: `./user/soma-chat.md` for central chat, concrete web-search/team/host-data prompts, outputs, and recovery
- **Workflow Variants And Plan Memory**: `./user/workflow-variants-and-plan-memory.md`
- **Deployments**: `./user/deployments.md` for what is running: standing teams, mission teams, groups, and planned departments
- **Teams**: `./user/teams.md` for team shape and creation guidance
- **Governance & Trust**: `./user/governance-trust.md`
- **Automations**: `./user/automations.md`
- **Resources**: `./user/resources.md` for Connected Tools, MCP structure review, workspace files, AI engines, and governed context
- **Memory**: `./user/memory.md`
- **Settings And Access**: `./user/settings-access.md` for profile/access posture plus Connected Tools/search management boundaries
- **Authentication Modes**: `./user/auth-modes.md` for local owner auth, break-glass recovery, OIDC/OAuth, SAML, Entra ID, Google Workspace, GitHub, and future SCIM enablement
- **System Status & Recovery**: `./user/system-status-recovery.md`
- **Run Timeline**: `./user/run-timeline.md`

## Agent and Developer Guidance

These are the active authority surfaces for contributors changing or reviewing the repo:

- **Repository Entry Point**: `../README.md`
- **Product Intent (North Star)**: `../INTENT.md` for the three-state adaptive workspace and emergent organization contract
- **Repository Standards**: `../AGENTS.md`
- **Active Development State**: `../.state/V8_DEV_STATE.md`
- **Workflow Index**: `./WORKFLOWS.md` for routing from the retired monolithic workflow spec to current focused authority
- **Architecture Library Index**: `./architecture-library/ARCHITECTURE_LIBRARY_INDEX.md`
- **V8 Runtime Contracts**: `./architecture-library/V8_RUNTIME_CONTRACTS.md`
- **V8 Config and Bootstrap Model**: `./architecture-library/V8_CONFIG_AND_BOOTSTRAP_MODEL.md`
- **V8 UI/API and Operator Experience Contract**: `./architecture-library/V8_UI_API_AND_OPERATOR_EXPERIENCE_CONTRACT.md`
- **V8.3 Current-State Convergence PRD**: `./architecture-library/mycelis_soma_updated_prd_v8_3_current_state_convergence.md` for `MYC-RC-000` through `MYC-RC-002` convergence, package output, and promotion planning while state marks those slices active or in review
- **MYC-RC-003 Proof Envelope Delivery Plan**: `./architecture-library/MYC_RC_003_PROOF_ENVELOPE_DELIVERY_PLAN.md` for the proof-envelope architecture, team ownership, and Windows-managed evidence lane (`MYC-RC-003A` accepted)
- **MYC-RC-004 Delivery Experience Plan**: `./architecture-library/MYC_RC_004_DELIVERY_EXPERIENCE_PLAN.md` for company starter templates, Deployments, and governed config view/clone/apply (accepted on the Windows proof lane)
- **V8.1 Living Organization Baseline**: `./architecture-library/V8_1_LIVING_ORGANIZATION_ARCHITECTURE.md`
- **V8 Memory Layer + Reflection Contract**: `./architecture-library/V8_MEMORY_LAYER_AND_REFLECTION_DELIVERY_CONTRACT.md`
- **V8 Trusted Memory Arbitration Contract**: `./architecture-library/V8_TRUSTED_MEMORY_ARBITRATION_AND_TEAM_VECTOR_CONTRACT.md`
- **V8 Teamed Agentry Workflow Advantage**: `./architecture-library/V8_TEAMED_AGENTRY_WORKFLOW_ADVANTAGE.md`
- **V8 Workflow Variants And Reboot Proof Set**: `./architecture-library/V8_WORKFLOW_VARIANTS_AND_REBOOT_PROOF_SET.md`
- **V8 Universal Soma And Context Model PRD**: `./architecture-library/V8_UNIVERSAL_SOMA_AND_CONTEXT_MODEL_PRD.md`
- **V8.2 User Management And Enterprise Auth Module**: `./architecture-library/V8_2_USER_MANAGEMENT_AND_ENTERPRISE_AUTH_MODULE.md`
- **V8 Home Docker Compose Runtime**: `./architecture-library/V8_HOME_DOCKER_COMPOSE_RUNTIME.md`
- **V8 Self-Hosted Runtime Delivery Program**: `./architecture-library/V8_SELF_HOSTED_RUNTIME_DELIVERY_PROGRAM.md`
- **V8 Mycelis Search Capability Delivery Plan**: `./architecture-library/V8_MYCELIS_SEARCH_CAPABILITY_DELIVERY_PLAN.md`
- **V8 Compose Personal Owner Deployment Test Plan**: `./architecture-library/V8_COMPOSE_PERSONAL_OWNER_DEPLOYMENT_TEST_PLAN.md`
- **V8 MVP Media, Team Output, And Template Registry**: `./architecture-library/V8_MVP_MEDIA_TEAM_OUTPUT_AND_TEMPLATE_REGISTRY.md`
- **V8.3 Durable Execution & Replay Contract (Wave 1)**: `./architecture-library/V8_3_DURABLE_EXECUTION_AND_REPLAY_CONTRACT.md`
- **V8.3 Ephemeral Sandboxes & Economic Guards Contract (Wave 2)**: `./architecture-library/V8_3_SANDBOX_AND_BUDGET_GUARD_CONTRACT.md`
- **V8.3 Streaming Router & Parallel Read-Only Tools Contract (Wave 3)**: `./architecture-library/V8_3_STREAMING_AND_PARALLEL_TOOLS_CONTRACT.md`
- **V8.3 Dual-Protocol Edge Contract — A2A v1.0 & OTel GenAI (Wave 4)**: `./architecture-library/V8_3_A2A_AND_OTEL_GENAI_CONTRACT.md`
- **V8.2 Slice D6 Distributed Execution Contract**: `./architecture-library/V8_3_DISTRIBUTED_EXECUTION_CONTRACT.md`
- **AetherRF Optional Station Connector Contract**: `./architecture-library/AETHERRF_CONNECTOR_CONTRACT.md`
- **API Reference & V8.2/V8.3 Extensions**: `./API_REFERENCE.md` and `./API_V8_3_REFERENCE.md`
- **V8.2 Production Architecture Target / B2+ Delivery Frame**: `../architecture/v8-2.md`
- **Operations**: `./architecture/OPERATIONS.md`
- **Local Dev Workflow**: `./LOCAL_DEV_WORKFLOW.md`
- **Logging Standard**: `./logging.md`

## Product and Licensing Guidance

Use these when the goal is product packaging, edition posture, or the paid-vs-self-hosted boundary:

- **Licensing & Editions**: `./licensing.md`
- **Governance System**: `./governance.md`
- **Governance & Trust**: `./user/governance-trust.md`
- **V8 Multi-User Identity + Soma Tenancy**: `./architecture-library/V8_MULTI_USER_IDENTITY_AND_SOMA_TENANCY.md`
- **V8.2 User Management And Enterprise Auth Module**: `./architecture-library/V8_2_USER_MANAGEMENT_AND_ENTERPRISE_AUTH_MODULE.md`
- **V8 Trusted Memory Arbitration Contract**: `./architecture-library/V8_TRUSTED_MEMORY_ARBITRATION_AND_TEAM_VECTOR_CONTRACT.md`

## Testing and Release Guidance

Use these when the goal is verification, release proof, or workflow-complete validation:

- **Testing Guide**: `./TESTING.md`
- **Remote User Testing Runbook**: `./REMOTE_USER_TESTING.md`
- **V8 Compose Personal Owner Deployment Test Plan**: `./architecture-library/V8_COMPOSE_PERSONAL_OWNER_DEPLOYMENT_TEST_PLAN.md`
- **V8 UI Testing Agentry Product Contract**: `./architecture-library/V8_UI_TESTING_AGENTRY_PRODUCT_CONTRACT.md`
- **V8 UI Team Full Test Set**: `./architecture-library/V8_UI_TEAM_FULL_TEST_SET.md`
- **V8 MVP Media, Team Output, And Template Registry**: `./architecture-library/V8_MVP_MEDIA_TEAM_OUTPUT_AND_TEMPLATE_REGISTRY.md`
- **Governance System**: `./governance.md`

## Historical and Migration Inputs

Migration inputs and historical references:

Use these only when migration-era assumptions need cross-checking:

- **Target Deliverable V7**: `./architecture-library/TARGET_DELIVERABLE_V7.md`
- **System Architecture V7**: `./architecture-library/SYSTEM_ARCHITECTURE_V7.md`
- **Execution And Manifest Library V7**: `./architecture-library/EXECUTION_AND_MANIFEST_LIBRARY_V7.md`
- **Intent To Manifestation And Team Interaction V7**: `./architecture-library/INTENT_TO_MANIFESTATION_AND_TEAM_INTERACTION_V7.md`
- **UI And Operator Experience V7**: `./architecture-library/UI_AND_OPERATOR_EXPERIENCE_V7.md`
- **Delivery Governance And Testing V7**: `./architecture-library/DELIVERY_GOVERNANCE_AND_TESTING_V7.md`
- **Team Execution And Global State Protocol V7**: `./architecture-library/TEAM_EXECUTION_AND_GLOBAL_STATE_PROTOCOL_V7.md`
- **V7 Architecture PRD Index**: `../architecture/mycelis-architecture-v7.md`
- **Legacy V7 Development State**: `../.state/V7_DEV_STATE.md`
- **NATS Signal Standard V7**: `./architecture/NATS_SIGNAL_STANDARD_V7.md`
- **Soma-Council Engagement Protocol V7**: `./architecture/SOMA_COUNCIL_ENGAGEMENT_PROTOCOL_V7.md`
- **Workflow Composer Delivery Plan V7**: `./architecture/WORKFLOW_COMPOSER_DELIVERY_V7.md`
- **UI Target + Transaction Contract V7**: `./architecture/UI_TARGET_AND_TRANSACTION_CONTRACT_V7.md`
- **Architecture Specs**: `./architecture/` (`OVERVIEW.md`, `BACKEND.md`, `FRONTEND.md`, `OPERATIONS.md`)
- **Agent Source Instantiation Template**: `./architecture/AGENT_SOURCE_INSTANTIATION_TEMPLATE_V7.md`
- **Agentry Template Marketplace + Custom Templating**: `./architecture/AGENTRY_TEMPLATE_MARKETPLACE_AND_CUSTOM_TEMPLATING_V7.md`
- **Archive Index (Historical / Non-authoritative)**: `./archive/README.md`

Top detailed framework memory surfaces for active V8 work:
1. `./architecture-library/V8_CONFIG_AND_BOOTSTRAP_MODEL.md`
2. `./architecture-library/V8_RUNTIME_CONTRACTS.md`
3. `./architecture-library/ARCHITECTURE_LIBRARY_INDEX.md`
4. `./architecture-library/V8_UI_API_AND_OPERATOR_EXPERIENCE_CONTRACT.md`
5. `./architecture-library/MYC_RC_003_PROOF_ENVELOPE_DELIVERY_PLAN.md` for proof-envelope delivery (`MYC-RC-003A` accepted); `./architecture-library/MYC_RC_004_DELIVERY_EXPERIENCE_PLAN.md` for delivery experience
6. `./architecture-library/mycelis_soma_updated_prd_v8_3_current_state_convergence.md` for `MYC-RC-000` through `MYC-RC-003` convergence work
7. `./architecture-library/V8_1_LIVING_ORGANIZATION_ARCHITECTURE.md`
8. `../.state/V8_DEV_STATE.md`
9. `./TESTING.md`
10. `./architecture/OPERATIONS.md`
11. `./architecture-library/SYSTEM_ARCHITECTURE_V7.md` when migration-era runtime assumptions need cross-checking

Guidance rules:
- user guidance should stay focused on using the product, not implementation internals
- agent/developer guidance should point to active V8 authority before V7 migration material
- testing guidance should point to durable verification contracts rather than temporary execution notes
- V8.2/B2+-aligned work should stay modular and name its owning boundary before it changes runtime, memory, workflow, capability, UI, user/auth, or governance behavior
- `./archive/README.md` is historical context only and should not drive active implementation
- any slice that changes runtime, validation, API meaning, or memory/governance posture must review and update the matching docs set in the same change, including the trusted-memory contract when that posture is touched
