import type { MissionChatAvailability } from '@/lib/missionChatFailure';
import {
    delay,
    deriveMissionChatState,
    fallbackChatContent,
    isRetryableWorkspaceChatFailure,
} from '@/store/cortexStoreChatWorkflow';
import { normalizeOutputRefs } from '@/store/cortexStoreOutputRefs';
import type { APIResponse, ChatMessage, CTSChatEnvelope } from '@/store/cortexStoreTypes';
import type { CortexGet, CortexSet, CortexSlice } from '@/store/cortexStoreSliceTypes';
import { clearPersistedChat, loadOrCreateChatSessionId, loadPersistedChat, normalizeProposalData } from '@/store/cortexStoreUtils';
import {
    buildChatRouteConfig,
    buildRecentMissionMessages,
    resolveSelectedTeamContext,
    setMissionChatBlocker,
    setMissionChatSuccess,
} from '@/store/cortexStoreMissionChatHelpers';

export function createCortexMissionChatSlice(
    set: CortexSet,
    get: CortexGet,
): CortexSlice<
    'sendMissionChat' | 'enqueueChatPrompt' | 'dispatchNextQueuedPrompt' | 'removeQueuedChatPrompt' | 'clearMissionChat' | 'setMissionChatScope' | 'restorePersistedClientState' | 'broadcastToSwarm'
> {
    const drainNextQueuedPrompt = () => {
        const queue = get().queuedChatPrompts ?? [];
        if (queue.length === 0) return;
        const [nextPrompt, ...remaining] = queue;
        set({ queuedChatPrompts: remaining });
        if (nextPrompt?.trim()) void get().sendMissionChat(nextPrompt);
    };

    return {
        enqueueChatPrompt: (message: string) => {
            const t = message.trim();
            if (t) set((s) => ({ queuedChatPrompts: [...(s.queuedChatPrompts ?? []), t] }));
        },
        dispatchNextQueuedPrompt: () => drainNextQueuedPrompt(),
        removeQueuedChatPrompt: (index: number) => {
            set((s) => ({ queuedChatPrompts: (s.queuedChatPrompts ?? []).filter((_, idx) => idx !== index) }));
        },

        sendMissionChat: async (message: string) => {
            const trimmed = message.trim();
            if (!trimmed) return;

            if (get().isMissionChatting) {
                set((s) => ({
                    queuedChatPrompts: [...(s.queuedChatPrompts ?? []), trimmed],
                }));
                return;
            }

            const { councilTarget, assistantName, workspaceChatPrimed } = get();
            const {
                isSomaRoute,
                chatRoute,
                routeLabel,
                allowSilentColdStartRetry,
            } = buildChatRouteConfig(councilTarget, workspaceChatPrimed);

            set((s) => ({
                missionChat: [...s.missionChat, { role: 'user', content: trimmed }],
                isMissionChatting: true,
                missionChatError: null,
                missionChatFailure: null,
            }));

            for (let attempt = 0; attempt < 2; attempt += 1) {
                const isRetryAttempt = attempt > 0;
                try {
                    const messages = buildRecentMissionMessages(get().missionChat);
                    const teamContext = resolveSelectedTeamContext(get);
                    const scope = get().workspaceChatScope;
                    const activeProjectId = get().activeProjectId;
                    const sessionId = (activeProjectId ? get().activeProjectThreadSessionId : null) ?? loadOrCreateChatSessionId(scope);
                    const organizationId = scope && !scope.startsWith('project:') ? scope : undefined;

                    const res = await fetch(chatRoute, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            messages,
                            session_id: sessionId ?? undefined,
                            organization_id: organizationId,
                            project_id: activeProjectId ?? undefined,
                            team_id: teamContext?.id,
                            team_name: teamContext?.name,
                        }),
                    });

                    if (!res.ok) {
                        const text = await res.text();
                        let errMsg: string;
                        let availability: MissionChatAvailability | undefined;
                        try {
                            const parsed = JSON.parse(text);
                            errMsg = parsed.error || `${routeLabel} blocked (${res.status})`;
                            if (parsed.data && typeof parsed.data === 'object') {
                                availability = parsed.data as MissionChatAvailability;
                            }
                        } catch {
                            errMsg = text.trim() || `${routeLabel} unreachable (${res.status})`;
                        }

                        if (allowSilentColdStartRetry && !isRetryAttempt && isRetryableWorkspaceChatFailure(errMsg, res.status)) {
                            await delay(350);
                            continue;
                        }

                        setMissionChatBlocker({
                            assistantName,
                            targetId: councilTarget,
                            message: errMsg,
                            routeLabel,
                            set,
                            statusCode: res.status,
                            availability,
                        });
                        drainNextQueuedPrompt();
                        return;
                    }

                    const body: APIResponse<CTSChatEnvelope> = await res.json();

                    if (!body.ok || !body.data) {
                        const errText = body.error || `${routeLabel} failed (${res.status})`;
                        const availability = body.data && typeof body.data === 'object'
                            ? body.data as MissionChatAvailability
                            : undefined;
                        setMissionChatBlocker({
                            assistantName,
                            targetId: councilTarget,
                            message: errText,
                            routeLabel,
                            set,
                            statusCode: res.status,
                            availability,
                        });
                        drainNextQueuedPrompt();
                        return;
                    }

                    const envelope = body.data;
                    const outputRefs = envelope.payload.output_refs?.length
                        ? envelope.payload.output_refs
                        : normalizeOutputRefs({
                            artifacts: envelope.payload.artifacts,
                            deliveryPackage: envelope.payload.delivery_package,
                            executionSummary: envelope.payload.execution_summary,
                        });
                    const chatMsg: ChatMessage = {
                        role: 'council',
                        content: fallbackChatContent(envelope.payload, assistantName),
                        consultations: envelope.payload.consultations,
                        tools_used: envelope.payload.tools_used,
                        ask_class: envelope.payload.ask_class,
                        source_node: envelope.meta.source_node,
                        trust_score: envelope.trust_score,
                        timestamp: envelope.meta.timestamp,
                        artifacts: envelope.payload.artifacts,
                        delivery_package: envelope.payload.delivery_package,
                        output_refs: outputRefs,
                        execution_summary: envelope.payload.execution_summary,
                        template_id: envelope.template_id || 'chat-to-answer',
                        mode: envelope.mode || 'answer',
                        provenance: envelope.payload?.provenance,
                        brain: envelope.payload?.brain,
                        proposal: normalizeProposalData(envelope.payload?.proposal),
                        proposal_status: envelope.payload?.proposal ? 'active' : undefined,
                    };

                    setMissionChatSuccess(set, get, chatMsg, isSomaRoute);
                    if (!chatMsg.proposal) drainNextQueuedPrompt();
                    return;
                } catch (err) {
                    const msg = err instanceof Error ? err.message : `${routeLabel} failed`;
                    if (allowSilentColdStartRetry && !isRetryAttempt && isRetryableWorkspaceChatFailure(msg)) {
                        await delay(350);
                        continue;
                    }

                    setMissionChatBlocker({
                        assistantName,
                        targetId: councilTarget,
                        message: msg,
                        routeLabel,
                        set,
                        content: `Error: ${msg}`,
                    });
                    drainNextQueuedPrompt();
                    return;
                }
            }
        },

        clearMissionChat: () => {
            clearPersistedChat(get().workspaceChatScope);
            set({
                missionChat: [],
                queuedChatPrompts: [],
                missionChatError: null,
                missionChatFailure: null,
                workspaceChatPrimed: false,
                pendingProposal: null,
                activeConfirmToken: null,
                activeRunId: null,
                activeMode: 'answer',
            });
        },

        restorePersistedClientState: () => {
            const messages = loadPersistedChat(get().workspaceChatScope);
            const derivedState = deriveMissionChatState(messages);
            let advancedMode = false;
            try {
                advancedMode = localStorage.getItem('mycelis-advanced-mode') === 'true';
            } catch {
                advancedMode = false;
            }
            set({
                missionChat: messages,
                advancedMode,
                pendingProposal: derivedState.pendingProposal,
                activeConfirmToken: derivedState.activeConfirmToken,
                activeRunId: derivedState.activeRunId,
                activeMode: derivedState.activeMode,
            });
        },

        setMissionChatScope: (scope: string | null) => {
            const normalizedScope = typeof scope === 'string' && scope.trim() ? scope.trim() : null;
            if (get().workspaceChatScope === normalizedScope) {
                return;
            }

            const scopedMessages = loadPersistedChat(normalizedScope);
            const derivedState = deriveMissionChatState(scopedMessages);

            set({
                workspaceChatScope: normalizedScope,
                missionChat: scopedMessages,
                isMissionChatting: false,
                queuedChatPrompts: [],
                missionChatError: null,
                missionChatFailure: null,
                workspaceChatPrimed: false,
                isBroadcasting: false,
                lastBroadcastResult: null,
                pendingProposal: derivedState.pendingProposal,
                activeConfirmToken: derivedState.activeConfirmToken,
                activeRunId: derivedState.activeRunId,
                activeMode: derivedState.activeMode,
                activeRole: '',
            });
        },

        broadcastToSwarm: async (message: string) => {
            const trimmed = message.trim();
            if (!trimmed) return;
            set((s) => ({
                missionChat: [...s.missionChat, { role: 'user', content: `[BROADCAST] ${trimmed}` }],
                isBroadcasting: true, missionChatError: null, missionChatFailure: null,
            }));
            try {
                const res = await fetch('/api/v1/swarm/broadcast', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ content: trimmed, source: 'mission-control' }),
                });
                if (!res.ok) {
                    const errText = `Broadcast failed (${res.status})`;
                    set((s) => ({ isBroadcasting: false, missionChatError: errText, missionChatFailure: null, missionChat: [...s.missionChat, { role: 'architect', content: errText }] }));
                    return;
                }
                const data = await res.json();
                const replyMessages: ChatMessage[] = [];
                if (Array.isArray(data.replies)) {
                    for (const reply of data.replies) {
                        if (reply.error) {
                            replyMessages.push({ role: 'architect', content: `**${reply.team_id}**: _timed out or unavailable_`, source_node: reply.team_id });
                        } else if (reply.content) {
                            replyMessages.push({ role: 'council', content: reply.content, source_node: reply.team_id });
                        }
                    }
                }
                if (replyMessages.length === 0) {
                    replyMessages.push({ role: 'architect', content: `Broadcast sent to ${data.teams_hit} team(s) — no replies received.` });
                }
                set((s) => ({ isBroadcasting: false, lastBroadcastResult: { teams_hit: data.teams_hit }, missionChat: [...s.missionChat, ...replyMessages] }));
            } catch (err) {
                const msg = err instanceof Error ? err.message : 'Broadcast failed';
                set((s) => ({ isBroadcasting: false, missionChatError: msg, missionChatFailure: null, missionChat: [...s.missionChat, { role: 'architect', content: `Error: ${msg}` }] }));
            }
        },
    };
}
