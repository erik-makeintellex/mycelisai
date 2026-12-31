import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { mockFetch } from "../setup";
import { useCortexStore } from "@/store/useCortexStore";
import { readLastOrganization } from "@/lib/lastOrganization";
import { SomaOperatingSurface } from "@/components/soma/SomaOperatingSurface";
import { OrganizationContextSelector } from "@/components/soma/OrganizationContextSelector";

vi.mock("next/navigation", () => ({
    useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
    usePathname: () => "/dashboard",
}));

vi.mock("@/components/organizations/CreateOrganizationEntry", () => ({
    __esModule: true,
    default: () => <div data-testid="mock-create-org-entry">Create AI Organization Form</div>,
}));

describe("Soma 3-State Executive Workspace", () => {
    beforeEach(() => {
        localStorage.clear();
        mockFetch.mockResolvedValue({
            ok: true,
            json: async () => ({ ok: true, data: [{ id: "org-1", name: "Northstar Labs", purpose: "Product delivery" }] }),
        });
        useCortexStore.setState({
            assistantName: "Soma",
            advancedMode: false,
            missionChat: [],
            isMissionChatting: false,
            isBroadcasting: false,
            queuedChatPrompts: [],
            missionChatFailure: null,
            activeRunId: null,
            selectedTeamId: null,
            teamsDetail: [],
            servicesStatus: [
                { name: "nats", status: "online" },
                { name: "postgres", status: "online" },
                { name: "cognitive", status: "online" },
            ],
            servicesStatusFailure: null,
            servicesStatusUpdatedAt: "2026-11-29T10:00:00Z",
            streamConnectionState: "online",
            councilTarget: "admin",
            councilMembers: [],
            setCouncilTarget: vi.fn(),
            setMissionChatScope: vi.fn(),
            fetchCouncilMembers: vi.fn().mockResolvedValue(undefined),
            sendMissionChat: vi.fn(),
            enqueueChatPrompt: vi.fn(),
            setStatusDrawerOpen: vi.fn(),
        });
    });

    it("opens in State 1 (Intent formation) with central composer, quiet status, org context selector, and no queue button", () => {
        render(
            <SomaOperatingSurface
                contextSelector={<OrganizationContextSelector />}
            />,
        );

        const surface = screen.getByTestId("soma-operating-surface");
        expect(surface.getAttribute("data-workspace-state")).toBe("intent_formation");
        expect(screen.getByTestId("soma-intent-formation")).toBeDefined();
        expect(screen.getByRole("heading", { name: "What do you want to accomplish?" })).toBeDefined();
        expect(screen.getByTestId("soma-central-composer")).toBeDefined();
        expect(screen.getByText("Optional directions")).toBeDefined();
        expect(screen.queryByTestId("soma-queue-prompt-btn")).toBeNull();
        expect(screen.queryByTestId("soma-manifestation-panel")).toBeNull();
        expect(screen.queryByTestId("soma-causal-summary")).toBeNull();

        // Quiet operational status expands on click
        const statusToggle = screen.getByTestId("soma-operational-status-toggle");
        expect(screen.queryByTestId("soma-operational-status-popover")).toBeNull();
        fireEvent.click(statusToggle);
        expect(screen.getByTestId("soma-operational-status-popover")).toBeDefined();
        expect(screen.getByText("Approvals required for changes")).toBeDefined();

        // Persistent organizational context selector opens menu and on-demand org setup modal
        fireEvent.click(screen.getByTestId("organization-context-trigger"));
        expect(screen.getByTestId("organization-context-menu")).toBeDefined();
        fireEvent.click(screen.getByTestId("org-selector-create-btn"));
        expect(screen.getByTestId("organization-setup-modal")).toBeDefined();
        expect(screen.getByTestId("mock-create-org-entry")).toBeDefined();
        fireEvent.keyDown(document, { key: "Escape" });
        expect(screen.queryByTestId("organization-setup-modal")).toBeNull();

        fireEvent.click(screen.getByTestId("organization-context-trigger"));
        fireEvent.click(screen.getByTestId("org-selector-create-btn"));
        fireEvent.click(screen.getByTestId("organization-setup-modal"));
        expect(screen.queryByTestId("organization-setup-modal")).toBeNull();
    });

    it("transitions to State 2 (Collaborative understanding) with docked composer and inline contextual activity", () => {
        useCortexStore.setState({
            missionChat: [
                { role: "user", content: "Help me think through our Q4 launch priorities" },
                {
                    role: "council",
                    content: "Let us clarify your target audience and primary constraint first.",
                    source_node: "admin",
                    consultations: [{ member: "council-creative", summary: "Review audience messaging" }],
                },
            ],
        });

        render(<SomaOperatingSurface />);

        const surface = screen.getByTestId("soma-operating-surface");
        expect(surface.getAttribute("data-workspace-state")).toBe("collaborative_understanding");
        expect(screen.queryByTestId("soma-intent-formation")).toBeNull();
        expect(screen.getByTestId("soma-conversation-thread")).toBeDefined();
        expect(screen.getByTestId("soma-contextual-activity")).toBeDefined();
        expect(screen.getByTestId("soma-contextual-activity").textContent).toContain("Consulted Creative");
        expect(screen.getByTestId("soma-contextual-activity").textContent).not.toContain("council-creative");
        expect(screen.queryByTestId("soma-manifestation-panel")).toBeNull();
        expect(screen.queryByTestId("soma-queue-prompt-btn")).toBeNull();

        // Expand contextual activity inline within conversation
        expect(screen.queryByTestId("soma-contextual-activity-details")).toBeNull();
        fireEvent.click(screen.getByTestId("soma-contextual-activity-toggle"));
        expect(screen.getByTestId("soma-contextual-activity-details")).toBeDefined();
    });

    it("expands to State 3 (Governed manifestation) split workspace with proposals, runs, artifacts, and queue action", () => {
        useCortexStore.setState({
            missionChat: [
                { role: "user", content: "Assemble a launch team and build the launch brief" },
                {
                    role: "council",
                    content: "I prepared a governed team plan and verified brief.",
                    source_node: "admin",
                    run_id: "run-exec-42",
                    consultations: [{ member: "council-creative", summary: "Draft launch visuals" }],
                    proposal: {
                        intent: "Assemble launch team",
                        operator_summary: "Launch strategy & brief team",
                        teams: 1,
                        agents: 3,
                        tools: ["write_file", "search_web"],
                        risk_level: "medium",
                        confirm_token: "tok-42",
                        intent_proof_id: "proof-42",
                    },
                    artifacts: [
                        {
                            id: "art-1",
                            type: "document",
                            title: "Launch Brief",
                            saved_path: "deliverables/launch-brief.md",
                        },
                    ],
                },
            ],
        });

        render(
            <SomaOperatingSurface
                focusedTeam={{ id: "team-launch", name: "Launch Strategy", agents: [{ id: "a1", name: "Lead" }] }}
            />,
        );

        const surface = screen.getByTestId("soma-operating-surface");
        expect(surface.getAttribute("data-workspace-state")).toBe("governed_manifestation");
        expect(screen.getByTestId("soma-manifestation-panel")).toBeDefined();
        expect(screen.getByTestId("manifestation-proposals-section")).toBeDefined();
        expect(screen.getByTestId("manifestation-teams-section")).toBeDefined();
        expect(screen.getByTestId("manifestation-runs-section")).toBeDefined();
        expect(screen.getByTestId("manifestation-artifacts-section")).toBeDefined();
        expect(screen.getByTestId("soma-queue-prompt-btn")).toBeDefined();
        expect(screen.getAllByRole("heading", { name: "What do you want to accomplish?" })).toHaveLength(1);
        expect(screen.getByTestId("soma-manifestation-panel").textContent).toContain("Creative");
        expect(screen.getByTestId("soma-manifestation-panel").textContent).not.toContain("council-creative");
        expect(screen.getByTestId("soma-manifestation-panel").textContent).toContain("Awaiting approval");
        expect(screen.getByTestId("soma-manifestation-panel").textContent).not.toContain("run-exec-42");
        expect(screen.getByTestId("soma-manifestation-panel").textContent).not.toContain("deliverables/launch-brief.md");

        // Operator can collapse and re-expand the manifestation pane
        fireEvent.click(screen.getByTestId("soma-manifestation-toggle"));
        expect(screen.queryByTestId("soma-manifestation-panel")).toBeNull();
        fireEvent.click(screen.getByTestId("soma-manifestation-toggle"));
        expect(screen.getByTestId("soma-manifestation-panel")).toBeDefined();
    });

    it("never renders a duplicate hero heading in State 3 when a team is focused before the first message", () => {
        render(
            <SomaOperatingSurface
                focusedTeam={{ id: "team-launch", name: "Launch Strategy", agents: [{ id: "a1", name: "Lead" }] }}
            />,
        );
        expect(screen.getByTestId("soma-operating-surface").getAttribute("data-workspace-state")).toBe("governed_manifestation");
        expect(screen.getByTestId("soma-manifestation-panel")).toBeDefined();
        expect(screen.queryByTestId("soma-intent-formation")).toBeNull();
        expect(screen.getAllByRole("heading", { name: "What do you want to accomplish?" })).toHaveLength(1);
    });

    it("triggers State 3 manifestation and renders Formed Organizations section when a message includes formed_organization", () => {
        useCortexStore.setState({
            missionChat: [
                { role: "user", content: "Create an AI Organization for our Q4 launch" },
                {
                    role: "system",
                    content: "Formed AI Organization: Launch Guild",
                    mode: "execution_result",
                    formed_organization: {
                        id: "org-launch-99",
                        name: "Launch Guild",
                        purpose: "Coordinate Q4 product launch deliverables",
                        href: "/organizations/org-launch-99",
                    },
                },
            ],
        });

        render(<SomaOperatingSurface />);

        const surface = screen.getByTestId("soma-operating-surface");
        expect(surface.getAttribute("data-workspace-state")).toBe("governed_manifestation");
        expect(screen.getByTestId("soma-manifestation-panel")).toBeDefined();
        expect(screen.getByTestId("manifestation-organizations-section")).toBeDefined();
        expect(screen.getByText("Launch Guild")).toBeDefined();
        expect(screen.getByText("Coordinate Q4 product launch deliverables")).toBeDefined();

        const openLink = screen.getByRole("link", { name: /open organization/i });
        expect(openLink.getAttribute("href")).toBe("/organizations/org-launch-99");
    });

    it("confirmProposal extracts formed organization, updates lastOrganization, and attaches formed_organization to chat", async () => {
        useCortexStore.setState({
            pendingProposal: {
                intent: "create-organization",
                teams: 0,
                agents: 0,
                tools: ["create_organization"],
                risk_level: "medium",
                confirm_token: "ct-org-1",
                intent_proof_id: "ip-org-1",
            },
            activeConfirmToken: "ct-org-1",
            missionChat: [{
                role: "council",
                content: "Ready to form Northstar AI.",
                mode: "proposal",
                proposal: {
                    intent: "create-organization",
                    teams: 0,
                    agents: 0,
                    tools: ["create_organization"],
                    risk_level: "medium",
                    confirm_token: "ct-org-1",
                    intent_proof_id: "ip-org-1",
                },
                proposal_status: "active",
            }],
        });
        mockFetch.mockResolvedValueOnce({
            ok: true,
            json: async () => ({
                ok: true,
                data: {
                    message: "Organization Northstar AI formed.",
                    organization: {
                        id: "org-northstar-1",
                        name: "Northstar AI",
                        purpose: "Autonomous product ops",
                    },
                },
            }),
        });

        const result = await useCortexStore.getState().confirmProposal();

        expect(result).toEqual({
            ok: true,
            runId: null,
            formed_organization: {
                id: "org-northstar-1",
                name: "Northstar AI",
                purpose: "Autonomous product ops",
                href: "/organizations/org-northstar-1",
            },
        });
        expect(readLastOrganization()).toEqual({ id: "org-northstar-1", name: "Northstar AI" });
        const lastMsg = useCortexStore.getState().missionChat.at(-1);
        expect(lastMsg?.formed_organization).toEqual({
            id: "org-northstar-1",
            name: "Northstar AI",
            purpose: "Autonomous product ops",
            href: "/organizations/org-northstar-1",
        });
    });
});
