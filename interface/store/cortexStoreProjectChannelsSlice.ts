import type { CortexGet, CortexSet } from '@/store/cortexStoreSliceTypes';

export interface ProjectChannelSubscription {
    id: string;
    tenant_id: string;
    project_id: string;
    channel_id: string;
    channel_name: string;
    channel_type: string;
    visibility: string;
    sensitivity_class: string;
    description?: string;
    status: string;
    subscribed_by: string;
    revoked_by?: string;
    created_at: string;
    revoked_at?: string | null;
}

export interface ExchangeChannelOption {
    id: string;
    name: string;
    type: string;
    visibility: string;
    sensitivity_class: string;
    description?: string;
}

export interface CortexProjectChannelsContract {
    projectChannelsByProject: Record<string, ProjectChannelSubscription[]>;
    availableExchangeChannels: ExchangeChannelOption[];
    isFetchingProjectChannels: boolean;
    projectChannelsError: string | null;
    fetchProjectChannels: (projectId: string) => Promise<void>;
    fetchAvailableExchangeChannels: () => Promise<void>;
    subscribeProjectChannel: (projectId: string, channelId: string) => Promise<ProjectChannelSubscription | null>;
    revokeProjectChannel: (projectId: string, channelId: string) => Promise<boolean>;
}

export const initialProjectChannelsState = {
    projectChannelsByProject: {} as Record<string, ProjectChannelSubscription[]>,
    availableExchangeChannels: [] as ExchangeChannelOption[],
    isFetchingProjectChannels: false,
    projectChannelsError: null as string | null,
};

function extractChannelError(payload: any, fallback: string): string {
    if (payload && typeof payload.error === 'string' && payload.error.trim()) {
        return payload.error.trim();
    }
    return fallback;
}

export function createCortexProjectChannelsSlice(set: CortexSet, _get: CortexGet) {
    return {
        fetchProjectChannels: async (projectId: string) => {
            const trimmed = projectId.trim();
            if (!trimmed) return;
            set({ isFetchingProjectChannels: true, projectChannelsError: null });
            try {
                const res = await fetch(`/api/v1/projects/${encodeURIComponent(trimmed)}/channels`);
                const payload = await res.json().catch(() => null);
                if (!res.ok) {
                    throw new Error(extractChannelError(payload, `Failed to load subscribed channels (HTTP ${res.status})`));
                }
                const list: ProjectChannelSubscription[] = Array.isArray(payload?.data?.subscriptions)
                    ? payload.data.subscriptions
                    : Array.isArray(payload?.subscriptions)
                        ? payload.subscriptions
                        : [];
                set((state) => ({
                    projectChannelsByProject: {
                        ...state.projectChannelsByProject,
                        [trimmed]: list,
                    },
                    isFetchingProjectChannels: false,
                    projectChannelsError: null,
                }));
            } catch (err: any) {
                set({
                    isFetchingProjectChannels: false,
                    projectChannelsError: err?.message || 'Unable to load project channels.',
                });
            }
        },

        fetchAvailableExchangeChannels: async () => {
            try {
                const res = await fetch('/api/v1/exchange/channels');
                const payload = await res.json().catch(() => null);
                if (!res.ok) return;
                const list: ExchangeChannelOption[] = Array.isArray(payload)
                    ? payload
                    : Array.isArray(payload?.data?.channels)
                        ? payload.data.channels
                        : Array.isArray(payload?.channels)
                            ? payload.channels
                            : [];
                set({ availableExchangeChannels: list });
            } catch {
                // Keep existing list on transient network error
            }
        },

        subscribeProjectChannel: async (projectId: string, channelId: string) => {
            const trimmedProject = projectId.trim();
            const trimmedChannel = channelId.trim();
            if (!trimmedProject || !trimmedChannel) return null;
            set({ projectChannelsError: null });
            try {
                const res = await fetch(`/api/v1/projects/${encodeURIComponent(trimmedProject)}/channels`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ channel_id: trimmedChannel }),
                });
                const payload = await res.json().catch(() => null);
                if (!res.ok) {
                    throw new Error(extractChannelError(payload, `Unable to subscribe channel (HTTP ${res.status})`));
                }
                const created: ProjectChannelSubscription | null = payload?.data?.subscription ?? payload?.subscription ?? null;
                if (!created) return null;
                set((state) => ({
                    projectChannelsByProject: {
                        ...state.projectChannelsByProject,
                        [trimmedProject]: [
                            created,
                            ...(state.projectChannelsByProject[trimmedProject] ?? []).filter(
                                (item) => item.channel_id !== created.channel_id,
                            ),
                        ],
                    },
                    projectChannelsError: null,
                }));
                return created;
            } catch (err: any) {
                set({ projectChannelsError: err?.message || 'Unable to subscribe channel.' });
                return null;
            }
        },

        revokeProjectChannel: async (projectId: string, channelId: string) => {
            const trimmedProject = projectId.trim();
            const trimmedChannel = channelId.trim();
            if (!trimmedProject || !trimmedChannel) return false;
            set({ projectChannelsError: null });
            try {
                const res = await fetch(
                    `/api/v1/projects/${encodeURIComponent(trimmedProject)}/channels/${encodeURIComponent(trimmedChannel)}`,
                    { method: 'DELETE' },
                );
                const payload = await res.json().catch(() => null);
                if (!res.ok) {
                    throw new Error(extractChannelError(payload, `Unable to revoke channel (HTTP ${res.status})`));
                }
                set((state) => ({
                    projectChannelsByProject: {
                        ...state.projectChannelsByProject,
                        [trimmedProject]: (state.projectChannelsByProject[trimmedProject] ?? []).filter(
                            (item) => item.channel_id !== trimmedChannel,
                        ),
                    },
                    projectChannelsError: null,
                }));
                return true;
            } catch (err: any) {
                set({ projectChannelsError: err?.message || 'Unable to revoke channel subscription.' });
                return false;
            }
        },
    };
}
