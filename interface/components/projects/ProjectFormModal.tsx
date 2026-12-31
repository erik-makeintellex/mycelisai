"use client";

import { useEffect, useState } from "react";
import { FolderKanban, X } from "lucide-react";
import type {
    ProjectCreateInput,
    ProjectRecord,
    ProjectStatus,
    ProjectUpdateInput,
} from "@/store/cortexStoreProjectsSlice";

interface ProjectFormModalProps {
    open: boolean;
    mode: "create" | "edit";
    initialProject?: ProjectRecord | null;
    errorMessage?: string | null;
    onClose: () => void;
    onSubmitCreate?: (input: ProjectCreateInput) => Promise<ProjectRecord | null>;
    onSubmitEdit?: (id: string, patch: ProjectUpdateInput) => Promise<ProjectRecord | null>;
}

export function ProjectFormModal({
    open,
    mode,
    initialProject,
    errorMessage,
    onClose,
    onSubmitCreate,
    onSubmitEdit,
}: ProjectFormModalProps) {
    const [name, setName] = useState("");
    const [purpose, setPurpose] = useState("");
    const [instructions, setInstructions] = useState("");
    const [status, setStatus] = useState<ProjectStatus>("active");
    const [submitting, setSubmitting] = useState(false);
    const [localError, setLocalError] = useState<string | null>(null);

    useEffect(() => {
        if (!open) return;
        if (mode === "edit" && initialProject) {
            setName(initialProject.name);
            setPurpose(initialProject.purpose);
            setInstructions(initialProject.instructions);
            setStatus(initialProject.status);
        } else {
            setName("");
            setPurpose("");
            setInstructions("");
            setStatus("active");
        }
        setLocalError(null);
    }, [open, mode, initialProject]);

    useEffect(() => {
        if (!open) return;
        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === "Escape") onClose();
        };
        document.addEventListener("keydown", onKeyDown);
        return () => document.removeEventListener("keydown", onKeyDown);
    }, [open, onClose]);

    if (!open) return null;

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        const trimmedName = name.trim();
        if (!trimmedName) {
            setLocalError("Project name is required.");
            return;
        }
        setSubmitting(true);
        setLocalError(null);
        try {
            let saved: ProjectRecord | null = null;
            if (mode === "edit" && initialProject && onSubmitEdit) {
                saved = await onSubmitEdit(initialProject.id, {
                    name: trimmedName,
                    purpose: purpose.trim(),
                    instructions: instructions.trim(),
                    status,
                });
            } else if (onSubmitCreate) {
                saved = await onSubmitCreate({
                    name: trimmedName,
                    purpose: purpose.trim(),
                    instructions: instructions.trim(),
                });
            }
            if (saved) {
                onClose();
            }
        } finally {
            setSubmitting(false);
        }
    };

    const shownError = localError || errorMessage;

    return (
        <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="project-modal-title"
            data-testid="project-form-modal"
            className="fixed inset-0 z-50 flex items-center justify-center bg-cortex-bg/80 p-4 backdrop-blur-sm"
            onClick={(e) => {
                if (e.target === e.currentTarget) onClose();
            }}
        >
            <div className="w-full max-w-lg rounded-2xl border border-cortex-border bg-cortex-surface p-5 shadow-2xl">
                <div className="flex items-center justify-between gap-3 border-b border-cortex-border/70 pb-3">
                    <div className="flex items-center gap-2.5">
                        <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-cortex-primary/15 text-cortex-primary">
                            <FolderKanban className="h-4 w-4" />
                        </div>
                        <h2 id="project-modal-title" className="text-base font-semibold text-cortex-text-main">
                            {mode === "edit" ? "Edit Project" : "New Project"}
                        </h2>
                    </div>
                    <button
                        type="button"
                        aria-label="Close modal"
                        onClick={onClose}
                        className="rounded-lg p-1.5 text-cortex-text-muted transition-colors hover:bg-cortex-bg hover:text-cortex-text-main"
                    >
                        <X className="h-4 w-4" />
                    </button>
                </div>

                <form onSubmit={handleSubmit} className="mt-4 space-y-4">
                    <div>
                        <label htmlFor="project-name-input" className="block text-xs font-medium text-cortex-text-muted">
                            Project name
                        </label>
                        <input
                            id="project-name-input"
                            data-testid="project-name-input"
                            type="text"
                            maxLength={160}
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            placeholder="e.g. Home Intelligence Infrastructure"
                            className="mt-1.5 w-full rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 text-sm text-cortex-text-main placeholder:text-cortex-text-muted/60 focus:border-cortex-primary focus:outline-none"
                            autoFocus
                        />
                    </div>

                    <div>
                        <label htmlFor="project-purpose-input" className="block text-xs font-medium text-cortex-text-muted">
                            Purpose &amp; evolving intent
                        </label>
                        <textarea
                            id="project-purpose-input"
                            data-testid="project-purpose-input"
                            rows={2}
                            value={purpose}
                            onChange={(e) => setPurpose(e.target.value)}
                            placeholder="What are you exploring, building, or coordinating in this project?"
                            className="mt-1.5 w-full rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 text-sm text-cortex-text-main placeholder:text-cortex-text-muted/60 focus:border-cortex-primary focus:outline-none"
                        />
                    </div>

                    <div>
                        <label htmlFor="project-instructions-input" className="block text-xs font-medium text-cortex-text-muted">
                            Project-specific instructions (saved for P2 scoped context)
                        </label>
                        <textarea
                            id="project-instructions-input"
                            data-testid="project-instructions-input"
                            rows={3}
                            value={instructions}
                            onChange={(e) => setInstructions(e.target.value)}
                            placeholder="Optional conventions, goals, or reminders for this context."
                            className="mt-1.5 w-full rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 text-sm text-cortex-text-main placeholder:text-cortex-text-muted/60 focus:border-cortex-primary focus:outline-none"
                        />
                    </div>

                    {mode === "edit" ? (
                        <div>
                            <label htmlFor="project-status-select" className="block text-xs font-medium text-cortex-text-muted">
                                Lifecycle status
                            </label>
                            <select
                                id="project-status-select"
                                data-testid="project-status-select"
                                value={status}
                                onChange={(e) => setStatus(e.target.value as ProjectStatus)}
                                className="mt-1.5 w-full rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 text-sm text-cortex-text-main focus:border-cortex-primary focus:outline-none"
                            >
                                <option value="active">Active</option>
                                <option value="dormant">Dormant</option>
                                <option value="archived">Archived</option>
                            </select>
                        </div>
                    ) : null}

                    {shownError ? (
                        <p className="rounded-xl border border-cortex-danger/40 bg-cortex-danger/10 px-3 py-2 text-xs text-cortex-danger">
                            {shownError}
                        </p>
                    ) : null}

                    <div className="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={onClose}
                            className="rounded-xl border border-cortex-border bg-cortex-bg px-4 py-2 text-xs font-medium text-cortex-text-muted transition-colors hover:text-cortex-text-main"
                        >
                            Cancel
                        </button>
                        <button
                            type="submit"
                            data-testid="project-submit-button"
                            disabled={submitting}
                            className="rounded-xl bg-cortex-primary px-4 py-2 text-xs font-semibold text-cortex-bg transition-opacity hover:opacity-90 disabled:opacity-50"
                        >
                            {submitting ? "Saving..." : mode === "edit" ? "Save changes" : "Create project"}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}
