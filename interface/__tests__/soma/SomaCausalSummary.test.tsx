import { beforeEach, describe, it, expect } from "vitest";
import { act, render, screen } from "@testing-library/react";
import { SomaCausalSummary } from "@/components/soma/SomaCausalSummary";
import { useCortexStore, type ChatMessage } from "@/store/useCortexStore";

const user = (content: string): ChatMessage => ({ role: "user", content }) as ChatMessage;

describe("SomaCausalSummary", () => {
    beforeEach(() => {
        useCortexStore.setState({ advancedMode: false });
    });
    it("shows a neutral empty state before the first turn and claims no work", () => {
        render(<SomaCausalSummary messages={[]} />);

        expect(screen.getByTestId("soma-causal-summary").getAttribute("data-phase")).toBe("idle");
        expect(screen.getByText(/Nothing yet/i)).toBeDefined();
        expect(screen.queryByText("Coordinated")).toBeNull();
        expect(screen.queryByText("Conversation guidance")).toBeNull();
        expect(screen.queryByText("Soma thread")).toBeNull();
    });

    it("shows a blocked summary and hides internal channel names until advanced mode is enabled", () => {
        const failedMessages = [
            user("Plan the launch"),
            {
                role: "council",
                content: "Soma or the local API proxy is currently unreachable from this client.",
                source_node: "admin",
                mode: "blocker",
            } as ChatMessage,
        ];
        const { rerender } = render(<SomaCausalSummary messages={failedMessages} />);

        expect(screen.getByTestId("soma-causal-summary").getAttribute("data-phase")).toBe("failed");
        expect(screen.getByText("Soma could not complete this")).toBeDefined();
        expect(screen.getByText("Plan the launch")).toBeDefined();
        expect(screen.getByText(/Blocked/)).toBeDefined();
        expect(screen.getByTestId("soma-causal-stage-badge").textContent).toContain("Stage 9 · Recovery & Next Actions");
        expect(screen.getByTestId("soma-causal-diagnostic").textContent).not.toContain("memory.stream, mission_events");
        expect(screen.queryByText("Coordinated")).toBeNull();
        expect(screen.queryByText("Soma thread")).toBeNull();

        act(() => {
            useCortexStore.setState({ advancedMode: true });
        });
        rerender(<SomaCausalSummary messages={failedMessages} />);
        expect(screen.getByTestId("soma-causal-diagnostic").textContent).toContain("memory.stream, mission_events");
    });

    it("shows a waiting state while a request is in flight", () => {
        render(<SomaCausalSummary messages={[user("Draft a memo")]} />);

        expect(screen.getByTestId("soma-causal-summary").getAttribute("data-phase")).toBe("pending");
        expect(screen.getByText(/Waiting for Soma/)).toBeDefined();
        expect(screen.getByTestId("soma-causal-stage-badge").textContent).toContain("Stage 5 · Mission Running");
    });

    it("summarizes a successful answer and surfaces run link when run_id is present", () => {
        render(
            <SomaCausalSummary
                messages={[
                    user("Draft a memo"),
                    {
                        role: "admin",
                        content: "Here it is",
                        source_node: "admin",
                        mode: "answer",
                        run_id: "run-777",
                        delivery_package: {
                            package_kind: "document_output",
                            title: "Launch Memo",
                            run_id: "run-777",
                        },
                    } as ChatMessage,
                ]}
            />,
        );

        expect(screen.getByText("Soma just did this")).toBeDefined();
        expect(screen.getByText("Coordinated")).toBeDefined();
        expect(screen.getByText("Response in thread")).toBeDefined();
        expect(screen.getByTestId("soma-causal-stage-badge").textContent).toContain("Stage 8 · Package & Proof Verified");
        expect(screen.getByTestId("soma-causal-run-link").getAttribute("href")).toBe("/runs/run-777");
    });
});
