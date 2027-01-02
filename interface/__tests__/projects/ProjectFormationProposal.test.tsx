import { describe, it, expect, vi, beforeEach } from "vitest";
import { useCortexStore } from "@/store/useCortexStore";

describe("Slice P4 — Intent-Driven Project Formation Proposal Confirmation", () => {
    beforeEach(() => {
        useCortexStore.setState({
            projects: [],
            activeProjectId: null,
            missionChat: [],
            activeConfirmToken: "tok-proj-1",
            pendingProposal: {
                intent_proof_id: "proof-proj-1",
                confirm_token: "tok-proj-1",
                intent: "Create durable project Stellar Perception",
                tools: ["create_project"],
                risk_level: "medium",
                teams: 0,
                agents: 0,
            } as any,
        });
    });

    it("inserts formed project into store projects list while preserving confirmation chat", async () => {
        vi.stubGlobal(
            "fetch",
            vi.fn(async () =>
                new Response(
                    JSON.stringify({
                        ok: true,
                        data: {
                            confirmed: true,
                            run_id: "run-proj-1",
                            message: 'Project "Stellar Perception" created and ready to open.',
                            project: {
                                id: "proj-formed-1",
                                tenant_id: "default",
                                name: "Stellar Perception",
                                purpose: "RF observation tracking",
                                instructions: "",
                                status: "active",
                                created_by: "erik",
                                created_at: "2027-01-02T10:00:00Z",
                                updated_at: "2027-01-02T10:00:00Z",
                            },
                            output_refs: [
                                {
                                    id: "proj-formed-1",
                                    kind: "project",
                                    label: "Stellar Perception",
                                    open_url: "/projects",
                                    status: "verified",
                                },
                            ],
                        },
                    }),
                    { status: 200, headers: { "Content-Type": "application/json" } },
                ),
            ),
        );

        const res = await useCortexStore.getState().confirmProposal();
        expect(res.ok).toBe(true);
        const state = useCortexStore.getState();
        expect(state.projects.some((p) => p.id === "proj-formed-1" && p.name === "Stellar Perception")).toBe(true);
        expect(state.pendingProposal).toBeNull();
        expect(state.missionChat.some((m) => m.content.includes("Stellar Perception"))).toBe(true);
    });
});
