import { describe, it, expect, vi, beforeEach } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { useCortexStore } from "@/store/useCortexStore";

vi.mock("@/lib/lastOrganization", () => ({
    readLastOrganization: () => ({ id: "org-1", name: "Northstar Labs" }),
    subscribeLastOrganizationChange: () => () => undefined,
}));

vi.mock("@/components/soma/SomaOperatingSurface", () => ({
    __esModule: true,
    SomaOperatingSurface: ({ organizationName }: { organizationName?: string | null }) => (
        <div data-testid="soma-operating-surface">
            <h2>What do you want Soma to do?</h2>
            <p>Soma just did this</p>
            <p>Evidence of Soma's work</p>
            <p>{organizationName ?? "No organization"}</p>
        </div>
    ),
}));

import CentralSomaHome from "@/components/dashboard/CentralSomaHome";

describe("CentralSomaHome", () => {
    beforeEach(() => {
        useCortexStore.setState({
            assistantName: "Soma",
            advancedMode: false,
            teamsDetail: [],
            streamLogs: [],
            fetchTeamsDetail: vi.fn().mockResolvedValue(undefined),
            selectTeam: vi.fn(),
            selectSignalDetail: vi.fn(),
        });
    });

    it("keeps the central Soma front page clean in default mode and reveals the live stream in advanced mode", () => {
        const { rerender } = render(<CentralSomaHome />);

        expect(screen.getByTestId("soma-operating-surface")).toBeDefined();
        expect(screen.getByText("What do you want Soma to do?")).toBeDefined();
        expect(screen.queryByText("Live team interaction stream")).toBeNull();
        expect(screen.getByRole("link", { name: /Return to Northstar Labs/i }).getAttribute("href")).toBe("/organizations/org-1");
        expect(screen.queryByRole("link", { name: /Review Soma context model/i })).toBeNull();

        useCortexStore.setState({ advancedMode: true });
        rerender(<CentralSomaHome />);
        expect(screen.getByText("Live team interaction stream")).toBeDefined();
    }, 15000);

    it("opens the AI Organization setup details from the quick action", () => {
        const details = document.createElement("details");
        details.id = "dashboard-organization-setup";
        document.body.appendChild(details);

        try {
            render(<CentralSomaHome />);

            const trigger = screen.getByRole("button", { name: "Create or open AI Organizations" });
            fireEvent.click(trigger);

            expect(details.open).toBe(true);
            expect(window.location.hash).toBe("#dashboard-organization-setup");
        } finally {
            details.remove();
            window.history.replaceState(null, "", window.location.pathname);
        }
    });
});
