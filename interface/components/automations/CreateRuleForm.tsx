"use client";

import { useState, useCallback, useEffect } from "react";
import { Loader2, Zap } from "lucide-react";
import { useCortexStore, type TriggerRule, type TriggerRuleCreate } from "@/store/useCortexStore";

const EVENT_PATTERNS = [
    { value: "mission.completed", label: "Mission Completed" },
    { value: "mission.failed", label: "Mission Failed" },
    { value: "mission.started", label: "Mission Started" },
    { value: "tool.completed", label: "Tool Completed" },
    { value: "tool.failed", label: "Tool Failed" },
    { value: "artifact.created", label: "Artifact Created" },
    { value: "memory.stored", label: "Memory Stored" },
    { value: "team.spawned", label: "Team Spawned" },
    { value: "team.stopped", label: "Team Stopped" },
    { value: "agent.started", label: "Agent Started" },
    { value: "agent.stopped", label: "Agent Stopped" },
];

function serializeInitialCondition(condition?: Record<string, unknown> | string): string {
    if (!condition) return "";
    if (typeof condition === "string") return condition;
    if (Object.keys(condition).length === 0) return "";
    return JSON.stringify(condition);
}

function parseConditionInput(raw: string): { value?: Record<string, unknown>; error?: string } {
    const trimmed = raw.trim();
    if (!trimmed || trimmed === "{}") return { value: undefined };
    if (trimmed.startsWith("{")) {
        try {
            const parsed = JSON.parse(trimmed);
            if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
                return { error: "Condition JSON must be an object (e.g. {\"severity\":\"error\"})." };
            }
            return { value: parsed as Record<string, unknown> };
        } catch {
            return { error: "Invalid JSON in condition. Fix syntax or use key=value clauses." };
        }
    }
    // Parse simple key=value clauses into a JSON object for deterministic fail-closed matching
    const parts = trimmed.replaceAll("&&", ",").split(",").map((p) => p.trim()).filter(Boolean);
    const out: Record<string, unknown> = {};
    for (const part of parts) {
        const neq = part.indexOf("!=");
        const contains = part.indexOf("~=");
        const eq = part.indexOf("=");
        if (neq > 0) {
            out[part.slice(0, neq).trim()] = { op: "neq", value: part.slice(neq + 2).trim() };
        } else if (contains > 0) {
            out[part.slice(0, contains).trim()] = { op: "contains", value: part.slice(contains + 2).trim() };
        } else if (eq > 0) {
            const k = part.slice(0, eq).trim();
            const v = part.slice(eq + 1).trim();
            if (!k || !v) return { error: `Invalid condition clause: "${part}". Use key=value.` };
            out[k] = v;
        } else {
            return { error: `Invalid condition clause: "${part}". Use JSON or key=value.` };
        }
    }
    return { value: out };
}

/** Create or edit a declarative trigger rule. */
export default function CreateRuleForm({
    initialRule,
    onCreate,
    onCancel,
}: {
    initialRule?: TriggerRule;
    onCreate: (rule: TriggerRuleCreate) => Promise<void>;
    onCancel: () => void;
}) {
    const isEdit = Boolean(initialRule);
    const missions = useCortexStore((s) => s.missions) ?? [];
    const fetchMissions = useCortexStore((s) => s.fetchMissions);
    const [name, setName] = useState(initialRule?.name ?? "");
    const [description, setDescription] = useState(initialRule?.description ?? "");
    const [eventPattern, setEventPattern] = useState(initialRule?.event_pattern ?? "mission.completed");
    const [conditionText, setConditionText] = useState(serializeInitialCondition(initialRule?.condition));
    const [conditionError, setConditionError] = useState<string | null>(null);
    const [targetMissionId, setTargetMissionId] = useState(initialRule?.target_mission_id ?? "");
    const [mode, setMode] = useState<"propose" | "auto_execute">(initialRule?.mode ?? "propose");
    const [cooldown, setCooldown] = useState(initialRule?.cooldown_seconds ?? 60);
    const [maxDepth, setMaxDepth] = useState(initialRule?.max_depth ?? 5);
    const [maxActiveRuns, setMaxActiveRuns] = useState(initialRule?.max_active_runs ?? 3);
    const [saving, setSaving] = useState(false);

    useEffect(() => {
        if (missions.length === 0) void fetchMissions?.();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const handleSubmit = useCallback(async () => {
        if (!name.trim() || !targetMissionId.trim()) return;
        const parsed = parseConditionInput(conditionText);
        if (parsed.error) {
            setConditionError(parsed.error);
            return;
        }
        setConditionError(null);
        setSaving(true);
        try {
            await onCreate({
                name: name.trim(),
                description: description.trim() || undefined,
                event_pattern: eventPattern,
                condition: parsed.value ?? {},
                target_mission_id: targetMissionId.trim(),
                mode,
                cooldown_seconds: cooldown,
                max_depth: maxDepth,
                max_active_runs: maxActiveRuns,
                is_active: initialRule ? initialRule.is_active : true,
            });
        } finally {
            setSaving(false);
        }
    }, [name, description, eventPattern, conditionText, targetMissionId, mode, cooldown, maxDepth, maxActiveRuns, initialRule, onCreate]);

    return (
        <div
            data-testid={isEdit ? "edit-trigger-rule-form" : "create-trigger-rule-form"}
            className="rounded-lg border border-cortex-primary/30 bg-cortex-surface p-4 space-y-3"
        >
            <h3 className="text-xs font-semibold text-cortex-primary uppercase tracking-wider">
                {isEdit ? "Edit Trigger Rule" : "New Trigger Rule"}
            </h3>

            <div>
                <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">
                    Name
                </label>
                <input
                    aria-label="Rule name"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder="e.g. Auto-archive on completion"
                    className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main placeholder:text-cortex-text-muted/40 focus:outline-none focus:ring-1 focus:ring-cortex-primary"
                />
            </div>

            <div>
                <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">
                    Description (optional)
                </label>
                <input
                    aria-label="Rule description"
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    placeholder="What this rule does"
                    className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main placeholder:text-cortex-text-muted/40 focus:outline-none focus:ring-1 focus:ring-cortex-primary"
                />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                    <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">When (event)</label>
                    <select
                        aria-label="Event pattern"
                        value={eventPattern}
                        onChange={(e) => setEventPattern(e.target.value)}
                        className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main focus:outline-none focus:ring-1 focus:ring-cortex-primary"
                    >
                        {EVENT_PATTERNS.map((ep) => (
                            <option key={ep.value} value={ep.value}>{ep.label}</option>
                        ))}
                    </select>
                </div>

                <div>
                    <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">Target Mission</label>
                    {missions.length > 0 && (
                        <select
                            aria-label="Select target mission"
                            data-testid="trigger-rule-mission-select"
                            value={missions.some((m) => m.id === targetMissionId) ? targetMissionId : ""}
                            onChange={(e) => { if (e.target.value) setTargetMissionId(e.target.value); }}
                            className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main focus:outline-none focus:ring-1 focus:ring-cortex-primary"
                        >
                            <option value="">Choose mission or enter ID below...</option>
                            {missions.map((m) => (
                                <option key={m.id} value={m.id}>{m.intent ? `${m.intent} (${m.id.slice(0, 8)})` : m.id}</option>
                            ))}
                        </select>
                    )}
                    <input
                        aria-label="Target mission ID"
                        value={targetMissionId}
                        onChange={(e) => setTargetMissionId(e.target.value)}
                        placeholder={missions.length > 0 ? "Or enter custom mission UUID" : "UUID of mission to launch"}
                        className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main placeholder:text-cortex-text-muted/40 focus:outline-none focus:ring-1 focus:ring-cortex-primary"
                    />
                </div>
            </div>

            <div>
                <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">
                    Condition Filter (optional, fail-closed JSON or key=value)
                </label>
                <input
                    data-testid="trigger-rule-condition-input"
                    aria-label="Rule condition"
                    value={conditionText}
                    onChange={(e) => {
                        setConditionText(e.target.value);
                        if (conditionError) setConditionError(null);
                    }}
                    placeholder='e.g. {"severity":"error"} or severity=error && source_agent!=bot'
                    className="mt-1 w-full px-3 py-1.5 text-xs font-mono rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main placeholder:text-cortex-text-muted/40 focus:outline-none focus:ring-1 focus:ring-cortex-primary"
                />
                {conditionError ? (
                    <p role="alert" data-testid="trigger-rule-condition-error" className="mt-1 text-xs text-cortex-danger">
                        {conditionError}
                    </p>
                ) : null}
            </div>

            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
                <div>
                    <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">Mode</label>
                    <select aria-label="Execution mode" value={mode} onChange={(e) => setMode(e.target.value as "propose" | "auto_execute")} className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main focus:outline-none focus:ring-1 focus:ring-cortex-primary">
                        <option value="propose">Propose</option>
                        <option value="auto_execute">Auto Execute</option>
                    </select>
                </div>
                <div>
                    <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">Cooldown (s)</label>
                    <input type="number" min={0} value={cooldown} onChange={(e) => setCooldown(Number(e.target.value))} className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main focus:outline-none focus:ring-1 focus:ring-cortex-primary" />
                </div>
                <div>
                    <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">Max Depth</label>
                    <input type="number" min={1} max={10} value={maxDepth} onChange={(e) => setMaxDepth(Number(e.target.value))} className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main focus:outline-none focus:ring-1 focus:ring-cortex-primary" />
                </div>
                <div>
                    <label className="text-[10px] font-medium text-cortex-text-muted uppercase tracking-wider">Max Runs</label>
                    <input type="number" min={1} value={maxActiveRuns} onChange={(e) => setMaxActiveRuns(Number(e.target.value))} className="mt-1 w-full px-3 py-1.5 text-sm rounded-md bg-cortex-bg border border-cortex-border text-cortex-text-main focus:outline-none focus:ring-1 focus:ring-cortex-primary" />
                </div>
            </div>

            {mode === "auto_execute" && (
                <div className="flex items-center gap-2 px-3 py-2 rounded-md bg-cortex-warning/10 border border-cortex-warning/30">
                    <Zap size={14} className="text-cortex-warning flex-shrink-0" />
                    <span className="text-xs text-cortex-warning">
                        Auto-execute fires without human approval and requires an admin role.
                    </span>
                </div>
            )}

            <div className="flex items-center justify-end gap-2 pt-1">
                <button
                    type="button"
                    onClick={onCancel}
                    className="px-3 py-1.5 text-xs font-medium rounded-md text-cortex-text-muted hover:bg-cortex-border transition-colors"
                >
                    Cancel
                </button>
                <button
                    type="button"
                    data-testid={isEdit ? "save-trigger-rule-btn" : "create-trigger-rule-btn"}
                    onClick={handleSubmit}
                    disabled={saving || !name.trim() || !targetMissionId.trim()}
                    className="px-3 py-1.5 text-xs font-medium rounded-md bg-cortex-primary text-cortex-bg hover:bg-cortex-primary/80 disabled:opacity-40 disabled:cursor-not-allowed transition-colors flex items-center gap-1.5"
                >
                    {saving && <Loader2 size={12} className="animate-spin" />}
                    {isEdit ? "Save Changes" : "Create Rule"}
                </button>
            </div>
        </div>
    );
}
