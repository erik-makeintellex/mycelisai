import { describe, it, expect, beforeEach } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import AdvancedModeGate from "@/components/shared/AdvancedModeGate";
import { useCortexStore } from "@/store/useCortexStore";

describe("AdvancedModeGate", () => {
    beforeEach(() => {
        window.localStorage.clear();
        useCortexStore.setState({ advancedMode: false });
    });

    it("renders a 1-click Enable Advanced Mode primary CTA and Soma Workspace return link", () => {
        render(
            <AdvancedModeGate
                title="Memory is an Advanced support view"
                summary="Open Memory when an admin needs deeper retained-context inspection."
            />,
        );

        const enableBtn = screen.getByRole("button", { name: /Enable Advanced Mode/i });
        expect(enableBtn).toBeTruthy();

        const returnLink = screen.getByRole("link", { name: /Return to Soma Workspace/i });
        expect(returnLink.getAttribute("href")).toBe("/dashboard");

        fireEvent.click(enableBtn);
        expect(useCortexStore.getState().advancedMode).toBe(true);
        expect(window.localStorage.getItem("mycelis-advanced-mode")).toBe("true");
    });
});
