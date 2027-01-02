import type { CortexGet, CortexSet } from '@/store/cortexStoreSliceTypes';

export interface ProjectThreadRecord {
    id: string;
    project_id: string;
    tenant_id: string;
    session_id: string;
    title: string;
    status: string;
    created_by: string;
    created_at: string;
    updated_at: string;
}

export interface CortexProjectThreadsContract {
    projectThreadsByProject: Record<string, ProjectThreadRecord[]>;
    activeProjectThreadSessionId: string | null;
    isFetchingProjectThreads: boolean;
    fetchProjectThreads: (projectId: string) => Promise<void>;
    createProjectThread: (projectId: string, title?: string) => Promise<ProjectThreadRecord | null>;
    selectProjectThread: (projectId: string, sessionId: string) => void;
}

export const initialProjectThreadsState = {
    projectThreadsByProject: {} as Record<string, ProjectThreadRecord[]>,
    activeProjectThreadSessionId: null as string | null,
    isFetchingProjectThreads: false,
};

export function buildProjectChatScopeKey(projectId: string, sessionId?: string | null): string {
    const trimmedSession = sessionId?.trim();
    return trimmedSession ? `project:${projectId}:${trimmedSession}` : `project:${projectId}`;
}

export function createCortexProjectThreadsSlice(set: CortexSet, get: CortexGet) {
    return {
        fetchProjectThreads: async (projectId: string) => {
            const trimmed = projectId.trim();
            if (!trimmed) return;
            set({ isFetchingProjectThreads: true });
            try {
                const res = await fetch(`/api/v1/projects/${encodeURIComponent(trimmed)}/threads`);
                const payload = await res.json().catch(() => null);
                if (!res.ok) {
                    set({ isFetchingProjectThreads: false });
                    return;
                }
                const list: ProjectThreadRecord[] = Array.isArray(payload?.data?.threads)
                    ? payload.data.threads
                    : Array.isArray(payload?.threads)
                        ? payload.threads
                        : [];
                set((state) => ({
                    projectThreadsByProject: {
                        ...state.projectThreadsByProject,
                        [trimmed]: list,
                    },
                    isFetchingProjectThreads: false,
                }));
            } catch {
                set({ isFetchingProjectThreads: false });
            }
        },

        createProjectThread: async (projectId: string, title?: string) => {
            const trimmed = projectId.trim();
            if (!trimmed) return null;
            try {
                const res = await fetch(`/api/v1/projects/${encodeURIComponent(trimmed)}/threads`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(title?.trim() ? { title: title.trim() } : {}),
                });
                const payload = await res.json().catch(() => null);
                if (!res.ok) return null;
                const created: ProjectThreadRecord | null = payload?.data?.thread ?? payload?.thread ?? null;
                if (!created) return null;

                set((state) => ({
                    projectThreadsByProject: {
                        ...state.projectThreadsByProject,
                        [trimmed]: [
                            created,
                            ...(state.projectThreadsByProject[trimmed] ?? []).filter((t) => t.id !== created.id),
                        ],
                    },
                    activeProjectThreadSessionId: created.session_id,
                }));
                get().setMissionChatScope(buildProjectChatScopeKey(trimmed, created.session_id));
                return created;
            } catch {
                return null;
            }
        },

        selectProjectThread: (projectId: string, sessionId: string) => {
            const trimmedProject = projectId.trim();
            const trimmedSession = sessionId.trim();
            if (!trimmedProject || !trimmedSession) return;
            set({ activeProjectThreadSessionId: trimmedSession });
            get().setMissionChatScope(buildProjectChatScopeKey(trimmedProject, trimmedSession));
        },
    };
}
