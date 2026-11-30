"use client";

import type React from "react";
import { Brain, Megaphone } from "lucide-react";
import { SomaIntentInput } from "@/components/soma/SomaIntentInput";
import { SomaSuggestionBar, type SomaSuggestion } from "@/components/soma/SomaSuggestionBar";
import { SomaActivityIndicator } from "./MissionControlChatChrome";

export function ChatLoadingRow({
    showAdvancedRouting,
    isBroadcasting,
    assistantName,
}: {
    showAdvancedRouting: boolean;
    isBroadcasting: boolean;
    assistantName: string;
}) {
    const broadcasting = showAdvancedRouting && isBroadcasting;
    return (
        <div className="flex gap-2 justify-start">
            <div className={`w-6 h-6 rounded-md flex items-center justify-center flex-shrink-0 ${
                broadcasting
                    ? "bg-cortex-warning/10 border border-cortex-warning/20"
                    : "bg-cortex-primary/10 border border-cortex-primary/20"
            }`}>
                {broadcasting ? (
                    <Megaphone className="w-3.5 h-3.5 text-cortex-warning animate-pulse" />
                ) : (
                    <Brain className="w-3.5 h-3.5 text-cortex-primary animate-pulse" />
                )}
            </div>
            <div className={`rounded-lg ${
                broadcasting
                    ? "bg-cortex-warning/5 border border-cortex-warning/20"
                    : "bg-cortex-primary/5 border border-cortex-primary/20"
            }`}>
                <SomaActivityIndicator isBroadcasting={isBroadcasting} assistantName={assistantName} />
            </div>
        </div>
    );
}

export function IntentFormationCanvas({
    assistantName,
    organizationName,
    input,
    isLoading,
    queuedCount,
    autoFocus,
    placeholder,
    inputRef,
    suggestions,
    onChange,
    onSubmit,
    onQueue,
    onSelectSuggestion,
}: {
    assistantName: string;
    organizationName?: string | null;
    input: string;
    isLoading: boolean;
    queuedCount: number;
    autoFocus?: boolean;
    placeholder: string;
    inputRef: React.RefObject<HTMLInputElement | HTMLTextAreaElement | null>;
    suggestions: readonly SomaSuggestion[];
    onChange: (value: string) => void;
    onSubmit: () => void;
    onQueue: () => void;
    onSelectSuggestion: (prompt: string) => void;
}) {
    return (
        <div
            data-testid="soma-intent-formation"
            className="flex min-h-0 flex-1 flex-col items-center justify-center px-5 py-10"
        >
            <div className="flex w-full max-w-2xl flex-col items-center text-center">
                <h1 className="text-3xl font-semibold tracking-tight text-cortex-text-main sm:text-4xl">
                    What do you want to accomplish?
                </h1>
                <p className="mt-3 max-w-xl text-sm leading-6 text-cortex-text-muted">
                    {organizationName
                        ? `Working in ${organizationName}. Start in plain language — ${assistantName} shapes direction and brings in the right structure when needed.`
                        : `Start in plain language. ${assistantName} builds shared understanding and manifests the capabilities, teams, or organization when needed.`}
                </p>
                <div className="mt-7 w-full">
                    <SomaIntentInput
                        variant="hero"
                        value={input}
                        onChange={onChange}
                        onSubmit={onSubmit}
                        onQueue={onQueue}
                        showQueueAction={queuedCount > 0}
                        inputRef={inputRef}
                        autoFocus={autoFocus}
                        loading={isLoading}
                        disabled={false}
                        placeholder={placeholder}
                    />
                </div>
                <div className="mt-4 w-full">
                    <SomaSuggestionBar suggestions={suggestions} onSelect={onSelectSuggestion} />
                </div>
            </div>
        </div>
    );
}

export function QueuedPromptsTray({
    assistantName,
    queuedChatPrompts,
    isLoading,
    onDispatchNext,
    onRemove,
}: {
    assistantName: string;
    queuedChatPrompts: string[];
    isLoading: boolean;
    onDispatchNext: () => void;
    onRemove: (index: number) => void;
}) {
    if (queuedChatPrompts.length === 0) return null;

    return (
        <div data-testid="soma-queued-prompts-tray" className="rounded-xl border border-cortex-primary/30 bg-cortex-primary/10 px-3 py-2 text-xs">
            <div className="flex items-center justify-between gap-2 text-[10px] font-mono uppercase tracking-wider text-cortex-primary">
                <span>Stacked Work Queue for {assistantName} ({queuedChatPrompts.length})</span>
                <div className="flex items-center gap-2">
                    <span className="text-cortex-text-muted">Auto-dispatches next</span>
                    <button
                        type="button"
                        data-testid="soma-queue-run-next-btn"
                        onClick={onDispatchNext}
                        disabled={isLoading}
                        className="rounded border border-cortex-primary/40 bg-cortex-primary/15 px-1.5 py-0.5 text-[10px] font-mono text-cortex-primary hover:bg-cortex-primary/25 disabled:opacity-50"
                    >
                        Run Next
                    </button>
                </div>
            </div>
            <div className="mt-1.5 flex flex-wrap gap-1.5">
                {queuedChatPrompts.map((queued, idx) => (
                    <span key={`${idx}-${queued}`} className="inline-flex items-center gap-1.5 rounded border border-cortex-border bg-cortex-bg px-2 py-0.5 text-[11px] text-cortex-text-main">
                        <span className="font-mono text-[10px] text-cortex-primary">#{idx + 1}</span>
                        <span className="max-w-[260px] truncate">{queued}</span>
                        <button
                            type="button"
                            onClick={() => onRemove(idx)}
                            className="text-[10px] font-mono text-cortex-text-muted hover:text-cortex-danger"
                            title="Remove from queue"
                        >
                            &times;
                        </button>
                    </span>
                ))}
            </div>
        </div>
    );
}
