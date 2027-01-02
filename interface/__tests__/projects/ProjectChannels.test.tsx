import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { ActiveProjectBanner } from "@/components/projects/ActiveProjectBanner";
import { useCortexStore } from "@/store/useCortexStore";

describe("Slice P3 — Project Shared Channel Subscriptions", () => {
    beforeEach(() => {
        useCortexStore.setState({
            assistantName: "Aletheia",
            projects: [
                {
                    id: "proj-1",
                    tenant_id: "default",
                    name: "Mycelis Architecture",
                    purpose: "Kernel convergence",
                    instructions: "Stay under 300 lines",
                    status: "active",
                    created_by: "erik",
                    created_at: "2027-01-02T00:00:00Z",
                    updated_at: "2027-01-02T00:00:00Z",
                },
            ],
            activeProjectId: "proj-1",
            projectThreadsByProject: {},
            projectChannelsByProject: { "proj-1": [] },
            availableExchangeChannels: [],
            projectChannelsError: null,
        });
    });

    it("subscribes an authorized exchange channel and revokes it immediately", async () => {
        const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
            const url = String(input);
            const method = init?.method ?? "GET";

            if (url === "/api/v1/projects/proj-1/channels" && method === "GET") {
                return new Response(JSON.stringify({ ok: true, data: { subscriptions: [], count: 0 } }), {
                    status: 200,
                    headers: { "Content-Type": "application/json" },
                });
            }
            if (url === "/api/v1/exchange/channels" && method === "GET") {
                return new Response(
                    JSON.stringify([
                        {
                            id: "chan-1",
                            name: "architecture.decisions",
                            type: "output",
                            visibility: "advanced",
                            sensitivity_class: "operational",
                        },
                    ]),
                    { status: 200, headers: { "Content-Type": "application/json" } },
                );
            }
            if (url === "/api/v1/projects/proj-1/channels" && method === "POST") {
                return new Response(
                    JSON.stringify({
                        ok: true,
                        data: {
                            subscription: {
                                id: "sub-1",
                                tenant_id: "default",
                                project_id: "proj-1",
                                channel_id: "chan-1",
                                channel_name: "architecture.decisions",
                                channel_type: "output",
                                visibility: "advanced",
                                sensitivity_class: "operational",
                                status: "active",
                                subscribed_by: "erik",
                                created_at: "2027-01-02T01:00:00Z",
                            },
                        },
                    }),
                    { status: 201, headers: { "Content-Type": "application/json" } },
                );
            }
            if (url === "/api/v1/projects/proj-1/channels/chan-1" && method === "DELETE") {
                return new Response(
                    JSON.stringify({ ok: true, data: { subscription: { id: "sub-1", status: "revoked" } } }),
                    { status: 200, headers: { "Content-Type": "application/json" } },
                );
            }
            return new Response("{}", { status: 404 });
        });
        vi.stubGlobal("fetch", fetchMock);

        render(<ActiveProjectBanner />);

        // Open Shared channels modal from ActiveProjectBanner
        fireEvent.click(screen.getByTestId("project-channels-btn"));
        expect(screen.getByTestId("project-channels-modal")).toBeDefined();

        // Wait for available exchange channels to populate
        await waitFor(() => {
            expect(screen.getByRole("option", { name: /architecture\.decisions/i })).toBeDefined();
        });

        // Select and subscribe channel
        fireEvent.change(screen.getByTestId("subscribe-channel-select"), {
            target: { value: "chan-1" },
        });
        fireEvent.click(screen.getByTestId("subscribe-channel-submit"));

        await waitFor(() => {
            expect(screen.getByTestId("subscribed-channel-chan-1")).toBeDefined();
        });
        expect(screen.getByTestId("project-channels-btn").textContent).toContain("Channels (1)");

        // Revoke subscription and confirm immediate removal
        fireEvent.click(screen.getByTestId("revoke-channel-chan-1"));
        await waitFor(() => {
            expect(screen.queryByTestId("subscribed-channel-chan-1")).toBeNull();
        });
        expect(screen.getByTestId("project-channels-empty")).toBeDefined();
    });
});
