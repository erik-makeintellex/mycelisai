import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { mockFetch } from "../setup";
import UsersPage from "@/components/settings/UsersPage";

function mockMeResponse({
    role = "owner",
    accessManagementTier = "release",
    productEdition = "self_hosted_release",
    identityMode = "local_only",
    sharedAgentSpecificityOwner = "root_admin",
    principalType = "local_admin",
    authSource = "local_api_key",
    effectiveRole = "owner",
    breakGlass = false,
}: {
    role?: string;
    accessManagementTier?: "release" | "enterprise";
    productEdition?: "self_hosted_release" | "self_hosted_enterprise" | "hosted_control_plane";
    identityMode?: "local_only" | "hybrid" | "federated";
    sharedAgentSpecificityOwner?: "root_admin" | "delegated_owner";
    principalType?: "local_admin" | "break_glass_admin" | "federated_user" | "service_principal" | "user";
    authSource?: string;
    effectiveRole?: string;
    breakGlass?: boolean;
} = {}) {
    mockFetch.mockResolvedValue({
        ok: true,
        json: async () => ({
            ok: true,
            data: {
                id: "me-1",
                email: "me@local",
                role,
                effective_role: effectiveRole,
                name: "Current User",
                principal_type: principalType,
                auth_source: authSource,
                break_glass: breakGlass,
                settings: {
                    access_management_tier: accessManagementTier,
                    product_edition: productEdition,
                    identity_mode: identityMode,
                    shared_agent_specificity_owner: sharedAgentSpecificityOwner,
                },
            },
        }),
    });
}

describe("UsersPage", () => {
    beforeEach(() => {
        mockFetch.mockReset();
        mockMeResponse();
    });

    it("keeps base release focused on organization access and groups", async () => {
        render(<UsersPage />);

        await waitFor(() => {
            expect(screen.getByTestId("organization-access-layer")).toBeDefined();
        });

        expect(screen.getByTestId("deployment-access-model")).toBeDefined();
        expect(screen.getByText("Self-hosted release")).toBeDefined();
        expect(screen.getByText(/local_admin/i)).toBeDefined();
        expect(screen.getByText(/local_api_key/i)).toBeDefined();
        expect(screen.getByText("Base release layer")).toBeDefined();
        expect(screen.getByTestId("enterprise-directory-locked")).toBeDefined();
        expect(screen.queryByTestId("users-management-panel")).toBeNull();
        expect(screen.getByTestId("users-groups-section")).toBeDefined();
        expect(screen.getByRole("link", { name: /Open group operations/i }).getAttribute("href")).toBe("/groups");
    });

    it("keeps deployment-owned access model fields read-only even for owners", async () => {
        mockMeResponse({ role: "admin", accessManagementTier: "release" });

        render(<UsersPage />);

        await waitFor(() => {
            expect(screen.getByTestId("deployment-access-model")).toBeDefined();
        });

        expect(screen.getByText("Hosted control plane").closest("button")).toHaveProperty("disabled", true);
        expect(screen.getByLabelText("Identity Mode")).toHaveProperty("disabled", true);
        expect(screen.getByLabelText("Shared Agent Specificity Owner")).toHaveProperty("disabled", true);
        expect(screen.getByTestId("save-access-model")).toHaveProperty("disabled", true);
        expect(mockFetch).toHaveBeenCalledTimes(1);
    });

    it("maps backend admin identity to owner access", async () => {
        mockMeResponse({ role: "admin", accessManagementTier: "release" });

        render(<UsersPage />);

        await waitFor(() => {
            expect(screen.getByText(/Current User is currently mapped as owner/i)).toBeDefined();
        });
    });

    it("shows enterprise user management for an owner and allows adding a local user", async () => {
        mockMeResponse({ role: "admin", accessManagementTier: "enterprise" });

        render(<UsersPage />);

        await waitFor(() => {
            expect(screen.getByTestId("users-management-panel")).toBeDefined();
        });

        fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Alex" } });
        fireEvent.change(screen.getByLabelText("Email"), { target: { value: "alex@example.com" } });
        fireEvent.click(screen.getByTestId("users-add-button"));

        await waitFor(() => {
            expect(screen.getByText("alex@example.com")).toBeDefined();
        });
    });

    it("keeps enterprise directory read-only for non-owner roles", async () => {
        mockMeResponse({ role: "operator", accessManagementTier: "enterprise" });

        render(<UsersPage />);

        await waitFor(() => {
            expect(screen.getByTestId("enterprise-directory-readonly")).toBeDefined();
        });

        expect(screen.queryByTestId("users-management-panel")).toBeNull();
        expect(screen.queryByTestId("users-add-button")).toBeNull();
        expect(screen.getByLabelText("Identity Mode")).toHaveProperty("disabled", true);
        expect(screen.getByTestId("save-access-model")).toHaveProperty("disabled", true);
    });

    it("shows break-glass principal posture when hybrid recovery is active", async () => {
        mockMeResponse({
            role: "admin",
            accessManagementTier: "enterprise",
            identityMode: "hybrid",
            principalType: "break_glass_admin",
            authSource: "local_break_glass",
            breakGlass: true,
        });

        render(<UsersPage />);

        await waitFor(() => {
            expect(screen.getByText(/break_glass_admin/i)).toBeDefined();
        });

        expect(screen.getByText(/local_break_glass/i)).toBeDefined();
        expect(screen.getByText(/break-glass recovery active/i)).toBeDefined();
    });

    function mockEnterpriseFetch(
        initialUsers: Array<{ id: string; display_name: string; email: string; role: string; status: string }>,
        handlers: {
            onPost?: (body: Record<string, string>) => unknown;
            onPatch?: (body: Record<string, string>) => unknown;
        } = {},
    ) {
        mockFetch.mockImplementation(async (input, init) => {
            const url = String(input);
            const method = (init?.method || "GET").toUpperCase();
            if (url.includes("/api/v1/user/me")) {
                return {
                    ok: true,
                    json: async () => ({
                        ok: true,
                        data: { id: "u-1", email: "ada@corp.example", role: "admin", name: "Ada Owner", settings: { access_management_tier: "enterprise" } },
                    }),
                } as Response;
            }
            if (url === "/api/v1/identity/users" && method === "GET") {
                return { ok: true, json: async () => ({ ok: true, data: { account_id: "acct-1", persistence: "database", users: initialUsers } }) } as Response;
            }
            if (url === "/api/v1/identity/users" && method === "POST" && handlers.onPost) {
                const data = handlers.onPost(JSON.parse(String(init?.body || "{}")));
                return { ok: true, status: 201, json: async () => ({ ok: true, data }) } as Response;
            }
            if (url.startsWith("/api/v1/identity/users/") && method === "PATCH" && handlers.onPatch) {
                const data = handlers.onPatch(JSON.parse(String(init?.body || "{}")));
                return { ok: true, json: async () => ({ ok: true, data }) } as Response;
            }
            if (url.startsWith("/api/v1/identity/users/") && method === "DELETE") {
                const id = url.split("/").pop();
                return { ok: true, json: async () => ({ ok: true, data: { id, status: "deleted" } }) } as Response;
            }
            return { ok: false, status: 404, json: async () => ({}) } as Response;
        });
    }

    it("loads persisted enterprise users from GET /api/v1/identity/users and renders invited status", async () => {
        mockEnterpriseFetch([
            { id: "u-1", display_name: "Ada Owner", email: "ada@corp.example", role: "owner", status: "active" },
            { id: "u-2", display_name: "Sam Invited", email: "sam@corp.example", role: "operator", status: "invited" },
        ]);

        render(<UsersPage />);

        await waitFor(() => expect(screen.getByText("sam@corp.example")).toBeDefined());
        expect(screen.getByText("INVITED")).toBeDefined();
        expect(screen.getByText(/Backed by persisted identity directory \(\/api\/v1\/identity\/users\) with audit logging\./i)).toBeDefined();
    });

    it("sends POST /api/v1/identity/users when adding a user and shows persisted confirmation", async () => {
        mockEnterpriseFetch([{ id: "u-1", display_name: "Ada Owner", email: "ada@corp.example", role: "owner", status: "active" }], {
            onPost: (body) => ({ id: "u-new", display_name: body.name, email: body.email, role: body.role, status: body.status }),
        });

        render(<UsersPage />);
        await waitFor(() => expect(screen.getByTestId("users-management-panel")).toBeDefined());

        fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Jordan" } });
        fireEvent.change(screen.getByLabelText("Email"), { target: { value: "jordan@corp.example" } });
        fireEvent.change(screen.getByLabelText("Role"), { target: { value: "operator" } });
        fireEvent.click(screen.getByTestId("users-add-button"));

        await waitFor(() => {
            expect(screen.getByText("jordan@corp.example")).toBeDefined();
            expect(screen.getByText("User saved to the persisted identity directory.")).toBeDefined();
        });
        const postCall = mockFetch.mock.calls.find(([u, i]) => u === "/api/v1/identity/users" && i?.method === "POST");
        expect(postCall).toBeDefined();
        expect(JSON.parse(String(postCall?.[1]?.body))).toEqual({ name: "Jordan", email: "jordan@corp.example", role: "operator", status: "active" });
    });

    it("sends PATCH and DELETE requests to /api/v1/identity/users/{id} for role, status, and removal", async () => {
        mockEnterpriseFetch([{ id: "u-2", display_name: "Riley", email: "riley@corp.example", role: "viewer", status: "invited" }], {
            onPatch: (body) => ({ id: "u-2", display_name: "Riley", email: "riley@corp.example", role: body.role || "operator", status: body.status || "invited" }),
        });

        render(<UsersPage />);
        await waitFor(() => expect(screen.getByText("riley@corp.example")).toBeDefined());

        fireEvent.change(screen.getByLabelText("Role for Riley"), { target: { value: "operator" } });
        await waitFor(() => {
            expect(mockFetch).toHaveBeenCalledWith(
                "/api/v1/identity/users/u-2",
                expect.objectContaining({ method: "PATCH", body: JSON.stringify({ role: "operator" }) }),
            );
        });

        fireEvent.click(screen.getByLabelText("Status for Riley"));
        await waitFor(() => {
            expect(mockFetch).toHaveBeenCalledWith(
                "/api/v1/identity/users/u-2",
                expect.objectContaining({ method: "PATCH", body: JSON.stringify({ status: "active" }) }),
            );
        });

        fireEvent.click(screen.getByLabelText("Remove Riley"));
        await waitFor(() => {
            expect(mockFetch).toHaveBeenCalledWith("/api/v1/identity/users/u-2", { method: "DELETE" });
            expect(screen.queryByText("riley@corp.example")).toBeNull();
        });
    });

    it("surfaces 503/403 and network errors honestly without faking persistence", async () => {
        mockFetch.mockImplementation(async (url: string, init?: RequestInit) => {
            if (url === "/api/v1/user/me") {
                return {
                    ok: true,
                    json: async () => ({
                        ok: true,
                        data: { id: "me-1", email: "me@local", role: "admin", effective_role: "owner", name: "Current User", settings: { access_management_tier: "enterprise" } },
                    }),
                };
            }
            if (url === "/api/v1/identity/users" && (!init?.method || init.method === "GET")) {
                return { ok: false, status: 503, json: async () => ({ ok: false, error: "Identity directory unavailable" }) };
            }
            if (url === "/api/v1/identity/users" && init?.method === "POST") {
                return { ok: false, status: 403, json: async () => ({ ok: false, error: "Admin role required" }) };
            }
            throw new Error("network down");
        });

        render(<UsersPage />);
        await waitFor(() => expect(screen.getByTestId("users-management-panel")).toBeDefined());
        await waitFor(() => expect(screen.getByText(/Identity directory unavailable/i)).toBeDefined());

        fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Blocked" } });
        fireEvent.change(screen.getByLabelText("Email"), { target: { value: "blocked@corp.example" } });
        fireEvent.click(screen.getByTestId("users-add-button"));

        await waitFor(() => expect(screen.getByText(/Access denied: owner role is required/i)).toBeDefined());
        expect(screen.queryByText("blocked@corp.example")).toBeNull();
    });
});
