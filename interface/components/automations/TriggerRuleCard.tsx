"use client";

import { useState } from "react";
import {
    ChevronDown,
    ChevronRight,
    Clock,
    Layers,
    Pencil,
    Power,
    PowerOff,
    Shield,
    Trash2,
} from "lucide-react";
import type { TriggerRule } from "@/store/useCortexStore";

export default function TriggerRuleCard({
    rule,
    expanded,
    onToggleExpand,
    onToggleActive,
    onEdit,
    onDelete,
}: {
    rule: TriggerRule;
    expanded: boolean;
    onToggleExpand: () => void;
    onToggleActive: () => void;
    onEdit: () => void;
    onDelete: () => void;
}) {
    const [confirmDelete, setConfirmDelete] = useState(false);
    const hasCondition = Boolean(rule.condition && Object.keys(rule.condition).length > 0);

    return (
        <div
            data-testid={`trigger-rule-card-${rule.id}`}
            className={`rounded-lg border transition-colors ${
                rule.is_active
                    ? "border-cortex-border bg-cortex-surface"
                    : "border-cortex-border/50 bg-cortex-surface/50 opacity-60"
            }`}
        >
            <div
                className="flex items-center gap-3 px-4 py-3 cursor-pointer"
                onClick={onToggleExpand}
            >
                {expanded ? (
                    <ChevronDown size={14} className="text-cortex-text-muted flex-shrink-0" />
                ) : (
                    <ChevronRight size={14} className="text-cortex-text-muted flex-shrink-0" />
                )}

                <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-2">
                        <span className="text-sm font-medium text-cortex-text-main truncate">
                            {rule.name}
                        </span>
                        <span
                            className={`px-1.5 py-0.5 text-[10px] font-mono rounded ${
                                rule.mode === "auto_execute"
                                    ? "bg-amber-500/10 text-amber-400"
                                    : "bg-cortex-primary/10 text-cortex-primary"
                            }`}
                        >
                            {rule.mode === "auto_execute" ? "auto" : "propose"}
                        </span>
                        {!rule.is_active && (
                            <span className="px-1.5 py-0.5 text-[10px] font-mono rounded bg-cortex-border text-cortex-text-muted">
                                disabled
                            </span>
                        )}
                    </div>
                    <div className="flex items-center gap-3 mt-0.5">
                        <span className="text-xs text-cortex-text-muted font-mono">
                            {rule.event_pattern}
                        </span>
                        <span className="text-xs text-cortex-text-muted">
                            &rarr; {rule.target_mission_id.slice(0, 8)}...
                        </span>
                    </div>
                </div>

                <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
                    <button
                        type="button"
                        data-testid={`edit-trigger-rule-${rule.id}`}
                        onClick={onEdit}
                        className="p-1.5 rounded text-cortex-text-muted hover:text-cortex-primary hover:bg-cortex-primary/10 transition-colors"
                        title="Edit rule"
                    >
                        <Pencil size={14} />
                    </button>
                    <button
                        type="button"
                        onClick={onToggleActive}
                        className={`p-1.5 rounded transition-colors ${
                            rule.is_active
                                ? "text-cortex-success hover:bg-cortex-success/10"
                                : "text-cortex-text-muted hover:bg-cortex-border"
                        }`}
                        title={rule.is_active ? "Deactivate" : "Activate"}
                    >
                        {rule.is_active ? <Power size={14} /> : <PowerOff size={14} />}
                    </button>
                    {confirmDelete ? (
                        <div className="flex items-center gap-1">
                            <button
                                type="button"
                                onClick={() => {
                                    onDelete();
                                    setConfirmDelete(false);
                                }}
                                className="px-2 py-1 text-[10px] font-medium rounded bg-red-500/10 text-red-400 hover:bg-red-500/20"
                            >
                                Confirm
                            </button>
                            <button
                                type="button"
                                onClick={() => setConfirmDelete(false)}
                                className="px-2 py-1 text-[10px] font-medium rounded text-cortex-text-muted hover:bg-cortex-border"
                            >
                                Cancel
                            </button>
                        </div>
                    ) : (
                        <button
                            type="button"
                            onClick={() => setConfirmDelete(true)}
                            className="p-1.5 rounded text-cortex-text-muted hover:text-red-400 hover:bg-red-500/10 transition-colors"
                            title="Delete"
                        >
                            <Trash2 size={14} />
                        </button>
                    )}
                </div>
            </div>

            {expanded && (
                <div className="px-4 pb-3 border-t border-cortex-border/50 pt-3 space-y-2">
                    {rule.description && (
                        <p className="text-xs text-cortex-text-muted">{rule.description}</p>
                    )}
                    <div className="grid grid-cols-3 gap-3">
                        <GuardBadge icon={<Clock size={12} />} label="Cooldown" value={`${rule.cooldown_seconds}s`} />
                        <GuardBadge icon={<Layers size={12} />} label="Max Depth" value={String(rule.max_depth)} />
                        <GuardBadge icon={<Shield size={12} />} label="Max Runs" value={String(rule.max_active_runs)} />
                    </div>
                    {hasCondition ? (
                        <p
                            data-testid={`trigger-rule-condition-${rule.id}`}
                            className="text-[11px] font-mono text-cortex-text-main bg-cortex-bg/80 border border-cortex-border/70 rounded px-2 py-1"
                        >
                            Condition: {JSON.stringify(rule.condition)}
                        </p>
                    ) : null}
                    {rule.last_fired_at && (
                        <p className="text-[10px] text-cortex-text-muted font-mono">
                            Last fired: {new Date(rule.last_fired_at).toLocaleString()}
                        </p>
                    )}
                    <p className="text-[10px] text-cortex-text-muted font-mono">
                        Target: {rule.target_mission_id}
                    </p>
                </div>
            )}
        </div>
    );
}

function GuardBadge({ icon, label, value }: { icon: React.ReactNode; label: string; value: string }) {
    return (
        <div className="flex items-center gap-1.5 text-xs text-cortex-text-muted">
            {icon}
            <span>{label}:</span>
            <span className="font-mono text-cortex-text-main">{value}</span>
        </div>
    );
}
