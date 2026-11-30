"use client";

import React, { useState } from "react";
import Link from "next/link";
import { Activity, Boxes, Brain, ChevronDown, FolderCog, Megaphone, Users, Zap } from "lucide-react";
import { councilLabel } from "@/lib/labels";
import { useCortexStore } from "@/store/useCortexStore";

export interface WorkspaceContextHeaderProps {
    assistantName: string;
    currentTeamName?: string | null;
    agentCount?: number;
    directTarget?: string | null;
    broadcastMode?: boolean;
}

export default function WorkspaceContextHeader({
    assistantName,
    currentTeamName,
    agentCount = 0,
    directTarget,
    broadcastMode = false,
}: WorkspaceContextHeaderProps) {
    const setStatusDrawerOpen = useCortexStore((s) => s.setStatusDrawerOpen);
    const [detailsOpen, setDetailsOpen] = useState(false);
    const isTeamFocused = Boolean(currentTeamName?.trim());
    const isDirectSpecialist = Boolean(!isTeamFocused && directTarget);

    const workspaceTitle = broadcastMode
        ? "Organization Broadcast Lane"
        : isTeamFocused
        ? `${currentTeamName} Workspace`
        : isDirectSpecialist && directTarget
        ? `${councilLabel(directTarget, assistantName).name} Workspace`
        : `${assistantName} Workspace`;

    const statusBadge = broadcastMode
        ? "All Active Teams Targeted"
        : isTeamFocused
        ? `${agentCount} ${agentCount === 1 ? "Agent" : "Agents"} Active`
        : isDirectSpecialist && directTarget
        ? `${councilLabel(directTarget, assistantName).subtitle || "Specialist"} Active`
        : "Operational";

    const expandedDetail = broadcastMode
        ? "Directives fan out to all active teams."
        : isTeamFocused
        ? `Focused execution scope for ${currentTeamName}.`
        : isDirectSpecialist && directTarget
        ? `Direct specialist routing to ${councilLabel(directTarget, assistantName).name}.`
        : "Standing council & governed tools ready on demand.";

    const Icon = broadcastMode
        ? Megaphone
        : isTeamFocused
        ? Users
        : isDirectSpecialist
        ? Zap
        : Brain;

    return (
        <div
            className="px-4 py-2 border-b border-cortex-border bg-cortex-bg/70 flex flex-col gap-2 flex-shrink-0"
            data-testid="workspace-context-header"
        >
            <div className="flex items-center justify-between gap-2 flex-wrap">
                <div className="flex items-center flex-wrap gap-2 min-w-0">
                    <Icon className="w-3.5 h-3.5 text-cortex-primary flex-shrink-0" />
                    <span className="text-xs font-medium text-cortex-text-main truncate">
                        {workspaceTitle}
                    </span>
                    <button
                        type="button"
                        data-testid="workspace-context-status-toggle"
                        aria-expanded={detailsOpen}
                        onClick={() => setDetailsOpen((prev) => !prev)}
                        className="inline-flex items-center gap-1.5 rounded-full border border-cortex-border/80 bg-cortex-surface px-2.5 py-0.5 text-[11px] text-cortex-text-muted transition-colors hover:border-cortex-primary/35 hover:text-cortex-text-main"
                    >
                        <span className="w-1.5 h-1.5 rounded-full bg-cortex-success" />
                        <span>{statusBadge}</span>
                        <ChevronDown className={`w-3 h-3 transition-transform ${detailsOpen ? "rotate-180" : ""}`} />
                    </button>
                </div>
                <div className="flex items-center gap-1.5 flex-wrap" data-testid="workspace-header-quick-actions">
                    <button
                        type="button"
                        data-testid="workspace-header-status-btn"
                        onClick={() => setStatusDrawerOpen?.(true)}
                        className="inline-flex items-center gap-1 rounded-md border border-cortex-border bg-cortex-surface px-2 py-1 text-[11px] font-mono text-cortex-text-muted hover:border-cortex-primary/40 hover:text-cortex-primary transition-colors"
                    >
                        <Activity className="w-3 h-3" />
                        Service Status
                    </button>
                    <Link
                        href="/deployments"
                        data-testid="workspace-header-deployments-link"
                        className="inline-flex items-center gap-1 rounded-md border border-cortex-border bg-cortex-surface px-2 py-1 text-[11px] font-mono text-cortex-text-muted hover:border-cortex-primary/40 hover:text-cortex-primary transition-colors"
                    >
                        <Boxes className="w-3 h-3" />
                        Active Teams
                    </Link>
                    <Link
                        href="/resources"
                        data-testid="workspace-header-resources-link"
                        className="inline-flex items-center gap-1 rounded-md border border-cortex-border bg-cortex-surface px-2 py-1 text-[11px] font-mono text-cortex-text-muted hover:border-cortex-primary/40 hover:text-cortex-primary transition-colors"
                    >
                        <FolderCog className="w-3 h-3" />
                        Files &amp; Tools
                    </Link>
                </div>
            </div>
            {detailsOpen ? (
                <p data-testid="workspace-context-status-detail" className="text-xs text-cortex-text-muted">
                    {expandedDetail}
                </p>
            ) : null}
        </div>
    );
}
