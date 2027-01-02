"use client";

import { useEffect, useState } from "react";
import { Radio, ShieldCheck, Trash2, X } from "lucide-react";
import { useCortexStore } from "@/store/useCortexStore";

interface ProjectChannelsModalProps {
    open: boolean;
    projectId: string | null;
    projectName: string;
    onClose: () => void;
}

export function ProjectChannelsModal({
    open,
    projectId,
    projectName,
    onClose,
}: ProjectChannelsModalProps) {
    const projectChannelsByProject = useCortexStore((s) => s.projectChannelsByProject);
    const availableExchangeChannels = useCortexStore((s) => s.availableExchangeChannels);
    const isFetchingProjectChannels = useCortexStore((s) => s.isFetchingProjectChannels);
    const projectChannelsError = useCortexStore((s) => s.projectChannelsError);
    const fetchProjectChannels = useCortexStore((s) => s.fetchProjectChannels);
    const fetchAvailableExchangeChannels = useCortexStore((s) => s.fetchAvailableExchangeChannels);
    const subscribeProjectChannel = useCortexStore((s) => s.subscribeProjectChannel);
    const revokeProjectChannel = useCortexStore((s) => s.revokeProjectChannel);

    const [selectedChannelId, setSelectedChannelId] = useState("");
    const [submitting, setSubmitting] = useState(false);

    useEffect(() => {
        if (!open || !projectId) return;
        void fetchProjectChannels(projectId);
        void fetchAvailableExchangeChannels();
    }, [open, projectId, fetchProjectChannels, fetchAvailableExchangeChannels]);

    useEffect(() => {
        if (!open) return;
        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === "Escape") onClose();
        };
        window.addEventListener("keydown", onKeyDown);
        return () => window.removeEventListener("keydown", onKeyDown);
    }, [open, onClose]);

    if (!open || !projectId) {
        return null;
    }

    const subscriptions = projectChannelsByProject?.[projectId] ?? [];
    const subscribedIds = new Set(subscriptions.map((sub) => sub.channel_id));
    const eligibleChannels = (availableExchangeChannels ?? []).filter((ch) => !subscribedIds.has(ch.id));

    const handleSubscribe = async (event: React.FormEvent) => {
        event.preventDefault();
        const target = selectedChannelId || eligibleChannels[0]?.id || "";
        if (!target) return;
        setSubmitting(true);
        const created = await subscribeProjectChannel(projectId, target);
        setSubmitting(false);
        if (created) {
            setSelectedChannelId("");
        }
    };

    return (
        <div
            role="dialog"
            aria-modal="true"
            aria-label={`Shared channels for ${projectName}`}
            data-testid="project-channels-modal"
            className="fixed inset-0 z-50 flex items-center justify-center bg-cortex-bg/80 p-4 backdrop-blur-sm"
        >
            <div className="w-full max-w-lg rounded-2xl border border-cortex-border bg-cortex-surface p-5 shadow-2xl">
                <div className="flex items-start justify-between gap-3 border-b border-cortex-border pb-3">
                    <div className="space-y-1">
                        <div className="flex items-center gap-2 text-cortex-primary">
                            <Radio className="h-4 w-4" />
                            <h2 className="text-base font-semibold text-cortex-text-main">Shared Channels</h2>
                        </div>
                        <p className="text-xs text-cortex-text-muted">
                            Manage governed Managed Exchange channels linked to{" "}
                            <span className="font-medium text-cortex-text-main">{projectName}</span>.
                        </p>
                    </div>
                    <button
                        type="button"
                        aria-label="Close shared channels modal"
                        onClick={onClose}
                        className="rounded-lg p-1 text-cortex-text-muted transition-colors hover:bg-cortex-bg hover:text-cortex-text-main"
                    >
                        <X className="h-4 w-4" />
                    </button>
                </div>

                <div className="mt-4 flex items-start gap-2 rounded-xl border border-cortex-border/70 bg-cortex-bg px-3 py-2.5 text-xs text-cortex-text-muted">
                    <ShieldCheck className="mt-0.5 h-4 w-4 flex-shrink-0 text-cortex-success" />
                    <p>
                        Subscribed channels reference authorized exchange records in place without duplicating data or
                        weakening original visibility rules. Revoking stops shared recall immediately.
                    </p>
                </div>

                {projectChannelsError ? (
                    <div
                        data-testid="project-channels-error"
                        className="mt-3 rounded-xl border border-cortex-danger/40 bg-cortex-danger/10 px-3 py-2 text-xs text-cortex-danger"
                    >
                        {projectChannelsError}
                    </div>
                ) : null}

                <div className="mt-4 space-y-2">
                    <h3 className="text-xs font-semibold uppercase tracking-wide text-cortex-text-muted">
                        Active Subscriptions ({subscriptions.length})
                    </h3>
                    {isFetchingProjectChannels && subscriptions.length === 0 ? (
                        <p className="rounded-xl border border-cortex-border bg-cortex-bg px-3 py-4 text-center text-xs text-cortex-text-muted">
                            Loading subscribed channels…
                        </p>
                    ) : subscriptions.length === 0 ? (
                        <p
                            data-testid="project-channels-empty"
                            className="rounded-xl border border-dashed border-cortex-border bg-cortex-bg px-3 py-4 text-center text-xs text-cortex-text-muted"
                        >
                            No shared channels subscribed. This project only recalls its own isolated knowledge.
                        </p>
                    ) : (
                        <ul className="space-y-2" data-testid="project-channels-list">
                            {subscriptions.map((sub) => (
                                <li
                                    key={sub.id}
                                    data-testid={`subscribed-channel-${sub.channel_id}`}
                                    className="flex items-center justify-between gap-3 rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2.5"
                                >
                                    <div className="min-w-0">
                                        <p className="truncate text-sm font-medium text-cortex-text-main">
                                            {sub.channel_name}
                                        </p>
                                        <p className="text-[11px] text-cortex-text-muted">
                                            {sub.channel_type} · visibility: {sub.visibility} · {sub.sensitivity_class}
                                        </p>
                                    </div>
                                    <button
                                        type="button"
                                        data-testid={`revoke-channel-${sub.channel_id}`}
                                        onClick={() => void revokeProjectChannel(projectId, sub.channel_id)}
                                        className="inline-flex flex-shrink-0 items-center gap-1 rounded-lg border border-cortex-border bg-cortex-surface px-2.5 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:border-cortex-danger/50 hover:text-cortex-danger"
                                    >
                                        <Trash2 className="h-3.5 w-3.5" />
                                        <span>Revoke</span>
                                    </button>
                                </li>
                            ))}
                        </ul>
                    )}
                </div>

                <form onSubmit={handleSubscribe} className="mt-5 space-y-2 border-t border-cortex-border pt-4">
                    <label
                        htmlFor="subscribe-channel-select"
                        className="block text-xs font-medium text-cortex-text-muted"
                    >
                        Subscribe an authorized exchange channel
                    </label>
                    <div className="flex flex-col gap-2 sm:flex-row">
                        <select
                            id="subscribe-channel-select"
                            data-testid="subscribe-channel-select"
                            value={selectedChannelId}
                            onChange={(e) => setSelectedChannelId(e.target.value)}
                            disabled={eligibleChannels.length === 0 || submitting}
                            className="flex-1 rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 text-xs text-cortex-text-main focus:border-cortex-primary focus:outline-none disabled:opacity-60"
                        >
                            {eligibleChannels.length === 0 ? (
                                <option value="">No additional channels available</option>
                            ) : (
                                <>
                                    <option value="">Select a channel…</option>
                                    {eligibleChannels.map((ch) => (
                                        <option key={ch.id} value={ch.id}>
                                            {ch.name} ({ch.visibility})
                                        </option>
                                    ))}
                                </>
                            )}
                        </select>
                        <button
                            type="submit"
                            data-testid="subscribe-channel-submit"
                            disabled={eligibleChannels.length === 0 || submitting}
                            className="rounded-xl bg-cortex-primary px-4 py-2 text-xs font-semibold text-cortex-bg transition-opacity hover:opacity-90 disabled:opacity-50"
                        >
                            {submitting ? "Subscribing…" : "Subscribe"}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}
