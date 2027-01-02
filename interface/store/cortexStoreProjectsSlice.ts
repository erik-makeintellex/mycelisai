import { buildProjectChatScopeKey } from '@/store/cortexStoreProjectThreadsSlice';
import type { CortexGet, CortexSet } from '@/store/cortexStoreSliceTypes';

export type ProjectStatus = 'active' | 'dormant' | 'archived';

export interface ProjectRecord {
    id: string;
    tenant_id: string;
    organization_id?: string;
    name: string;
    purpose: string;
    instructions: string;
    status: ProjectStatus;
    created_by: string;
    created_at: string;
    updated_at: string;
}

export interface ProjectCreateInput {
    name: string;
    purpose?: string;
    instructions?: string;
    organization_id?: string;
    status?: ProjectStatus;
}

export interface ProjectUpdateInput {
    name?: string;
    purpose?: string;
    instructions?: string;
    organization_id?: string;
    status?: ProjectStatus;
}

export interface CortexProjectsContract {
    projects: ProjectRecord[];
    isFetchingProjects: boolean;
    projectsError: string | null;
    activeProjectId: string | null;
    fetchProjects: (includeArchived?: boolean) => Promise<void>;
    createProject: (input: ProjectCreateInput) => Promise<ProjectRecord | null>;
    updateProject: (id: string, patch: ProjectUpdateInput) => Promise<ProjectRecord | null>;
    archiveProject: (id: string) => Promise<ProjectRecord | null>;
    selectProject: (id: string | null) => void;
}

export const ACTIVE_PROJECT_STORAGE_KEY = 'mycelis-active-project-id';

export const initialProjectsState = {
    projects: [] as ProjectRecord[],
    isFetchingProjects: false,
    projectsError: null as string | null,
    activeProjectId: null as string | null,
};

function readStoredProjectId(): string | null {
    if (typeof window === 'undefined') return null;
    try {
        const raw = window.localStorage.getItem(ACTIVE_PROJECT_STORAGE_KEY)?.trim() ?? '';
        return raw || null;
    } catch {
        return null;
    }
}

function writeStoredProjectId(id: string | null) {
    if (typeof window === 'undefined') return;
    try {
        if (id) {
            window.localStorage.setItem(ACTIVE_PROJECT_STORAGE_KEY, id);
        } else {
            window.localStorage.removeItem(ACTIVE_PROJECT_STORAGE_KEY);
        }
    } catch {
        // Ignore storage quota / privacy mode errors
    }
}

function extractApiError(payload: any, fallback: string): string {
    if (payload && typeof payload.error === 'string' && payload.error.trim()) {
        return payload.error.trim();
    }
    return fallback;
}

export function extractFormedProjectFromConfirmResponse(raw: unknown): ProjectRecord | undefined {
    if (!raw || typeof raw !== 'object') return undefined;
    const data = (raw as Record<string, unknown>).data;
    if (!data || typeof data !== 'object') return undefined;
    const proj = (data as Record<string, unknown>).project;
    if (!proj || typeof proj !== 'object') return undefined;
    const c = proj as Record<string, unknown>;
    const id = typeof c.id === 'string' ? c.id.trim() : '';
    const name = typeof c.name === 'string' ? c.name.trim() : '';
    if (!id || !name) return undefined;
    const str = (v: unknown, fb = '') => (typeof v === 'string' && v.trim() ? v.trim() : fb);
    return {
        id,
        tenant_id: str(c.tenant_id, 'default'),
        organization_id: str(c.organization_id) || undefined,
        name,
        purpose: str(c.purpose),
        instructions: str(c.instructions),
        status: (str(c.status, 'active') as ProjectStatus),
        created_by: str(c.created_by),
        created_at: str(c.created_at, new Date().toISOString()),
        updated_at: str(c.updated_at, new Date().toISOString()),
    };
}

export function createCortexProjectsSlice(set: CortexSet, get: CortexGet) {
    return {
        fetchProjects: async (includeArchived = false) => {
            set({ isFetchingProjects: true, projectsError: null });
            try {
                const query = includeArchived ? '?include_archived=true' : '';
                const res = await fetch(`/api/v1/projects${query}`);
                const payload = await res.json().catch(() => null);
                if (!res.ok) {
                    throw new Error(extractApiError(payload, `Failed to load projects (HTTP ${res.status})`));
                }
                const list: ProjectRecord[] = Array.isArray(payload?.data?.projects)
                    ? payload.data.projects
                    : Array.isArray(payload?.projects)
                        ? payload.projects
                        : [];

                // Validate persisted activeProjectId strictly against server-authorized projects.
                const candidate = get().activeProjectId ?? readStoredProjectId();
                const stillAuthorized = candidate
                    ? list.some((p) => p.id === candidate && p.status !== 'archived')
                    : false;
                const resolvedActive = stillAuthorized ? candidate : null;
                if (candidate && !stillAuthorized) {
                    writeStoredProjectId(null);
                }

                set({
                    projects: list,
                    activeProjectId: resolvedActive,
                    isFetchingProjects: false,
                    projectsError: null,
                });
                if (resolvedActive) {
                    get().setMissionChatScope(buildProjectChatScopeKey(resolvedActive, get().activeProjectThreadSessionId));
                    void get().fetchProjectThreads(resolvedActive);
                    void get().fetchProjectChannels(resolvedActive);
                }
            } catch (err: any) {
                set({
                    isFetchingProjects: false,
                    projectsError: err?.message || 'Unable to load projects right now.',
                });
            }
        },

        createProject: async (input: ProjectCreateInput) => {
            set({ projectsError: null });
            try {
                const res = await fetch('/api/v1/projects', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(input),
                });
                const payload = await res.json().catch(() => null);
                if (!res.ok) {
                    throw new Error(extractApiError(payload, `Unable to create project (HTTP ${res.status})`));
                }
                const created: ProjectRecord | null = payload?.data?.project ?? payload?.project ?? null;
                if (!created) {
                    throw new Error('Server returned an empty project payload.');
                }
                writeStoredProjectId(created.id);
                set((state) => ({
                    projects: [created, ...state.projects.filter((p) => p.id !== created.id)],
                    activeProjectId: created.id,
                    activeProjectThreadSessionId: null,
                    projectsError: null,
                }));
                get().setMissionChatScope(buildProjectChatScopeKey(created.id));
                void get().fetchProjectThreads(created.id);
                void get().fetchProjectChannels(created.id);
                return created;
            } catch (err: any) {
                set({ projectsError: err?.message || 'Unable to create project.' });
                return null;
            }
        },

        updateProject: async (id: string, patch: ProjectUpdateInput) => {
            set({ projectsError: null });
            try {
                const res = await fetch(`/api/v1/projects/${encodeURIComponent(id)}`, {
                    method: 'PATCH',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(patch),
                });
                const payload = await res.json().catch(() => null);
                if (!res.ok) {
                    throw new Error(extractApiError(payload, `Unable to update project (HTTP ${res.status})`));
                }
                const updated: ProjectRecord | null = payload?.data?.project ?? payload?.project ?? null;
                if (!updated) {
                    throw new Error('Server returned an empty project payload.');
                }
                set((state) => ({
                    projects: state.projects.map((p) => (p.id === updated.id ? updated : p)),
                    activeProjectId:
                        updated.status === 'archived' && state.activeProjectId === updated.id
                            ? null
                            : state.activeProjectId,
                    projectsError: null,
                }));
                if (updated.status === 'archived' && get().activeProjectId === updated.id) {
                    writeStoredProjectId(null);
                }
                return updated;
            } catch (err: any) {
                set({ projectsError: err?.message || 'Unable to update project.' });
                return null;
            }
        },

        archiveProject: async (id: string) => {
            set({ projectsError: null });
            try {
                const res = await fetch(`/api/v1/projects/${encodeURIComponent(id)}/archive`, {
                    method: 'POST',
                });
                const payload = await res.json().catch(() => null);
                if (!res.ok) {
                    throw new Error(extractApiError(payload, `Unable to archive project (HTTP ${res.status})`));
                }
                const archived: ProjectRecord | null = payload?.data?.project ?? payload?.project ?? null;
                const clearedActive = get().activeProjectId === id;
                if (clearedActive) {
                    writeStoredProjectId(null);
                }
                set((state) => ({
                    projects: archived
                        ? state.projects.map((p) => (p.id === archived.id ? archived : p))
                        : state.projects.filter((p) => p.id !== id),
                    activeProjectId: state.activeProjectId === id ? null : state.activeProjectId,
                    activeProjectThreadSessionId: state.activeProjectId === id ? null : state.activeProjectThreadSessionId,
                    projectsError: null,
                }));
                if (clearedActive) {
                    get().setMissionChatScope(null);
                }
                return archived;
            } catch (err: any) {
                set({ projectsError: err?.message || 'Unable to archive project.' });
                return null;
            }
        },

        selectProject: (id: string | null) => {
            const normalized = id?.trim() || null;
            writeStoredProjectId(normalized);
            set({ activeProjectId: normalized, activeProjectThreadSessionId: null });
            get().setMissionChatScope(normalized ? buildProjectChatScopeKey(normalized) : null);
            if (normalized) {
                void get().fetchProjectThreads(normalized);
                void get().fetchProjectChannels(normalized);
            }
        },
    };
}
