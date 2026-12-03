"use client";

import { useEffect, useState } from "react";
import { Loader2, Plus, ScrollText, Zap } from "lucide-react";
import { useCortexStore, type TriggerRule } from "@/store/useCortexStore";
import LoadFailureState from "@/components/shared/LoadFailureState";
import CreateRuleForm from "@/components/automations/CreateRuleForm";
import TriggerRuleCard from "@/components/automations/TriggerRuleCard";

export default function TriggerRulesTab() {
    const rules = useCortexStore((s) => s.triggerRules);
    const isFetching = useCortexStore((s) => s.isFetchingTriggers);
    const fetchTriggerRules = useCortexStore((s) => s.fetchTriggerRules);
    const triggerRulesLoadError = useCortexStore((s) => s.triggerRulesLoadError);
    const createTriggerRule = useCortexStore((s) => s.createTriggerRule);
    const updateTriggerRule = useCortexStore((s) => s.updateTriggerRule);
    const deleteTriggerRule = useCortexStore((s) => s.deleteTriggerRule);
    const toggleTriggerRule = useCortexStore((s) => s.toggleTriggerRule);
    const [showCreate, setShowCreate] = useState(false);
    const [editingRule, setEditingRule] = useState<TriggerRule | null>(null);
    const [expandedRule, setExpandedRule] = useState<string | null>(null);

    useEffect(() => {
        fetchTriggerRules();
    }, [fetchTriggerRules]);

    return (
        <div className="h-full flex flex-col p-6 gap-4">
            <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                    <ScrollText size={18} className="text-cortex-primary" />
                    <div>
                        <h2 className="text-sm font-semibold text-cortex-text-main">
                            Trigger Rules
                        </h2>
                        <p className="text-xs text-cortex-text-muted">
                            Declarative IF/THEN rules evaluated on event ingest
                        </p>
                    </div>
                </div>
                <button
                    type="button"
                    onClick={() => {
                        setEditingRule(null);
                        setShowCreate((prev) => !prev);
                    }}
                    className="flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-md bg-cortex-primary/10 text-cortex-primary hover:bg-cortex-primary/20 transition-colors"
                >
                    <Plus size={14} />
                    New Rule
                </button>
            </div>

            {showCreate && !editingRule ? (
                <CreateRuleForm
                    onCreate={async (rule) => {
                        await createTriggerRule(rule);
                        setShowCreate(false);
                    }}
                    onCancel={() => setShowCreate(false)}
                />
            ) : null}

            {editingRule ? (
                <CreateRuleForm
                    key={editingRule.id}
                    initialRule={editingRule}
                    onCreate={async (updated) => {
                        await updateTriggerRule(editingRule.id, updated);
                        setEditingRule(null);
                    }}
                    onCancel={() => setEditingRule(null)}
                />
            ) : null}

            <div className="flex-1 overflow-y-auto space-y-2">
                {isFetching && rules.length === 0 ? (
                    <div className="flex items-center justify-center h-32">
                        <Loader2 size={18} className="animate-spin text-cortex-text-muted" />
                    </div>
                ) : !isFetching && triggerRulesLoadError && rules.length === 0 ? (
                    <LoadFailureState
                        title="Could not load trigger rules"
                        detail={triggerRulesLoadError}
                        onRetry={() => void fetchTriggerRules()}
                        testId="trigger-rules-load-failure"
                    />
                ) : rules.length === 0 ? (
                    <EmptyState />
                ) : (
                    rules.map((rule) => (
                        <TriggerRuleCard
                            key={rule.id}
                            rule={rule}
                            expanded={expandedRule === rule.id}
                            onToggleExpand={() =>
                                setExpandedRule(expandedRule === rule.id ? null : rule.id)
                            }
                            onToggleActive={() =>
                                toggleTriggerRule(rule.id, !rule.is_active)
                            }
                            onEdit={() => {
                                setShowCreate(false);
                                setEditingRule(rule);
                            }}
                            onDelete={() => deleteTriggerRule(rule.id)}
                        />
                    ))
                )}
            </div>

            {rules.length > 0 && (
                <div className="text-xs text-cortex-text-muted border-t border-cortex-border/50 pt-3">
                    {rules.filter((r) => r.is_active).length} active /{" "}
                    {rules.length} total rules
                </div>
            )}
        </div>
    );
}

function EmptyState() {
    return (
        <div className="flex flex-col items-center justify-center h-48 text-center gap-3">
            <div className="w-12 h-12 rounded-full bg-cortex-primary/5 flex items-center justify-center">
                <Zap size={20} className="text-cortex-primary/40" />
            </div>
            <div>
                <p className="text-sm text-cortex-text-main font-medium">
                    No trigger rules defined
                </p>
                <p className="text-xs text-cortex-text-muted mt-1 max-w-xs">
                    Trigger rules fire automatically when specific mission events occur.
                    Create your first rule to get started.
                </p>
            </div>
        </div>
    );
}
