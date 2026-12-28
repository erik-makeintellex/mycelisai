import { extractApiData } from '@/lib/apiContracts';
import type { CortexGet, CortexSet, CortexSlice } from '@/store/cortexStoreSliceTypes';
import type { AetherRFStatus, MCPActivityEntry, MCPGovernanceDecision, MCPInstallResult, MCPServerWithTools, MCPLibraryCategory, MCPTool, SearchCapabilityStatus } from '@/store/cortexStoreTypes';

interface MCPLibraryInspectionResponse {
    decision?: string;
    reasons?: string[];
    governance?: MCPGovernanceDecision;
}

const ownedMCPGovernanceContext = {
    source_surface: 'mcp_settings_page',
    config_scope: 'user_group',
} as const;

interface MCPLibraryInstallPayload {
    server?: {
        id?: string;
        name?: string;
        status?: string;
        error?: string;
    };
    tools?: unknown[];
}

const pendingMcpInstallPolls = new Map<string, ReturnType<typeof setInterval>>();

function scheduleMcpInstallRefresh(name: string, get: CortexGet): void {
    const existing = pendingMcpInstallPolls.get(name);
    if (existing) clearInterval(existing);

    let ticks = 0;
    const timer = setInterval(async () => {
        ticks += 1;
        await get().fetchMCPServers();
        await get().fetchMCPTools();
        const srv = get().mcpServers.find((s) => s.name === name);
        const settled = Boolean(srv && srv.status !== 'installed' && srv.status !== 'installing');
        if (settled || ticks >= 20) {
            clearInterval(timer);
            pendingMcpInstallPolls.delete(name);
            if (settled) {
                await get().fetchMCPActivity();
            }
        }
    }, 3000);
    pendingMcpInstallPolls.set(name, timer);
}

function inspectionMessage(decision?: string, reasons?: string[], fallback?: string): string {
    if (Array.isArray(reasons) && reasons.length > 0) {
        return reasons.join(' ');
    }
    if (typeof fallback === 'string' && fallback.trim().length > 0) {
        return fallback;
    }
    if (decision === 'require_approval') {
        return 'This MCP entry still needs an explicit approval boundary before it can be installed.';
    }
    return 'MCP configuration could not be completed.';
}

export function createCortexMcpSlice(
    set: CortexSet,
    get: CortexGet,
): CortexSlice<
    | 'fetchMCPServers'
    | 'fetchMCPActivity'
    | 'deleteMCPServer'
    | 'fetchMCPTools'
    | 'fetchMCPLibrary'
    | 'installFromLibrary'
    | 'fetchSearchCapability'
    | 'fetchAetherRFStatus'
> {
    return {
        fetchMCPServers: async () => {
            set({ isFetchingMCPServers: true, mcpServersError: null });
            try {
                const res = await fetch('/api/v1/mcp/servers');
                if (res.ok) {
                    const payload = await res.json();
                    const data = extractApiData<MCPServerWithTools[] | unknown>(payload);
                    set({ mcpServers: Array.isArray(data) ? data : [], isFetchingMCPServers: false, mcpServersError: null });
                } else {
                    set({ mcpServers: [], isFetchingMCPServers: false, mcpServersError: `MCP registry unreachable (HTTP ${res.status})` });
                }
            } catch (err) {
                const message = err instanceof Error ? err.message : 'network error';
                set({ mcpServers: [], isFetchingMCPServers: false, mcpServersError: `MCP registry unreachable (${message})` });
            }
        },

        fetchMCPActivity: async () => {
            set({ isFetchingMCPActivity: true });
            try {
                const res = await fetch('/api/v1/mcp/activity?limit=12');
                if (res.ok) {
                    const payload = await res.json();
                    const data = extractApiData<MCPActivityEntry[] | unknown>(payload);
                    set({ mcpActivity: Array.isArray(data) ? data : [], isFetchingMCPActivity: false });
                } else {
                    set({ mcpActivity: [], isFetchingMCPActivity: false });
                }
            } catch {
                set({ mcpActivity: [], isFetchingMCPActivity: false });
            }
        },

        deleteMCPServer: async (id: string) => {
            try {
                const res = await fetch(`/api/v1/mcp/servers/${id}`, { method: 'DELETE' });
                if (res.ok) {
                    set((s) => ({
                        mcpServers: s.mcpServers.filter((server) => server.id !== id),
                    }));
                }
            } catch (err) {
                console.error('[MCP] Delete failed:', err);
            }
        },

        fetchMCPTools: async () => {
            try {
                const res = await fetch('/api/v1/mcp/tools');
                if (res.ok) {
                    const payload = await res.json();
                    const data = extractApiData<MCPTool[] | unknown>(payload);
                    set({ mcpTools: Array.isArray(data) ? data : [] });
                }
            } catch {
                set({ mcpTools: [] });
            }
        },

        fetchMCPLibrary: async () => {
            set({ isFetchingMCPLibrary: true });
            try {
                const res = await fetch('/api/v1/mcp/library');
                if (res.ok) {
                    const payload = await res.json();
                    const data = extractApiData<MCPLibraryCategory[] | unknown>(payload);
                    set({ mcpLibrary: Array.isArray(data) ? data : [], isFetchingMCPLibrary: false });
                } else {
                    set({ mcpLibrary: [], isFetchingMCPLibrary: false });
                }
            } catch {
                set({ mcpLibrary: [], isFetchingMCPLibrary: false });
            }
        },

        fetchSearchCapability: async () => {
            set({ isFetchingSearchCapability: true, searchCapabilityError: null });
            try {
                const res = await fetch('/api/v1/search/status');
                if (res.ok) {
                    const payload = await res.json();
                    const data = extractApiData<SearchCapabilityStatus | unknown>(payload);
                    set({
                        searchCapability: isSearchCapabilityStatus(data) ? data : null,
                        isFetchingSearchCapability: false,
                        searchCapabilityError: isSearchCapabilityStatus(data) ? null : 'Search capability status was not readable.',
                    });
                } else {
                    set({
                        searchCapability: null,
                        isFetchingSearchCapability: false,
                        searchCapabilityError: `Search capability status unreachable (HTTP ${res.status})`,
                    });
                }
            } catch (err) {
                const message = err instanceof Error ? err.message : 'network error';
                set({
                    searchCapability: null,
                    isFetchingSearchCapability: false,
                    searchCapabilityError: `Search capability status unreachable (${message})`,
                });
            }
        },

        fetchAetherRFStatus: async () => {
            set({ isFetchingAetherRFStatus: true, aetherrfStatusError: null });
            try {
                const res = await fetch('/api/v1/aetherrf/status');
                if (res.ok) {
                    const payload = await res.json();
                    const data = extractApiData<AetherRFStatus | unknown>(payload);
                    const valid = isAetherRFStatus(data);
                    set({
                        aetherrfStatus: valid ? data : null,
                        isFetchingAetherRFStatus: false,
                        aetherrfStatusError: valid ? null : 'AetherRF station status was not readable.',
                    });
                } else {
                    set({
                        aetherrfStatus: null,
                        isFetchingAetherRFStatus: false,
                        aetherrfStatusError: `AetherRF status unreachable (HTTP ${res.status})`,
                    });
                }
            } catch (err) {
                const message = err instanceof Error ? err.message : 'network error';
                set({
                    aetherrfStatus: null,
                    isFetchingAetherRFStatus: false,
                    aetherrfStatusError: `AetherRF status unreachable (${message})`,
                });
            }
        },

        installFromLibrary: async (name: string, env?: Record<string, string>): Promise<MCPInstallResult> => {
            try {
                const inspectRes = await fetch('/api/v1/mcp/library/inspect', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ name, env, governance_context: ownedMCPGovernanceContext }),
                });
                if (!inspectRes.ok) {
                    const message = await inspectRes.text();
                    console.error('[MCP Library] Inspect failed:', message);
                    return { ok: false, message: inspectionMessage(undefined, undefined, message) };
                }

                const inspection = await inspectRes.json() as MCPLibraryInspectionResponse;
                if (inspection.decision !== 'allow') {
                    return {
                        ok: false,
                        message: inspectionMessage(inspection.decision, inspection.reasons),
                        governance: inspection.governance,
                    };
                }

                const res = await fetch('/api/v1/mcp/library/install', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ name, env, governance_context: ownedMCPGovernanceContext }),
                });
                if (res.ok) {
                    const rawBody = await res.json().catch(() => null);
                    const payload = (extractApiData<MCPLibraryInstallPayload | null>(rawBody) ?? rawBody) as MCPLibraryInstallPayload | null;
                    const serverStatus = payload?.server?.status ?? 'installed';
                    const serverError = payload?.server?.error;
                    const toolCount = Array.isArray(payload?.tools) ? payload.tools.length : 0;

                    await get().fetchMCPServers();
                    await get().fetchMCPTools();
                    await get().fetchMCPActivity();

                    if (serverStatus === 'error') {
                        return {
                            ok: false,
                            message: serverError
                                ? `Saved server record, but connection failed: ${serverError}`
                                : 'Saved server record, but live MCP connection failed.',
                            governance: inspection.governance,
                        };
                    }

                    if (serverStatus === 'installing' || serverStatus === 'installed') {
                        scheduleMcpInstallRefresh(name, get);
                        return {
                            ok: true,
                            message: 'Package downloading & connecting in background — tools will appear automatically once ready.',
                            governance: inspection.governance,
                        };
                    }

                    return {
                        ok: true,
                        message: toolCount > 0
                            ? `Installed and connected (${toolCount} ${toolCount === 1 ? 'tool' : 'tools'} ready).`
                            : 'Installed and connected to your current MCP group.',
                        governance: inspection.governance,
                    };
                } else {
                    const message = await res.text();
                    console.error('[MCP Library] Install failed:', message);
                    return { ok: false, message: inspectionMessage(undefined, undefined, message), governance: inspection.governance };
                }
            } catch (err) {
                console.error('[MCP Library] Install failed:', err);
                return { ok: false, message: 'MCP configuration failed before install could complete.' };
            }
        },
    };
}

function isSearchCapabilityStatus(value: unknown): value is SearchCapabilityStatus {
    return typeof value === 'object'
        && value !== null
        && typeof (value as SearchCapabilityStatus).provider === 'string'
        && typeof (value as SearchCapabilityStatus).enabled === 'boolean'
        && typeof (value as SearchCapabilityStatus).configured === 'boolean';
}

function isAetherRFStatus(value: unknown): value is AetherRFStatus {
    return typeof value === 'object'
        && value !== null
        && typeof (value as AetherRFStatus).configured === 'boolean'
        && typeof (value as AetherRFStatus).reachable === 'boolean'
        && typeof (value as AetherRFStatus).mode === 'string';
}
