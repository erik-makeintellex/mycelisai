import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen } from "@testing-library/react";
import { useCortexStore } from "@/store/useCortexStore";

vi.mock("@/lib/lastOrganization", () => ({
    readLastOrganization: () => ({ id: "org-1", name: "Northstar Labs" }),
    subscribeLastOrganizationChange: () => () => undefined,
    clearLastOrganization: vi.fn(),
    rememberLastOrganization: vi.fn(),
}));

vi.mock("next/navigation", () => ({
    useRouter: () => ({ push: vi.fn() }),
}));

vi.mock("@/components/soma/SomaOperatingSurface", () => ({
    __esModule: true,
    SomaOperatingSurface: ({
        organizationName,
        contextSelector,
    }: {
        organizationName?: string | null;
        contextSelector?: React.ReactNode;
    }) => (
        <div data-testid="soma-operating-surface">
            {contextSelector}
            <h1>What do you want to accomplish?</h1>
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

    it("keeps the central Soma front page clean with the persistent org selector and reveals the stream in advanced mode", async () => {
        const { rerender } = render(<CentralSomaHome />);

        expect(screen.getByTestId("soma-operating-surface")).toBeDefined();
        expect(screen.getByRole("heading", { name: "What do you want to accomplish?" })).toBeDefined();
        expect(screen.getByTestId("organization-context-selector")).toBeDefined();
        expect(screen.queryByRole("button", { name: "Create or open AI Organizations" })).toBeNull();
        expect(screen.queryByText("Live team interaction stream")).toBeNull();

        useCortexStore.setState({ advancedMode: true });
        rerender(<CentralSomaHome />);
        expect(await screen.findByText("Live team interaction stream")).toBeDefined();
    }, 15000);
});
