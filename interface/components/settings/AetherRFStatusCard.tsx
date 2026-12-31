"use client";

import React, { useEffect } from "react";
import { Radio, AlertTriangle, CheckCircle2, RefreshCw, ShieldAlert } from "lucide-react";
import { useCortexStore, type AetherRFStatus } from "@/store/useCortexStore";

export default function AetherRFStatusCard({
    statusOverride,
    loadingOverride,
    errorOverride,
    onRefreshOverride,
}: {
    statusOverride?: AetherRFStatus | null;
    loadingOverride?: boolean;
    errorOverride?: string | null;
    onRefreshOverride?: () => void;
} = {}) {
    const storeStatus = useCortexStore((s) => s.aetherrfStatus);
    const storeLoading = useCortexStore((s) => s.isFetchingAetherRFStatus);
    const storeError = useCortexStore((s) => s.aetherrfStatusError);
    const fetchStatus = useCortexStore((s) => s.fetchAetherRFStatus);

    const status = statusOverride !== undefined ? statusOverride : storeStatus;
    const isLoading = loadingOverride !== undefined ? loadingOverride : storeLoading;
    const error = errorOverride !== undefined ? errorOverride : storeError;
    const refresh = onRefreshOverride ?? fetchStatus;

    useEffect(() => {
        if (statusOverride === undefined) {
            fetchStatus();
        }
    }, [fetchStatus, statusOverride]);

    const configured = Boolean(status?.configured);
    const reachable = Boolean(status?.reachable);
    const simulated = Boolean(status?.simulated || status?.mode === "simulation");
    const emergencyStop = Boolean(status?.emergency_stop);

    const headline = error
        ? "AetherRF status unavailable"
        : isLoading && !status
        ? "Checking AetherRF station"
        : !configured
        ? "AetherRF station not configured"
        : !reachable
        ? "AetherRF station offline"
        : emergencyStop
        ? "AetherRF receiver held by owner emergency stop"
        : "AetherRF station reachable";

    const modeLabel = !configured
        ? "unconfigured"
        : simulated
        ? "SIMULATED"
        : status?.mode === "hackrf"
        ? "LIVE"
        : status?.mode ?? "unknown";

    const modeClass = simulated
        ? "border-cortex-warning/40 bg-cortex-warning/15 text-cortex-warning"
        : status?.mode === "hackrf"
        ? "border-cortex-success/35 bg-cortex-success/10 text-cortex-success"
        : "border-cortex-border bg-cortex-bg text-cortex-text-muted";

    const scopesText = status?.scopes?.length ? status.scopes.join(", ") : "none";
    const modelText = status?.model_available
        ? status.models.map((m) => `${m.name} (${m.model})`).join(", ")
        : "No station model connected";

    return (
        <div className="rounded-xl border border-cortex-border bg-cortex-surface px-4 py-4" data-testid="aetherrf-status-card">
            <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                <div className="flex items-start gap-3">
                    <div className={`mt-0.5 rounded-lg border p-2 ${reachable ? "border-cortex-success/30 bg-cortex-success/10" : "border-cortex-warning/30 bg-cortex-warning/10"}`}>
                        <Radio className={`h-4 w-4 ${reachable ? "text-cortex-success" : "text-cortex-warning"}`} />
                    </div>
                    <div>
                        <p className="text-[10px] font-mono font-bold uppercase tracking-wider text-cortex-text-muted">
                            AetherRF Receive-Only Station
                        </p>
                        <p className="mt-1 text-sm font-semibold text-cortex-text-main">{headline}</p>
                        <p className="mt-1 text-xs leading-5 text-cortex-text-muted">
                            {error
                                ?? (!configured
                                    ? "Optional client connector. Set AETHERRF_URL and AETHERRF_SECRET on the server to enable station observations."
                                    : !reachable
                                    ? status?.error ?? "Station is unreachable right now. Mycelis continues normally and resumes events from its saved cursor when it returns."
                                    : `Kind: ${status?.kind ?? "broker"} · Receiver: ${status?.receiver_state ?? "unknown"} · Active grants: ${status?.active_grants ?? 0}`)}
                        </p>
                    </div>
                </div>
                <div className="flex items-center gap-2 self-start">
                    <span className={`rounded-full border px-2 py-1 text-[10px] font-mono font-bold uppercase ${modeClass}`} data-testid="aetherrf-mode-badge">
                        {modeLabel}
                    </span>
                    <button
                        type="button"
                        onClick={() => refresh()}
                        disabled={isLoading}
                        className="inline-flex items-center gap-1 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1 text-[10px] font-mono text-cortex-text-muted hover:text-cortex-text-main"
                    >
                        <RefreshCw className={`h-3 w-3 ${isLoading ? "animate-spin" : ""}`} />
                        Refresh
                    </button>
                </div>
            </div>

            {emergencyStop && (
                <div className="mt-3 flex items-center gap-2 rounded-lg border border-cortex-danger/35 bg-cortex-danger/10 px-3 py-2 text-xs text-cortex-danger">
                    <ShieldAlert className="h-4 w-4 flex-shrink-0" />
                    <span>Owner emergency stop is active — do not request new radio scans until the station is released.</span>
                </div>
            )}

            {simulated && (
                <div className="mt-3 flex items-center gap-2 rounded-lg border border-cortex-warning/35 bg-cortex-warning/10 px-3 py-2 text-xs text-cortex-warning">
                    <AlertTriangle className="h-4 w-4 flex-shrink-0" />
                    <span>Simulation mode: data is synthetic and never mixed with live RF observations or alarms.</span>
                </div>
            )}

            {configured && (
                <div className="mt-4 grid gap-2 md:grid-cols-2 lg:grid-cols-4">
                    <StatusField label="Reachable" value={reachable ? "Online" : "Offline"} highlight={reachable} />
                    <StatusField label="Receiver" value={status?.receiver_state ?? "unknown"} highlight={status?.receiver_state === "ok"} />
                    <StatusField label="Scopes" value={scopesText} />
                    <StatusField label="Station Model" value={modelText} highlight={Boolean(status?.model_available)} />
                </div>
            )}

            <div className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-cortex-text-muted">
                <span className="inline-flex items-center gap-1.5">
                    {reachable ? <CheckCircle2 className="h-3.5 w-3.5 text-cortex-success" /> : <AlertTriangle className="h-3.5 w-3.5 text-cortex-warning" />}
                    Receive-only · Observations are evidence; model answers are interpretation.
                </span>
                {configured && typeof status?.mcp_available === "boolean" && (
                    <span className="font-mono text-[10px]">
                        MCP: {status.mcp_available ? "enabled" : "disabled (404)"}
                    </span>
                )}
                {configured && (
                    <span className="font-mono text-[10px]">
                        Event gaps: {status?.event_gaps ?? 0}
                    </span>
                )}
            </div>
        </div>
    );
}

function StatusField({ label, value, highlight = false }: { label: string; value: string; highlight?: boolean }) {
    return (
        <div className={`rounded-lg border px-3 py-2 ${highlight ? "border-cortex-success/25 bg-cortex-success/5" : "border-cortex-border bg-cortex-bg/60"}`}>
            <p className="text-[9px] font-mono font-bold uppercase tracking-wider text-cortex-text-muted">{label}</p>
            <p className="mt-0.5 text-[11px] font-mono text-cortex-text-main break-words">{value}</p>
        </div>
    );
}
