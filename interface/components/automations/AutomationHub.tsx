"use client";

import React, { useState } from "react";
import { ArrowRight, Cable, ShieldCheck, Users, Clock3, Sparkles } from "lucide-react";
import TeamInstantiationWizard from "@/components/automations/TeamInstantiationWizard";

function ActionCard({
    title,
    description,
    actionLabel,
    onOpen,
}: {
    title: string;
    description: string;
    actionLabel: string;
    onOpen: () => void;
}) {
    return (
        <div className="rounded-xl border border-cortex-border bg-cortex-surface p-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
            <div>
                <h3 className="text-sm font-semibold text-cortex-text-main">{title}</h3>
                <p className="text-xs text-cortex-text-muted mt-1">{description}</p>
            </div>
            <button
                type="button"
                onClick={onOpen}
                className="inline-flex items-center justify-center gap-1.5 shrink-0 px-3 py-1.5 rounded border border-cortex-primary/30 bg-cortex-primary/5 text-cortex-primary text-xs font-mono hover:bg-cortex-primary/15 transition-colors"
            >
                {actionLabel}
                <ArrowRight className="w-3.5 h-3.5" />
            </button>
        </div>
    );
}

export default function AutomationHub({
    openTab,
    advancedMode,
}: {
    openTab: (tab: "triggers" | "approvals" | "teams" | "wiring") => void;
    advancedMode: boolean;
}) {
    const [showWizard, setShowWizard] = useState(false);

    return (
        <div className="h-full p-6 overflow-y-auto">
            <div className="grid grid-cols-1 xl:grid-cols-2 gap-6">
                <section className="space-y-4">
                    <div data-testid="automations-hub-baseline" className="sr-only">automations-hub-baseline</div>
                    <h2 className="text-sm font-mono font-bold uppercase tracking-wide text-cortex-text-main">Available Now</h2>
                    <ActionCard
                        title="Trigger Rules"
                        description="Route mission events into controlled downstream actions."
                        actionLabel="Manage Trigger Rules"
                        onOpen={() => openTab("triggers")}
                    />
                    <ActionCard
                        title="Approvals"
                        description="Review governance-gated proposals and release execution."
                        actionLabel="Review Approvals"
                        onOpen={() => openTab("approvals")}
                    />
                    {advancedMode && (
                        <>
                            <ActionCard
                                title="Shared Teams"
                                description="Inspect shared execution teams, online specialists, and current readiness."
                                actionLabel="Inspect Shared Teams"
                                onOpen={() => openTab("teams")}
                            />
                            <ActionCard
                                title="Workflow Builder"
                                description="Inspect and adjust advanced workflow structure when you need lower-level control."
                                actionLabel="Open Workflow Builder"
                                onOpen={() => openTab("wiring")}
                            />
                        </>
                    )}
                    <div className="rounded-xl border border-cortex-primary/25 bg-cortex-primary/10 p-4 space-y-3">
                        <div className="flex items-start justify-between gap-2">
                            <div>
                                <h3 className="text-sm font-semibold text-cortex-text-main flex items-center gap-2">
                                    <Sparkles className="w-4 h-4 text-cortex-primary" />
                                    Guided Setup
                                </h3>
                                <p className="text-xs text-cortex-text-muted mt-1">
                                    Walk through a guided path from objective to readiness without dropping into advanced workflow editing.
                                </p>
                            </div>
                            <button
                                onClick={() => setShowWizard((s) => !s)}
                                data-testid="open-instantiation-wizard"
                                className="px-2.5 py-1.5 rounded border border-cortex-primary/30 text-cortex-primary text-xs font-mono hover:bg-cortex-primary/10 shrink-0"
                            >
                                {showWizard ? "Hide Wizard" : "Open Wizard"}
                            </button>
                        </div>
                        {showWizard ? <TeamInstantiationWizard openTab={openTab} /> : null}
                    </div>
                </section>

                <section className="space-y-4">
                    <h2 className="text-sm font-mono font-bold uppercase tracking-wide text-cortex-text-main">Coming Soon</h2>
                    <div className="rounded-xl border border-cortex-warning/30 bg-cortex-warning/10 p-4 space-y-2">
                        <div className="flex items-center gap-2 text-cortex-warning">
                            <Clock3 className="w-4 h-4" />
                            <h3 className="text-sm font-semibold">Scheduler</h3>
                        </div>
                        <p className="text-xs text-cortex-text-muted">Recurring schedules are planned for an upcoming release. Use event-driven Trigger Rules today.</p>
                    </div>

                    <div className="rounded-xl border border-cortex-border bg-cortex-surface p-4">
                        <button
                            onClick={() => openTab("triggers")}
                            className="w-full px-3 py-2 rounded border border-cortex-primary/30 text-cortex-primary font-mono text-sm hover:bg-cortex-primary/10 flex items-center justify-center gap-2"
                        >
                            Set Up Your First Automation Chain
                            <ArrowRight className="w-4 h-4" />
                        </button>
                        <ol className="mt-3 text-xs font-mono text-cortex-text-muted space-y-1.5">
                            <li className="flex items-center gap-2"><Cable className="w-3 h-3" />1. Create Trigger</li>
                            <li className="flex items-center gap-2"><ShieldCheck className="w-3 h-3" />2. Set Propose Mode</li>
                            <li className="flex items-center gap-2"><Users className="w-3 h-3" />3. Route to Team</li>
                            <li>4. Review Approval</li>
                            <li>5. Execute</li>
                        </ol>
                    </div>
                </section>
            </div>
        </div>
    );
}
