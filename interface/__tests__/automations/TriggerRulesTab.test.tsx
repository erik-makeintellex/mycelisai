import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import TriggerRulesTab from "@/components/automations/TriggerRulesTab";
import { useCortexStore } from "@/store/useCortexStore";

describe("TriggerRulesTab editing & fail-closed condition UI", () => {
    const fetchTriggerRules = vi.fn().mockResolvedValue(undefined);
    const createTriggerRule = vi.fn().mockResolvedValue(null);
    const updateTriggerRule = vi.fn().mockResolvedValue(undefined);
    const deleteTriggerRule = vi.fn().mockResolvedValue(undefined);
    const toggleTriggerRule = vi.fn().mockResolvedValue(undefined);

    beforeEach(() => {
        fetchTriggerRules.mockClear();
        createTriggerRule.mockClear();
        updateTriggerRule.mockClear();
        deleteTriggerRule.mockClear();
        toggleTriggerRule.mockClear();

        useCortexStore.setState({
            triggerRules: [
                {
                    id: "rule-1",
                    tenant_id: "default",
                    name: "Escalate Failed Runs",
                    description: "Notify ops when a run fails",
                    event_pattern: "mission.failed",
                    condition: { severity: "error" },
                    target_mission_id: "11111111-1111-1111-1111-111111111111",
                    mode: "propose",
                    cooldown_seconds: 60,
                    max_depth: 5,
                    max_active_runs: 3,
                    is_active: true,
                    created_at: "2026-12-01T00:00:00Z",
                    updated_at: "2026-12-01T00:00:00Z",
                },
            ],
            isFetchingTriggers: false,
            triggerRulesLoadError: null,
            fetchTriggerRules,
            createTriggerRule,
            updateTriggerRule,
            deleteTriggerRule,
            toggleTriggerRule,
        });
    });

    it("opens the edit form pre-populated with rule fields and submits updates via updateTriggerRule", async () => {
        render(<TriggerRulesTab />);

        // Expand card to verify condition badge
        fireEvent.click(screen.getByText("Escalate Failed Runs"));
        expect(screen.getByTestId("trigger-rule-condition-rule-1").textContent).toContain('"severity":"error"');

        // Open edit form
        fireEvent.click(screen.getByTestId("edit-trigger-rule-rule-1"));
        expect(screen.getByTestId("edit-trigger-rule-form")).toBeDefined();

        const nameInput = screen.getByLabelText("Rule name") as HTMLInputElement;
        expect(nameInput.value).toBe("Escalate Failed Runs");
        fireEvent.change(nameInput, { target: { value: "Escalate Critical Failures" } });

        const condInput = screen.getByTestId("trigger-rule-condition-input") as HTMLInputElement;
        expect(condInput.value).toBe('{"severity":"error"}');
        fireEvent.change(condInput, { target: { value: "severity=critical && source_agent!=bot" } });

        fireEvent.click(screen.getByTestId("save-trigger-rule-btn"));

        await waitFor(() => {
            expect(updateTriggerRule).toHaveBeenCalledWith(
                "rule-1",
                expect.objectContaining({
                    name: "Escalate Critical Failures",
                    event_pattern: "mission.failed",
                    mode: "propose",
                    is_active: true,
                    condition: {
                        severity: "critical",
                        source_agent: { op: "neq", value: "bot" },
                    },
                }),
            );
        });
    });

    it("blocks saving invalid condition JSON and shows an inline alert", async () => {
        render(<TriggerRulesTab />);
        fireEvent.click(screen.getByTestId("edit-trigger-rule-rule-1"));

        const condInput = screen.getByTestId("trigger-rule-condition-input");
        fireEvent.change(condInput, { target: { value: "{broken json" } });
        fireEvent.click(screen.getByTestId("save-trigger-rule-btn"));

        expect(screen.getByTestId("trigger-rule-condition-error")).toBeDefined();
        expect(updateTriggerRule).not.toHaveBeenCalled();
    });

    it("offers a mission dropdown populated from store missions alongside manual ID entry", () => {
        useCortexStore.setState({
            missions: [
                { id: "22222222-2222-2222-2222-222222222222", intent: "Daily Telemetry Digest", status: "active", teams: 1, agents: 2 },
            ],
        });
        render(<TriggerRulesTab />);
        fireEvent.click(screen.getByRole("button", { name: /New Rule/i }));

        const select = screen.getByTestId("trigger-rule-mission-select") as HTMLSelectElement;
        fireEvent.change(select, { target: { value: "22222222-2222-2222-2222-222222222222" } });
        expect((screen.getByLabelText("Target mission ID") as HTMLInputElement).value).toBe("22222222-2222-2222-2222-222222222222");
    });
});
