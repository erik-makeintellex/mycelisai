import { beforeEach, describe, expect, it } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { useCortexStore } from "@/store/useCortexStore";
import { SomaManifestationPanel } from "@/components/soma/SomaManifestationPanel";
import { MANIFESTATION_ASPECT_REGISTRY } from "@/components/soma/manifestation/registry";
import type {
  ManifestationAspectDescriptor,
  ManifestationSnapshot,
} from "@/components/soma/manifestation/types";

const BASE_SNAPSHOT: ManifestationSnapshot = {
  organizations: [],
  proposals: [],
  teams: [],
  runs: [],
  artifacts: [],
};

describe("SomaManifestationPanel Composable Aspect Architecture", () => {
  beforeEach(() => {
    useCortexStore.setState({ advancedMode: false });
  });

  it("hides empty aspects and omits the quick-jump nav strip when fewer than 3 aspects are active", () => {
    render(
      <SomaManifestationPanel
        snapshot={{
          ...BASE_SNAPSHOT,
          teams: [{ id: "t1", name: "Launch Strategy", roleSummary: "1 active specialist" }],
        }}
      />,
    );

    expect(screen.getByTestId("manifestation-teams-section")).toBeDefined();
    expect(screen.queryByTestId("manifestation-aspect-nav")).toBeNull();
    expect(screen.queryByTestId("manifestation-pause-section")).toBeNull();
    expect(screen.queryByTestId("manifestation-sandbox-section")).toBeNull();
  });

  it("renders kernel pause and sandbox diff aspects in plain English with proof details tucked behind View Proof Details", () => {
    render(
      <SomaManifestationPanel
        snapshot={{
          ...BASE_SNAPSHOT,
          teams: [{ id: "t1", name: "Delivery Team", roleSummary: "Coordinating release" }],
          pauses: [
            {
              id: "budget-1",
              reason: "budget_ceiling",
              headline: "Paused at your run spending limit",
              nextStep: "Approve an additional $2.00 to continue from the last saved step.",
              runId: "run-budget-77",
              stepIndex: 4,
              budgetSummary: "120k/120k tokens ($2.00 cap)",
            },
          ],
          sandboxDiffs: [
            {
              id: "diff-1",
              summary: "Updated release notes and deployment config",
              fileCount: 2,
              verified: true,
              branch: "mycelis/run/run-budget-77/lead",
              paths: ["docs/release-notes.md", "config/deploy.yaml"],
            },
          ],
        }}
      />,
    );

    // >= 3 active aspects renders compact jump navigation
    expect(screen.getByTestId("manifestation-aspect-nav")).toBeDefined();
    expect(screen.getByTestId("manifestation-pause-section")).toBeDefined();
    expect(screen.getByTestId("manifestation-sandbox-section")).toBeDefined();

    // Default Operator Mode hides technical proof identifiers until expanded
    const panelText = screen.getByTestId("soma-manifestation-panel").textContent ?? "";
    expect(panelText).toContain("Paused at your run spending limit");
    expect(panelText).toContain("Limit reached");
    expect(panelText).toContain("Updated release notes and deployment config");
    expect(panelText).toContain("Isolated & checked");
    expect(panelText).not.toContain("run-budget-77");
    expect(panelText).not.toContain("mycelis/run/run-budget-77/lead");

    // Clicking View Proof Details reveals governed technical details on demand
    fireEvent.click(screen.getByTestId("pause-proof-budget-1-toggle"));
    expect(screen.getByTestId("pause-proof-budget-1-content").textContent).toContain("run-budget-77");
    expect(screen.getByTestId("pause-proof-budget-1-content").textContent).toContain("checkpoint_step: 4");

    fireEvent.click(screen.getByTestId("sandbox-proof-diff-1-toggle"));
    expect(screen.getByTestId("sandbox-proof-diff-1-content").textContent).toContain(
      "mycelis/run/run-budget-77/lead",
    );
  });

  it("auto-expands proof details in Advanced Mode and supports composing custom aspects via registry", () => {
    useCortexStore.setState({ advancedMode: true });
    const customAspect: ManifestationAspectDescriptor = {
      id: "learning_candidates",
      label: "Learning Candidates",
      shortLabel: "Learning",
      priority: 15,
      isVisible: () => true,
      getCount: () => 1,
      render: () => <div data-testid="custom-learning-aspect">1 procedure ready for review</div>,
    };

    render(
      <SomaManifestationPanel
        aspects={[...MANIFESTATION_ASPECT_REGISTRY, customAspect]}
        snapshot={{
          ...BASE_SNAPSHOT,
          pauses: [
            {
              id: "cp-1",
              reason: "restart",
              headline: "Saved run checkpoint ready",
              nextStep: "Resume without re-running completed steps.",
              runId: "run-resume-9",
              stepIndex: 2,
            },
          ],
        }}
      />,
    );

    expect(screen.getByTestId("custom-learning-aspect")).toBeDefined();
    expect(screen.getByTestId("pause-proof-cp-1-content").textContent).toContain("run-resume-9");
  });
});
