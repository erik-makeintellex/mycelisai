"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { FolderKanban, Plus } from "lucide-react";
import { ProjectFormModal } from "@/components/projects/ProjectFormModal";
import { useCortexStore } from "@/store/useCortexStore";

export function ZoneAProjectsSection({ collapsed }: { collapsed: boolean }) {
    const pathname = usePathname();
    const router = useRouter();
    const projects = useCortexStore((s) => s.projects);
    const activeProjectId = useCortexStore((s) => s.activeProjectId);
    const projectsError = useCortexStore((s) => s.projectsError);
    const fetchProjects = useCortexStore((s) => s.fetchProjects);
    const createProject = useCortexStore((s) => s.createProject);
    const selectProject = useCortexStore((s) => s.selectProject);
    const [createOpen, setCreateOpen] = useState(false);

    useEffect(() => {
        if (typeof fetchProjects === "function") {
            void fetchProjects(false);
        }
    }, [fetchProjects]);

    const activeProjects = (projects ?? []).filter((project) => project.status !== "archived");
    const visibleProjects = activeProjects.slice(0, 3);
    const hasMoreProjects = activeProjects.length > visibleProjects.length;
    const isProjectsRoute = pathname === "/projects" || pathname?.startsWith("/projects/") === true;

    if (collapsed) {
        return (
            <>
                <Link
                    href="/projects"
                    title="Projects"
                    aria-label="Projects"
                    data-testid="nav-projects"
                    className={`flex w-full items-center justify-center rounded-lg p-2.5 transition-all duration-200 ${
                        isProjectsRoute
                            ? "bg-cortex-primary text-cortex-bg shadow-[0_4px_14px_0_rgba(75,78,109,0.28)]"
                            : "text-cortex-text-muted hover:bg-cortex-bg hover:text-cortex-text-main"
                    }`}
                >
                    <FolderKanban className="h-5 w-5 flex-shrink-0" />
                </Link>
                <ProjectFormModal
                    open={createOpen}
                    mode="create"
                    errorMessage={projectsError}
                    onClose={() => setCreateOpen(false)}
                    onSubmitCreate={async (input) => {
                        const created = await createProject(input);
                        if (created) {
                            router.push("/dashboard");
                        }
                        return created;
                    }}
                />
            </>
        );
    }

    return (
        <div className="space-y-1" data-testid="nav-projects-section">
            <div className="flex items-center gap-1">
                <Link
                    href="/projects"
                    title="Projects — Durable contexts"
                    aria-label="Projects"
                    data-testid="nav-projects"
                    className={`flex flex-1 items-center justify-center rounded-lg px-2.5 py-2 transition-all duration-200 md:justify-start ${
                        isProjectsRoute
                            ? "bg-cortex-primary text-cortex-bg shadow-[0_4px_14px_0_rgba(75,78,109,0.28)]"
                            : "text-cortex-text-muted hover:bg-cortex-bg hover:text-cortex-text-main"
                    }`}
                >
                    <FolderKanban className="h-4 w-4 flex-shrink-0" />
                    <span className="ml-3 hidden min-w-0 truncate text-sm font-medium md:block">Projects</span>
                </Link>
                <button
                    type="button"
                    data-testid="nav-projects-new"
                    aria-label="New project"
                    title="New project"
                    onClick={() => setCreateOpen(true)}
                    className="hidden h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg border border-cortex-border/70 bg-cortex-bg/60 text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-text-main md:inline-flex"
                >
                    <Plus className="h-4 w-4" />
                </button>
            </div>

            {visibleProjects.length > 0 ? (
                <div className="hidden space-y-0.5 pl-4 md:block" data-testid="nav-projects-list">
                    {visibleProjects.map((project) => {
                        const isSelected = activeProjectId === project.id && pathname === "/dashboard";
                        return (
                            <button
                                key={project.id}
                                type="button"
                                data-testid={`nav-project-item-${project.id}`}
                                onClick={() => {
                                    selectProject(project.id);
                                    if (pathname !== "/dashboard") {
                                        router.push("/dashboard");
                                    }
                                }}
                                className={`flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-left text-xs transition-colors ${
                                    isSelected
                                        ? "bg-cortex-primary/15 font-semibold text-cortex-primary"
                                        : "text-cortex-text-muted hover:bg-cortex-bg hover:text-cortex-text-main"
                                }`}
                            >
                                <span className="truncate">{project.name}</span>
                                {project.status === "dormant" ? (
                                    <span className="ml-2 text-[10px] text-cortex-text-muted/70">dormant</span>
                                ) : null}
                            </button>
                        );
                    })}
                    {hasMoreProjects ? (
                        <Link
                            href="/projects"
                            className="block rounded-lg px-2.5 py-1 text-[11px] text-cortex-text-muted/80 transition-colors hover:text-cortex-primary"
                        >
                            All projects ({activeProjects.length})
                        </Link>
                    ) : null}
                </div>
            ) : null}

            <ProjectFormModal
                open={createOpen}
                mode="create"
                errorMessage={projectsError}
                onClose={() => setCreateOpen(false)}
                onSubmitCreate={async (input) => {
                    const created = await createProject(input);
                    if (created) {
                        router.push("/dashboard");
                    }
                    return created;
                }}
            />
        </div>
    );
}
