"use client";

import { useState } from "react";
import Link from "next/link";
import { FolderKanban, MessageSquarePlus, Radio, RotateCcw, ShieldCheck } from "lucide-react";
import { ProjectChannelsModal } from "@/components/projects/ProjectChannelsModal";
import { useCortexStore } from "@/store/useCortexStore";

export function ActiveProjectBanner() {
    const projects = useCortexStore((s) => s.projects);
    const activeProjectId = useCortexStore((s) => s.activeProjectId);
    const selectProject = useCortexStore((s) => s.selectProject);
    const assistantName = useCortexStore((s) => s.assistantName) || "Soma";
    const threadsByProject = useCortexStore((s) => s.projectThreadsByProject);
    const channelsByProject = useCortexStore((s) => s.projectChannelsByProject);
    const activeThreadSessionId = useCortexStore((s) => s.activeProjectThreadSessionId);
    const createProjectThread = useCortexStore((s) => s.createProjectThread);
    const selectProjectThread = useCortexStore((s) => s.selectProjectThread);
    const [channelsModalOpen, setChannelsModalOpen] = useState(false);

    const activeProject = activeProjectId
        ? projects.find((project) => project.id === activeProjectId && project.status !== "archived") ?? null
        : null;

    if (!activeProject) {
        return null;
    }

    const threads = threadsByProject?.[activeProject.id] ?? [];
    const subscribedChannels = channelsByProject?.[activeProject.id] ?? [];

    return (
        <div
            data-testid="active-project-banner"
            className="flex flex-col gap-2.5 rounded-2xl border border-cortex-primary/30 bg-cortex-surface px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
        >
            <div className="min-w-0 space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                    <span className="inline-flex items-center gap-1.5 text-xs font-medium text-cortex-primary">
                        <FolderKanban className="h-3.5 w-3.5" />
                        <span>Active context:</span>
                    </span>
                    <span
                        data-testid="active-project-name"
                        className="truncate text-sm font-semibold text-cortex-text-main"
                    >
                        {activeProject.name}
                    </span>
                    <span className="rounded-full border border-cortex-border bg-cortex-bg px-2 py-0.5 text-[11px] text-cortex-text-muted">
                        Working with {assistantName}
                    </span>
                </div>
                {activeProject.purpose ? (
                    <p className="truncate text-xs text-cortex-text-muted">{activeProject.purpose}</p>
                ) : null}
                <p
                    data-testid="project-continuity-notice"
                    className="inline-flex items-center gap-1.5 text-[11px] text-cortex-text-muted/90"
                >
                    <ShieldCheck className="h-3.5 w-3.5 flex-shrink-0 text-cortex-success" />
                    <span>
                        Project-scoped continuity active — threads, subordinate project instructions, and authorized
                        project memory stay isolated to this project.
                    </span>
                </p>
            </div>

            <div className="flex flex-wrap flex-shrink-0 items-center gap-2">
                {threads.length > 0 ? (
                    <select
                        aria-label="Project threads"
                        data-testid="project-thread-select"
                        value={activeThreadSessionId ?? ""}
                        onChange={(e) => {
                            if (e.target.value) {
                                selectProjectThread(activeProject.id, e.target.value);
                            }
                        }}
                        className="max-w-[180px] rounded-lg border border-cortex-border bg-cortex-bg px-2 py-1.5 text-xs text-cortex-text-main focus:border-cortex-primary focus:outline-none"
                    >
                        <option value="">Default project thread</option>
                        {threads.map((thread) => (
                            <option key={thread.id} value={thread.session_id}>
                                {thread.title}
                            </option>
                        ))}
                    </select>
                ) : null}

                <button
                    type="button"
                    data-testid="project-new-thread-btn"
                    onClick={() => void createProjectThread(activeProject.id)}
                    className="inline-flex items-center gap-1.5 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-text-main"
                >
                    <MessageSquarePlus className="h-3.5 w-3.5" />
                    <span>New thread</span>
                </button>

                <button
                    type="button"
                    data-testid="project-channels-btn"
                    onClick={() => setChannelsModalOpen(true)}
                    className="inline-flex items-center gap-1.5 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-text-main"
                >
                    <Radio className="h-3.5 w-3.5" />
                    <span>
                        {subscribedChannels.length > 0
                            ? `Channels (${subscribedChannels.length})`
                            : "Shared channels"}
                    </span>
                </button>

                <Link
                    href="/projects"
                    className="rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-text-main"
                >
                    Manage project
                </Link>
                <button
                    type="button"
                    data-testid="return-universal-workspace"
                    onClick={() => selectProject(null)}
                    className="inline-flex items-center gap-1.5 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-text-main"
                >
                    <RotateCcw className="h-3.5 w-3.5" />
                    <span>Return to Workspace</span>
                </button>
            </div>
            <ProjectChannelsModal
                open={channelsModalOpen}
                projectId={activeProject.id}
                projectName={activeProject.name}
                onClose={() => setChannelsModalOpen(false)}
            />
        </div>
    );
}
