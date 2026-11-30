import type { ChatMessage } from '@/store/cortexStoreTypes';
import { clearLastOrganization } from '@/lib/lastOrganization';

export const CHAT_STORAGE_KEY = 'mycelis-workspace-chat';
export const CHAT_SESSION_STORAGE_KEY = 'mycelis-workspace-chat-session';
export const WORKSPACE_EPOCH_STORAGE_KEY = 'mycelis-workspace-epoch';
const CHAT_STORAGE_KEY_LEGACY = 'mycelis-mission-chat';
const TEAM_LEAD_WORKSPACE_PREFIX = 'mycelis-team-lead-workspace:';
const CHAT_MAX_PERSISTED = 200;

export function buildChatStorageKey(scope?: string | null): string {
    const normalizedScope = typeof scope === 'string' ? scope.trim() : '';
    return normalizedScope ? `${CHAT_STORAGE_KEY}:${normalizedScope}` : CHAT_STORAGE_KEY;
}

export function buildChatSessionStorageKey(scope?: string | null): string {
    const normalizedScope = typeof scope === 'string' ? scope.trim() : '';
    return normalizedScope ? `${CHAT_SESSION_STORAGE_KEY}:${normalizedScope}` : CHAT_SESSION_STORAGE_KEY;
}

function fallbackUUID(): string {
    const values = new Uint8Array(16);
    if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
        crypto.getRandomValues(values);
    } else {
        for (let i = 0; i < values.length; i += 1) {
            values[i] = Math.floor(Math.random() * 256);
        }
    }
    values[6] = (values[6] & 0x0f) | 0x40;
    values[8] = (values[8] & 0x3f) | 0x80;
    const hex = Array.from(values, (value) => value.toString(16).padStart(2, '0')).join('');
    return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

function createChatSessionId(): string {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
        return crypto.randomUUID();
    }
    return fallbackUUID();
}

export function loadOrCreateChatSessionId(scope?: string | null): string | null {
    if (typeof window === 'undefined') return null;
    try {
        const key = buildChatSessionStorageKey(scope);
        const existing = localStorage.getItem(key);
        if (existing && existing.trim()) {
            return existing.trim();
        }
        const next = createChatSessionId();
        localStorage.setItem(key, next);
        return next;
    } catch {
        return null;
    }
}

// Chat is only written back after it has been read once on the client, so the
// server-identical empty initial state can never overwrite saved history.
let chatLoadedFromStorage = false;

export function hasLoadedPersistedChat(): boolean {
    return chatLoadedFromStorage;
}

// Soma's memory: chat survives page refreshes. Use clearPersistedChat to reset.
export function loadPersistedChat(scope?: string | null): ChatMessage[] {
    if (typeof window === 'undefined') return [];
    chatLoadedFromStorage = true;
    try {
        const scopedKey = buildChatStorageKey(scope);
        const raw = localStorage.getItem(scopedKey) ?? (!scope ? localStorage.getItem(CHAT_STORAGE_KEY_LEGACY) : null);
        if (!raw) return [];
        const msgs: ChatMessage[] = JSON.parse(raw);
        return Array.isArray(msgs) ? msgs.slice(-CHAT_MAX_PERSISTED) : [];
    } catch {
        return [];
    }
}

export function persistChat(messages: ChatMessage[], scope?: string | null) {
    if (typeof window === 'undefined') return;
    try {
        localStorage.setItem(buildChatStorageKey(scope), JSON.stringify(messages.slice(-CHAT_MAX_PERSISTED)));
    } catch {
        // quota exceeded - silently drop
    }
}

export function clearPersistedChat(scope?: string | null) {
    if (typeof window === 'undefined') return;
    try {
        localStorage.removeItem(buildChatStorageKey(scope));
        localStorage.removeItem(buildChatSessionStorageKey(scope));
        if (!scope) localStorage.removeItem(CHAT_STORAGE_KEY_LEGACY);
    } catch {
        // ignore localStorage failures
    }
}

function isWorkspaceCacheKey(key: string): boolean {
    return (
        key === CHAT_STORAGE_KEY
        || key.startsWith(`${CHAT_STORAGE_KEY}:`)
        || key === CHAT_SESSION_STORAGE_KEY
        || key.startsWith(`${CHAT_SESSION_STORAGE_KEY}:`)
        || key === CHAT_STORAGE_KEY_LEGACY
        || key.startsWith(TEAM_LEAD_WORKSPACE_PREFIX)
        || key === 'mycelis-last-organization-id'
        || key === 'mycelis-last-organization-name'
    );
}

export function clearAllPersistedWorkspaceState() {
    if (typeof window === 'undefined') return;
    try {
        const keysToRemove: string[] = [];
        for (let i = 0; i < localStorage.length; i += 1) {
            const key = localStorage.key(i);
            if (key && isWorkspaceCacheKey(key)) {
                keysToRemove.push(key);
            }
        }
        for (const key of keysToRemove) {
            localStorage.removeItem(key);
        }
        clearLastOrganization();
    } catch {
        // ignore localStorage failures
    }
}

/**
 * Reconciles browser-cached workspace chat & recent organization against the
 * live backend database epoch. Returns true if stale cached state was cleared.
 */
export function reconcileWorkspaceEpoch(epoch?: string | null): boolean {
    if (typeof window === 'undefined') return false;
    const incoming = typeof epoch === 'string' ? epoch.trim() : '';
    if (!incoming) return false;
    try {
        const stored = (localStorage.getItem(WORKSPACE_EPOCH_STORAGE_KEY) || '').trim();
        if (stored === incoming) {
            return false;
        }
        let hasStaleCache = Boolean(stored);
        if (!hasStaleCache) {
            for (let i = 0; i < localStorage.length; i += 1) {
                const key = localStorage.key(i);
                if (key && isWorkspaceCacheKey(key)) {
                    hasStaleCache = true;
                    break;
                }
            }
        }
        if (hasStaleCache) {
            clearAllPersistedWorkspaceState();
        }
        localStorage.setItem(WORKSPACE_EPOCH_STORAGE_KEY, incoming);
        return hasStaleCache;
    } catch {
        return false;
    }
}
