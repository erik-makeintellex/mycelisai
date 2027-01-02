"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Archive, ArrowRight, FolderKanban, Info, Pencil, Plus, Radio, RotateCcw } from "lucide-react";
import { ProjectChannelsModal } from "@/components/projects/ProjectChannelsModal";
import { ProjectFormModal } from "@/components/projects/ProjectFormModal";
import type { ProjectRecord } from "@/store/cortexStoreProjectsSlice";
import { useCortexStore } from "@/store/useCortexStore";

const STATUS_BADGE: Record<ProjectRecord["status"], string> = {
    active: "border-cortex-success/40 bg-cortex-success/10 text-cortex-success",
    dormant: "border-cortex-warning/40 bg-cortex-warning/10 text-cortex-warning",
    archived: "border-cortex-border bg-cortex-bg text-cortex-text-muted",
};

export default function ProjectsPage() {
    const router = useRouter();
    const projects = useCortexStore((s) => s.projects);
    const activeProjectId = useCortexStore((s) => s.activeProjectId);
    const isFetchingProjects = useCortexStore((s) => s.isFetchingProjects);
    const projectsError = useCortexStore((s) => s.projectsError);
    const assistantName = useCortexStore((s) => s.assistantName) || "Soma";
    const fetchProjects = useCortexStore((s) => s.fetchProjects);
    const createProject = useCortexStore((s) => s.createProject);
    const updateProject = useCortexStore((s) => s.updateProject);
    const archiveProject = useCortexStore((s) => s.archiveProject);
    const selectProject = useCortexStore((s) => s.selectProject);

    const [showArchived, setShowArchived] = useState(false);
    const [modalOpen, setModalOpen] = useState(false);
    const [editingProject, setEditingProject] = useState<ProjectRecord | null>(null);
    const [channelsProject, setChannelsProject] = useState<ProjectRecord | null>(null);

    useEffect(() => {
        void fetchProjects(showArchived);
    }, [fetchProjects, showArchived]);

    const displayedProjects = showArchived
        ? projects
        : projects.filter((project) => project.status !== "archived");

    return (
        <div className="mx-auto max-w-5xl space-y-6 p-6" data-testid="projects-page">
            <header className="flex flex-col gap-4 rounded-2xl border border-cortex-border bg-cortex-surface p-5 sm:flex-row sm:items-center sm:justify-between">
                <div className="space-y-1">
                    <div className="flex items-center gap-2 text-cortex-primary">
                        <FolderKanban className="h-5 w-5" />
                        <h1 className="text-xl font-semibold text-cortex-text-main">Projects</h1>
                    </div>
                    <p className="text-sm text-cortex-text-muted">
                        Durable working contexts for organizing ongoing initiatives with {assistantName}.
                    </p>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <label className="inline-flex cursor-pointer items-center gap-2 rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 text-xs text-cortex-text-muted">
                        <input
                            type="checkbox"
                            data-testid="projects-show-archived-toggle"
                            checked={showArchived}
                            onChange={(e) => setShowArchived(e.target.checked)}
                            className="rounded border-cortex-border bg-cortex-surface text-cortex-primary"
                        />
                        <span>Show archived</span>
                    </label>
                    {activeProjectId ? (
                        <button
                            type="button"
                            data-testid="projects-return-workspace"
                            onClick={() => {
                                selectProject(null);
                                router.push("/dashboard");
                            }}
                            className="inline-flex items-center gap-1.5 rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 text-xs font-medium text-cortex-text-muted transition-colors hover:text-cortex-text-main"
                        >
                            <RotateCcw className="h-3.5 w-3.5" />
                            <span>Universal Workspace</span>
                        </button>
                    ) : null}
                    <button
                        type="button"
                        data-testid="projects-new-button"
                        onClick={() => {
                            setEditingProject(null);
                            setModalOpen(true);
                        }}
                        className="inline-flex items-center gap-1.5 rounded-xl bg-cortex-primary px-4 py-2 text-xs font-semibold text-cortex-bg transition-opacity hover:opacity-90"
                    >
                        <Plus className="h-4 w-4" />
                        <span>New Project</span>
                    </button>
                </div>
            </header>

            <div className="flex items-start gap-2.5 rounded-2xl border border-cortex-border/80 bg-cortex-surface/70 px-4 py-3 text-xs text-cortex-text-muted">
                <Info className="mt-0.5 h-4 w-4 flex-shrink-0 text-cortex-info" />
                <p>
                    Selecting a project sets your active working context while keeping one universal{" "}
                    <span className="font-medium text-cortex-text-main">{assistantName}</span>. Threads, subordinate
                    project instructions, and scoped project memory stay isolated per project, and archiving preserves
                    historical records non-destructively. Explicitly subscribed shared channels reference authorized
                    Managed Exchange knowledge without duplicating records.
                </p>
            </div>

            {projectsError ? (
                <div className="rounded-xl border border-cortex-danger/40 bg-cortex-danger/10 px-4 py-3 text-xs text-cortex-danger">
                    {projectsError}
                </div>
            ) : null}

            {isFetchingProjects && displayedProjects.length === 0 ? (
                <div className="rounded-2xl border border-cortex-border bg-cortex-surface p-8 text-center text-sm text-cortex-text-muted">
                    Loading projects…
                </div>
            ) : displayedProjects.length === 0 ? (
                <div className="rounded-2xl border border-dashed border-cortex-border bg-cortex-surface/60 p-10 text-center">
                    <FolderKanban className="mx-auto h-8 w-8 text-cortex-text-muted/60" />
                    <h2 className="mt-3 text-base font-semibold text-cortex-text-main">No projects yet</h2>
                    <p className="mt-1 text-sm text-cortex-text-muted">
                        Create a project to keep an ongoing initiative organized without setting up teams or workflows first.
                    </p>
                    <button
                        type="button"
                        onClick={() => {
                            setEditingProject(null);
                            setModalOpen(true);
                        }}
                        className="mt-4 inline-flex items-center gap-1.5 rounded-xl bg-cortex-primary px-4 py-2 text-xs font-semibold text-cortex-bg transition-opacity hover:opacity-90"
                    >
                        <Plus className="h-4 w-4" />
                        <span>Create your first project</span>
                    </button>
                </div>
            ) : (
                <div className="grid gap-4 md:grid-cols-2" data-testid="projects-grid">
                    {displayedProjects.map((project) => {
                        const isActiveContext = activeProjectId === project.id;
                        return (
                            <article
                                key={project.id}
                                data-testid={`project-card-${project.id}`}
                                className={`flex flex-col justify-between gap-4 rounded-2xl border bg-cortex-surface p-5 transition-colors ${
                                    isActiveContext ? "border-cortex-primary/60" : "border-cortex-border"
                                }`}
                            >
                                <div className="space-y-2">
                                    <div className="flex items-start justify-between gap-2">
                                        <h2 className="text-base font-semibold text-cortex-text-main">{project.name}</h2>
                                        <span
                                            className={`rounded-full border px-2 py-0.5 text-[11px] font-medium capitalize ${STATUS_BADGE[project.status]}`}
                                        >
                                            {project.status}
                                        </span>
                                    </div>
                                    {project.purpose ? (
                                        <p className="text-sm text-cortex-text-muted">{project.purpose}</p>
                                    ) : (
                                        <p className="text-xs italic text-cortex-text-muted/70">No purpose note yet.</p>
                                    )}
                                    {project.instructions ? (
                                        <p className="line-clamp-2 rounded-xl border border-cortex-border/60 bg-cortex-bg px-3 py-2 text-xs text-cortex-text-muted">
                                            {project.instructions}
                                        </p>
                                    ) : null}
                                </div>

                                <div className="flex flex-wrap items-center justify-between gap-2 border-t border-cortex-border/60 pt-3">
                                    <div className="flex items-center gap-2">
                                        {project.status !== "archived" ? (
                                            <button
                                                type="button"
                                                data-testid={`project-open-${project.id}`}
                                                onClick={() => {
                                                    selectProject(project.id);
                                                    router.push("/dashboard");
                                                }}
                                                className="inline-flex items-center gap-1.5 rounded-lg bg-cortex-primary px-3 py-1.5 text-xs font-semibold text-cortex-bg transition-opacity hover:opacity-90"
                                            >
                                                <span>{isActiveContext ? "Active Context" : "Open in Workspace"}</span>
                                                <ArrowRight className="h-3.5 w-3.5" />
                                            </button>
                                        ) : null}
                                        <button
                                            type="button"
                                            data-testid={`project-edit-${project.id}`}
                                            onClick={() => {
                                                setEditingProject(project);
                                                setModalOpen(true);
                                            }}
                                            className="inline-flex items-center gap-1 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:text-cortex-text-main"
                                        >
                                            <Pencil className="h-3.5 w-3.5" />
                                            <span>Edit</span>
                                        </button>
                                        {project.status !== "archived" ? (
                                            <button
                                                type="button"
                                                data-testid={`project-channels-${project.id}`}
                                                onClick={() => setChannelsProject(project)}
                                                className="inline-flex items-center gap-1 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:text-cortex-text-main"
                                            >
                                                <Radio className="h-3.5 w-3.5" />
                                                <span>Channels</span>
                                            </button>
                                        ) : null}
                                    </div>

                                    {project.status !== "archived" ? (
                                        <button
                                            type="button"
                                            data-testid={`project-archive-${project.id}`}
                                            onClick={() => void archiveProject(project.id)}
                                            className="inline-flex items-center gap-1 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:border-cortex-warning/50 hover:text-cortex-warning"
                                        >
                                            <Archive className="h-3.5 w-3.5" />
                                            <span>Archive</span>
                                        </button>
                                    ) : null}
                                </div>
                            </article>
                        );
                    })}
                </div>
            )}

            <ProjectFormModal
                open={modalOpen}
                mode={editingProject ? "edit" : "create"}
                initialProject={editingProject}
                errorMessage={projectsError}
                onClose={() => {
                    setModalOpen(false);
                    setEditingProject(null);
                }}
                onSubmitCreate={createProject}
                onSubmitEdit={updateProject}
            />
            <ProjectChannelsModal
                open={channelsProject !== null}
                projectId={channelsProject?.id ?? null}
                projectName={channelsProject?.name ?? ""}
                onClose={() => setChannelsProject(null)}
            />
        </div>
    );
}
