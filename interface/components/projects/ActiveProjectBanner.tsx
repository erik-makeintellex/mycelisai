"use client";

import Link from "next/link";
import { FolderKanban, Info, RotateCcw } from "lucide-react";
import { useCortexStore } from "@/store/useCortexStore";

export function ActiveProjectBanner() {
    const projects = useCortexStore((s) => s.projects);
    const activeProjectId = useCortexStore((s) => s.activeProjectId);
    const selectProject = useCortexStore((s) => s.selectProject);
    const assistantName = useCortexStore((s) => s.assistantName) || "Soma";

    const activeProject = activeProjectId
        ? projects.find((project) => project.id === activeProjectId && project.status !== "archived") ?? null
        : null;

    if (!activeProject) {
        return null;
    }

    return (
        <div
            data-testid="active-project-banner"
            className="flex flex-col gap-2 rounded-2xl border border-cortex-primary/30 bg-cortex-surface px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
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
                    <Info className="h-3 w-3 flex-shrink-0 text-cortex-info" />
                    <span>
                        Project context saved for organization &amp; navigation. Project-scoped memory and thread
                        continuity activate in Slice P2 — messages currently use your standard workspace scope.
                    </span>
                </p>
            </div>

            <div className="flex flex-shrink-0 items-center gap-2">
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
        </div>
    );
}
