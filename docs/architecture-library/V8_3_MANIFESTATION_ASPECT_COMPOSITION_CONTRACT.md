# V8.3 Manifestation Aspect Composition Contract
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [Architecture Library](ARCHITECTURE_LIBRARY_INDEX.md)

> Status: Canonical UI Composition Contract
> Last Updated: 2026-12-27
> Owning Lane: Team D (Interface, UX & Docs) with Soma Workspace Alignment ([INTENT.md](../../INTENT.md))

## TOC

- [Purpose And North Star Alignment](#purpose-and-north-star-alignment)
- [Why Composable Aspects Replace Monolithic Panels](#why-composable-aspects-replace-monolithic-panels)
- [Composition Architecture](#composition-architecture)
- [Aspect Visibility And Default vs Advanced Disclosure](#aspect-visibility-and-default-vs-advanced-disclosure)
- [Wave 1 To Wave 4 Manifestation Roadmap](#wave-1-to-wave-4-manifestation-roadmap)
- [Store And Theme Invariants](#store-and-theme-invariants)
- [Verification Contract](#verification-contract)

## Purpose And North Star Alignment

Per [Product Intent](../../INTENT.md), the Soma workspace evolves across three progressive states without forcing upfront configuration:
1. **Intent formation** — centered directive composer.
2. **Collaborative understanding** — conversation thread plus inline contextual activity (`SomaInlineActivity`).
3. **Governed manifestation** — split workspace revealing `SomaManifestationPanel` alongside conversation only when real structure, approvals, runs, outputs, or kernel governance states exist.

This contract standardizes how `SomaManifestationPanel` composes diverse manifestation aspects cleanly so new V8.3/V9 kernel capabilities appear only when meaningful, stay plain-English by default, and keep every component strictly under the 300-line quality gate.

## Why Composable Aspects Replace Monolithic Panels

Previously, `interface/components/soma/SomaManifestationPanel.tsx` inlined five hardcoded `<section>` blocks (`organizations`, `proposals`, `teams`, `runs`, `artifacts`) in 235 lines, leaving almost no headroom under the 300-line cap and coupling presentation directly to panel layout.

Decomposing State 3 into a declarative **Manifestation Aspect Registry** ensures:
- Each aspect owns a single focused renderer (`<150` lines) wrapped in a shared `ManifestationAspectFrame`.
- Empty aspects never render chrome or placeholders (zero empty-dashboard clutter).
- Adding a new manifestation aspect (checkpoint pause, sandbox diff, budget guard, learning candidate, or A2A external task) requires adding one typed renderer and one registry descriptor—never growing a monolith.
- When 3 or more aspects manifest simultaneously, a compact top aspect-jump bar lets the operator move straight to the aspect needing attention.

## Composition Architecture

All State 3 manifestation primitives live under `interface/components/soma/manifestation/`:

| Module | Responsibility |
| :--- | :--- |
| `types.ts` | Canonical `ManifestationAspectKey`, `ManifestationSnapshot` (core + optional kernel slices), `ManifestationAspectDescriptor`, and `ManifestationAspectProps`. |
| `ManifestationAspectFrame.tsx` | Shared Midnight Cortex section frame (`data-testid`, icon, heading, count pill, optional header action, optional collapsible `[View Proof Details]` drawer). |
| `CoreManifestationAspects.tsx` | Presentational aspect cards for `organizations`, `proposals`, `teams`, `runs`, and `artifacts`, preserving all existing `data-testid` contracts and human-readable labels. |
| `KernelManifestationAspects.tsx` | Composable outcome-first cards for `budget_guard` / durable pause checkpoints (`input_required`) and `sandbox_diffs` (isolated workspace edits awaiting promotion), with raw technical proof tucked behind `[View Proof Details]` or Advanced Mode. |
| `registry.tsx` | Ordered `MANIFESTATION_ASPECT_REGISTRY` with `id`, `label`, `priority`, `isVisible(snapshot)`, `getCount(snapshot)`, and `render(props)`. |
| `../SomaManifestationPanel.tsx` | Thin compositional shell (`<100` LOC) resolving visible aspects from the registry (or an injected custom list) and rendering an optional compact jump strip when `>= 3` aspects are active. |

## Aspect Visibility And Default vs Advanced Disclosure

| Aspect Key | Priority | Default Operator Mode (Plain English) | `[View Proof Details]` / Advanced Mode |
| :--- | :---: | :--- | :--- |
| `organizations` | 10 | Formed AI Organization card with purpose + `Open organization` CTA | Organization ID / runtime metadata |
| `proposals` | 20 | Outcome summary, team/agent count, human permission badges, `Awaiting approval` / `Needs review` | Raw risk level badge, confirm token / proof ID |
| `pause_state` | 25 | Plain-English pause reason (*"Paused at spending limit"* or *"Waiting for your approval to resume"*) + clear next step | Checkpoint step index, token/cost ledger breakdown, root `run_id` |
| `sandbox_diffs` | 30 | Outcome-first file summary (*"3 files ready to review and save"*) + verification posture | Worktree branch, relative paths, line diff summary, collision status |
| `teams` | 40 | Humanized team / advisor names and role summary + `Open Teams` link | Internal team/member identifiers |
| `runs` | 50 | Plain-English run stage (*"Active Run"*, *"Awaiting Approval"*, *"Proof Verified"*) + timeline link | Raw `run_id` UUID |
| `artifacts` | 60 | Humanized deliverable title + `Verified` badge | Storage path (`deliverables/...`), SHA-256 readback details |

## Wave 1 To Wave 4 Manifestation Roadmap

- **Wave 1 (Durable Pause / Hydrate):** Populates `pause_state` whenever `mission_runs.status` enters `input_required` or `auth_required`, showing resume readiness without exposing `run_steps` internals by default.
- **Wave 2 (Sandboxes & Budget Ceilings):** Populates `sandbox_diffs` when a Tier 1 worktree or Tier 2 container has unpromoted edits, and populates `pause_state` with budget-ceiling controls when Guard 5 pauses execution.
- **Wave 3 (Streaming & Parallel Safe Tools):** Streams live token prose into the conversation bubble and plain-English concurrent tool pills into `SomaInlineActivity` via a new `cortexStoreTokenStreamSlice.ts` (keeping `cortexStoreMissionChatSlice.ts` under 300 lines).
- **Wave 4 (A2A v1.0 & OTel):** Surfaces external A2A task status badges through the same `runs` / `pause_state` aspects without adding a separate protocol-specific dashboard.

## Store And Theme Invariants

- All shared state remains in `interface/store/useCortexStore.ts` composed from modular `<300`-line slices (`cortexStoreTokenStreamSlice.ts`, `cortexStoreKernelGovernanceSlice.ts`).
- Strict **Midnight Cortex** styling tokens (`bg-cortex-bg`, `bg-cortex-surface`, `border-cortex-border`, `text-cortex-text-main`, `text-cortex-text-muted`, `text-cortex-primary`); zero `bg-white`.
- Default Operator Mode must never leak raw `run_id` UUIDs, raw `deliverables/...` file paths, raw `council-*` slugs, or raw NATS subjects.

## Verification Contract

- Preserve all State 1/2/3 assertions in `interface/__tests__/soma/SomaThreeStateWorkspace.test.tsx`.
- Verify composable aspect rendering, progressive disclosure, Default vs. `[View Proof Details]` / Advanced Mode boundaries, and custom registry extensibility in `interface/__tests__/soma/SomaManifestationComposition.test.tsx`.
- Pass `uv run inv quality.max-lines --limit 300`, `vitest`, and `next build`.
