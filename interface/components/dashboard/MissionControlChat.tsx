"use client";

import { useEffect, useRef, useState } from "react";
import { useCortexStore } from "@/store/useCortexStore";
import { SomaInlineActivity } from "@/components/soma/SomaInlineActivity";
import { SomaIntentInput } from "@/components/soma/SomaIntentInput";
import { DEFAULT_SOMA_SUGGESTIONS, type SomaSuggestion } from "@/components/soma/SomaSuggestionBar";
import type { SomaWorkspaceState } from "@/components/soma/workspaceState";
import CouncilCallErrorCard from "./CouncilCallErrorCard";
import { BroadcastModeIndicator, MissionControlEmptyState, SomaOfflineGuide } from "./MissionControlChatStates";
import { MissionControlChatHeader } from "./MissionControlChatChrome";
import { ChatLoadingRow, IntentFormationCanvas, QueuedPromptsTray } from "./MissionControlChatViews";
import MissionControlMessageBubble from "./MissionControlMessageBubble";
import { MissionControlAdvancedInput } from "./MissionControlAdvancedInput";
import OrchestrationInspector from "./OrchestrationInspector";
import WorkspaceContextHeader from "./WorkspaceContextHeader";
import { buildTeamActionPrefillPrompt, somaPlaceholder, teamSuggestions } from "./missionControlChatUi";

export default function MissionControlChat({
    simpleMode = false,
    autoFocus = false,
    organizationId,
    organizationName,
    workspaceState,
    suggestions = DEFAULT_SOMA_SUGGESTIONS,
}: {
    simpleMode?: boolean;
    autoFocus?: boolean;
    organizationId?: string;
    organizationName?: string | null;
    workspaceState?: SomaWorkspaceState;
    suggestions?: readonly SomaSuggestion[];
}) {
    const missionChat = useCortexStore((s) => s.missionChat);
    const isMissionChatting = useCortexStore((s) => s.isMissionChatting);
    const queuedChatPrompts = useCortexStore((s) => s.queuedChatPrompts ?? []);
    const enqueueChatPrompt = useCortexStore((s) => s.enqueueChatPrompt);
    const dispatchNextQueuedPrompt = useCortexStore((s) => s.dispatchNextQueuedPrompt);
    const removeQueuedChatPrompt = useCortexStore((s) => s.removeQueuedChatPrompt);
    const missionChatFailure = useCortexStore((s) => s.missionChatFailure);
    const sendMissionChat = useCortexStore((s) => s.sendMissionChat);
    const clearMissionChat = useCortexStore((s) => s.clearMissionChat);
    const setMissionChatScope = useCortexStore((s) => s.setMissionChatScope);
    const broadcastToSwarm = useCortexStore((s) => s.broadcastToSwarm);
    const isBroadcasting = useCortexStore((s) => s.isBroadcasting);
    const assistantName = useCortexStore((s) => s.assistantName);
    const councilTarget = useCortexStore((s) => s.councilTarget);
    const councilMembers = useCortexStore((s) => s.councilMembers);
    const setCouncilTarget = useCortexStore((s) => s.setCouncilTarget);
    const fetchCouncilMembers = useCortexStore((s) => s.fetchCouncilMembers);
    const selectedTeamId = useCortexStore((s) => s.selectedTeamId);
    const activeProjectId = useCortexStore((s) => s.activeProjectId);
    const teamsDetail = useCortexStore((s) => s.teamsDetail);
    const advancedMode = useCortexStore((s) => s.advancedMode);

    const [input, setInput] = useState("");
    const [broadcastMode, setBroadcastMode] = useState(false);
    const [fetchedMembers, setFetchedMembers] = useState(false);
    const [directTarget, setDirectTarget] = useState<string | null>(null);
    const inputRef = useRef<HTMLInputElement | HTMLTextAreaElement | null>(null);
    const scrollRef = useRef<HTMLDivElement>(null);
    const showAdvancedRouting = !simpleMode;
    const currentTeam = selectedTeamId
        ? teamsDetail.find((team) => team.id === selectedTeamId) ?? null
        : null;
    const activeSuggestions = currentTeam ? teamSuggestions(currentTeam.name, currentTeam.id) : suggestions;
    const isLoading = isMissionChatting || isBroadcasting;
    const lastUserMessage = [...missionChat].reverse().find((m) => m.role === "user");

    useEffect(() => {
        setCouncilTarget("admin");
        if (typeof window !== "undefined") {
            const prefill = buildTeamActionPrefillPrompt(new URLSearchParams(window.location.search));
            if (prefill) {
                setInput(prefill);
                inputRef.current?.focus();
            }
        }
    }, [setCouncilTarget]);

    useEffect(() => {
        if (!activeProjectId) {
            setMissionChatScope(organizationId ?? null);
        }
    }, [activeProjectId, organizationId, setMissionChatScope]);
    useEffect(() => { setDirectTarget(councilTarget === "admin" ? null : councilTarget); }, [councilTarget]);
    useEffect(() => {
        if (!showAdvancedRouting) { setFetchedMembers(false); return; }
        fetchCouncilMembers().then(() => setFetchedMembers(true));
    }, [fetchCouncilMembers, showAdvancedRouting]);
    useEffect(() => {
        if (scrollRef.current) scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }, [missionChat.length]);

    const retryLastMessage = () => {
        if (!lastUserMessage) return;
        const content = lastUserMessage.content.replace(/^\[BROADCAST\]\s*/i, "");
        if (content.trim()) sendMissionChat(content);
    };

    const handleSubmit = () => {
        if (!input.trim()) return;
        const trimmedStart = input.trimStart();
        const isBroadcast = showAdvancedRouting && (broadcastMode || trimmedStart.startsWith("/all "));
        const content = isBroadcast && trimmedStart.startsWith("/all ") ? trimmedStart.slice(5).trim() : input.trim();
        if (!content) return;
        if (isBroadcast) broadcastToSwarm(content); else sendMissionChat(content);
        setInput("");
    };

    const applyStarterPrompt = (prompt: string) => { setInput(prompt); inputRef.current?.focus(); };
    const retryCouncilMembers = () => { setFetchedMembers(false); fetchCouncilMembers().then(() => setFetchedMembers(true)); };
    const handleQueue = () => { if (input.trim()) { enqueueChatPrompt(input.trim()); setInput(""); } };

    const showContextHeader = showAdvancedRouting || advancedMode || Boolean(currentTeam) || Boolean(directTarget) || broadcastMode;
    const isIntentFormation = workspaceState
        ? simpleMode && workspaceState === "intent_formation" && missionChat.length === 0 && !isLoading && !missionChatFailure
        : simpleMode && missionChat.length === 0 && !isLoading && !missionChatFailure;
    const showQueueAction = isLoading || queuedChatPrompts.length > 0 || workspaceState === "governed_manifestation";
    const placeholder = somaPlaceholder({
        assistantName,
        broadcastMode,
        currentTeamName: currentTeam?.name,
        directTarget,
        showAdvancedRouting,
        simpleMode,
    });

    return (
        <div className="flex h-full min-h-0 flex-col overflow-x-hidden" data-testid="mission-chat">
            {showContextHeader ? (
                <WorkspaceContextHeader
                    assistantName={assistantName}
                    currentTeamName={currentTeam?.name}
                    agentCount={currentTeam?.agents?.length ?? 0}
                    directTarget={directTarget}
                    broadcastMode={showAdvancedRouting && broadcastMode}
                />
            ) : null}

            {!isIntentFormation ? (
                <MissionControlChatHeader
                    assistantName={assistantName}
                    broadcastMode={broadcastMode}
                    clearMissionChat={clearMissionChat}
                    councilMembers={councilMembers}
                    directTarget={directTarget}
                    isLoading={isLoading}
                    messageCount={missionChat.length}
                    setBroadcastMode={setBroadcastMode}
                    setCouncilTarget={setCouncilTarget}
                    setDirectTarget={setDirectTarget}
                    showAdvancedRouting={showAdvancedRouting}
                    simpleMode={simpleMode}
                />
            ) : null}

            {showAdvancedRouting && broadcastMode && <BroadcastModeIndicator />}

            {isIntentFormation ? (
                <IntentFormationCanvas
                    assistantName={assistantName}
                    organizationName={organizationName}
                    input={input}
                    isLoading={isLoading}
                    queuedCount={queuedChatPrompts.length}
                    autoFocus={autoFocus}
                    placeholder={placeholder}
                    inputRef={inputRef}
                    suggestions={activeSuggestions}
                    onChange={setInput}
                    onSubmit={handleSubmit}
                    onQueue={handleQueue}
                    onSelectSuggestion={applyStarterPrompt}
                />
            ) : (
                <>
                    <div
                        ref={scrollRef}
                        data-testid="soma-conversation-thread"
                        className="min-h-0 flex-1 space-y-2.5 overflow-y-auto overflow-x-hidden px-4 py-4 scrollbar-thin scrollbar-thumb-cortex-border"
                    >
                        {missionChatFailure && (
                            <CouncilCallErrorCard
                                failure={missionChatFailure}
                                onRetry={retryLastMessage}
                                onSwitchToSoma={() => {
                                    setDirectTarget(null);
                                    setCouncilTarget("admin");
                                    retryLastMessage();
                                }}
                                onContinueWithSoma={() => {
                                    setDirectTarget(null);
                                    setCouncilTarget("admin");
                                }}
                            />
                        )}

                        {missionChat.length === 0 ? (
                            showAdvancedRouting && fetchedMembers && councilMembers.length === 0 ? (
                                <SomaOfflineGuide assistantName={assistantName} onRetry={retryCouncilMembers} />
                            ) : (
                                <MissionControlEmptyState
                                    assistantName={assistantName}
                                    broadcastMode={broadcastMode}
                                    currentTeamName={currentTeam?.name}
                                    directTarget={directTarget}
                                    onStarterPrompt={applyStarterPrompt}
                                    showAdvancedRouting={showAdvancedRouting}
                                    simpleMode={simpleMode}
                                    suggestions={activeSuggestions}
                                />
                            )
                        ) : (
                            <>
                                {missionChat.map((msg, i) => (
                                    <MissionControlMessageBubble key={i} msg={msg} simpleMode={simpleMode} />
                                ))}
                                {simpleMode ? (
                                    <SomaInlineActivity
                                        messages={missionChat}
                                        teams={currentTeam ? [currentTeam.name] : [assistantName]}
                                    />
                                ) : null}
                            </>
                        )}

                        {isLoading ? (
                            <ChatLoadingRow
                                showAdvancedRouting={showAdvancedRouting}
                                isBroadcasting={isBroadcasting}
                                assistantName={assistantName}
                            />
                        ) : null}
                    </div>

                    <div className="px-4 py-3 border-t border-cortex-border/70 flex-shrink-0 space-y-2">
                        <QueuedPromptsTray
                            assistantName={assistantName}
                            queuedChatPrompts={queuedChatPrompts}
                            isLoading={isLoading}
                            onDispatchNext={dispatchNextQueuedPrompt}
                            onRemove={removeQueuedChatPrompt}
                        />
                        {simpleMode ? (
                            <SomaIntentInput
                                variant="docked"
                                value={input}
                                onChange={setInput}
                                onSubmit={handleSubmit}
                                onQueue={handleQueue}
                                showQueueAction={showQueueAction}
                                inputRef={inputRef}
                                autoFocus={autoFocus}
                                loading={isLoading}
                                disabled={false}
                                placeholder={placeholder}
                            />
                        ) : (
                            <MissionControlAdvancedInput
                                value={input}
                                onChange={setInput}
                                onSubmit={handleSubmit}
                                onQueue={handleQueue}
                                inputRef={inputRef}
                                autoFocus={autoFocus}
                                isLoading={isLoading}
                                broadcastMode={broadcastMode}
                                placeholder={placeholder}
                            />
                        )}
                    </div>
                </>
            )}

            {showAdvancedRouting ? <OrchestrationInspector /> : null}
        </div>
    );
}
