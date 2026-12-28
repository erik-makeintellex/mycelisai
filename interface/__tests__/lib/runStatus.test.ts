import { describe, expect, it } from "vitest";
import { formatHumanActivityEvent } from "@/lib/activityLabels";
import {
  formatRunStatusLabel,
  inferRunStatusFromEvents,
  isActiveOrPausedRunStatus,
  normalizeRunStatus,
  runStatusBadgeClass,
} from "@/lib/runStatus";
import { buildRunLifecycleStages } from "@/components/runs/RunStageProgressStrip";

describe("Canonical V8.3 RunStatus & Event UI Alignment", () => {
  it("normalizes all 8 canonical statuses and legacy cancelled spelling cleanly", () => {
    expect(normalizeRunStatus("cancelled")).toBe("canceled");
    expect(formatRunStatusLabel("input_required")).toBe("Needs decision");
    expect(formatRunStatusLabel("auth_required")).toBe("Access required");
    expect(formatRunStatusLabel("rejected")).toBe("Declined");
    expect(isActiveOrPausedRunStatus("input_required")).toBe(true);
    expect(isActiveOrPausedRunStatus("auth_required")).toBe(true);
    expect(isActiveOrPausedRunStatus("completed")).toBe(false);
    expect(runStatusBadgeClass("input_required")).toContain("cortex-warning");
    expect(runStatusBadgeClass("rejected")).toContain("cortex-danger");
  });

  it("infers hibernate/hydrate lifecycle status transitions from mission events", () => {
    expect(
      inferRunStatusFromEvents([
        { event_type: "mission.started" },
        { event_type: "step.recorded" },
        { event_type: "run.hibernated" },
      ]),
    ).toBe("input_required");

    expect(
      inferRunStatusFromEvents([
        { event_type: "mission.started" },
        { event_type: "run.hibernated" },
        { event_type: "run.hydrated" },
      ]),
    ).toBe("running");

    expect(
      inferRunStatusFromEvents([
        { event_type: "mission.started" },
        { event_type: "mission.cancelled" },
      ]),
    ).toBe("canceled");
  });

  it("formats Wave 1 kernel events in plain English and tracks hibernate/hydrate stages", () => {
    const stepText = formatHumanActivityEvent({
      event_type: "step.recorded",
      source_agent: "admin",
    });
    const hibText = formatHumanActivityEvent({
      event_type: "run.hibernated",
      source_agent: "admin",
    });
    const hydText = formatHumanActivityEvent({
      event_type: "run.hydrated",
      source_agent: "admin",
    });
    expect(stepText).toContain("saved a durable execution step");
    expect(hibText).toContain("paused and saved progress");
    expect(hydText).toContain("resumed from saved progress");

    const pausedStages = buildRunLifecycleStages([
      {
        id: "e1",
        run_id: "r1",
        tenant_id: "default",
        event_type: "mission.started",
        severity: "info",
        emitted_at: "2026-12-27T18:00:00Z",
      },
      {
        id: "e2",
        run_id: "r1",
        tenant_id: "default",
        event_type: "run.hibernated",
        severity: "info",
        emitted_at: "2026-12-27T18:00:05Z",
      },
    ]);
    expect(pausedStages[2].status).toBe("active");
    expect(pausedStages[2].summary).toContain("Paused and saved");
  });
});
