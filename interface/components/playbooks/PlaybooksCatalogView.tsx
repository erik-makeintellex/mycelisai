"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowRight, FolderOpen, Layers, Sparkles } from "lucide-react";
import {
  ORCHESTRATION_PLAYBOOK_STARTERS,
  POPULAR_DELIVERABLE_STARTERS,
  type SomaSuggestion,
} from "@/components/soma/somaCatalog";
import { useCortexStore } from "@/store/useCortexStore";

type CatalogFilter = "all" | "deliverables" | "playbooks";

export default function PlaybooksCatalogView() {
  const router = useRouter();
  const assistantName = useCortexStore((s) => s.assistantName) || "Soma";
  const [filter, setFilter] = useState<CatalogFilter>("all");

  const launchInSoma = (prompt: string) => {
    router.push(`/dashboard?prompt=${encodeURIComponent(prompt)}`);
  };

  const showDeliverables = filter === "all" || filter === "deliverables";
  const showPlaybooks = filter === "all" || filter === "playbooks";

  return (
    <div
      data-testid="playbooks-catalog-view"
      className="h-full overflow-y-auto bg-cortex-bg px-6 py-6"
    >
      <div className="mx-auto max-w-6xl space-y-6">
        <header className="flex flex-wrap items-end justify-between gap-4 border-b border-cortex-border pb-4">
          <div>
            <p className="text-[11px] font-mono uppercase tracking-[0.2em] text-cortex-primary">
              {assistantName} Playbooks
            </p>
            <h1 className="mt-1 text-2xl font-bold tracking-tight text-cortex-text-main">
              Playbooks
            </h1>
            <p className="mt-1 text-sm text-cortex-text-muted">
              Browse starter workflows and team playbooks, then launch any of them directly in {assistantName}.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Link
              href="/resources"
              className="inline-flex items-center gap-1.5 rounded-xl border border-cortex-border bg-cortex-surface px-3 py-2 text-xs font-medium text-cortex-text-main transition hover:border-cortex-primary/40 hover:text-cortex-primary"
            >
              <FolderOpen className="h-3.5 w-3.5 text-cortex-primary" />
              View Files
            </Link>
            <Link
              href="/dashboard"
              className="inline-flex items-center gap-1.5 rounded-xl bg-cortex-primary px-3 py-2 text-xs font-semibold text-cortex-bg transition hover:opacity-90"
            >
              Open {assistantName} Chat
              <ArrowRight className="h-3.5 w-3.5" />
            </Link>
          </div>
        </header>

        <div className="flex flex-wrap items-center gap-2" role="tablist" aria-label="Playbook categories">
          <FilterTab
            active={filter === "all"}
            testId="playbooks-filter-all"
            onClick={() => setFilter("all")}
            label={`All (${POPULAR_DELIVERABLE_STARTERS.length + ORCHESTRATION_PLAYBOOK_STARTERS.length})`}
          />
          <FilterTab
            active={filter === "deliverables"}
            testId="playbooks-filter-deliverables"
            onClick={() => setFilter("deliverables")}
            label={`Starter Workflows (${POPULAR_DELIVERABLE_STARTERS.length})`}
          />
          <FilterTab
            active={filter === "playbooks"}
            testId="playbooks-filter-orchestration"
            onClick={() => setFilter("playbooks")}
            label={`Team Playbooks (${ORCHESTRATION_PLAYBOOK_STARTERS.length})`}
          />
        </div>

        {showDeliverables && (
          <section className="space-y-3" data-testid="playbooks-deliverables-section">
            <div className="flex items-center gap-2">
              <Sparkles className="h-4 w-4 text-cortex-primary" />
              <h2 className="text-sm font-semibold uppercase tracking-wider text-cortex-text-main">
                Popular Starter Workflows
              </h2>
            </div>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {POPULAR_DELIVERABLE_STARTERS.map((item, index) => (
                <CatalogCard
                  key={item.label}
                  item={item}
                  testId={`deliverable-starter-${index}`}
                  accent="primary"
                  onLaunch={() => launchInSoma(item.prompt)}
                />
              ))}
            </div>
          </section>
        )}

        {showPlaybooks && (
          <section className="space-y-3" data-testid="playbooks-orchestration-section">
            <div className="flex items-center gap-2">
              <Layers className="h-4 w-4 text-cortex-primary" />
              <h2 className="text-sm font-semibold uppercase tracking-wider text-cortex-text-main">
                Team Playbooks
              </h2>
            </div>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {ORCHESTRATION_PLAYBOOK_STARTERS.map((item, index) => (
                <CatalogCard
                  key={item.label}
                  item={item}
                  testId={`orchestration-playbook-starter-${index}`}
                  accent="surface"
                  onLaunch={() => launchInSoma(item.prompt)}
                />
              ))}
            </div>
          </section>
        )}
      </div>
    </div>
  );
}

function FilterTab({
  active,
  label,
  testId,
  onClick,
}: {
  active: boolean;
  label: string;
  testId: string;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      role="tab"
      aria-selected={active}
      data-testid={testId}
      onClick={onClick}
      className={`rounded-xl border px-3 py-1.5 text-xs font-medium transition ${
        active
          ? "border-cortex-primary bg-cortex-primary text-cortex-bg"
          : "border-cortex-border bg-cortex-surface text-cortex-text-muted hover:border-cortex-primary/35 hover:text-cortex-text-main"
      }`}
    >
      {label}
    </button>
  );
}

function CatalogCard({
  item,
  testId,
  accent,
  onLaunch,
}: {
  item: SomaSuggestion;
  testId: string;
  accent: "primary" | "surface";
  onLaunch: () => void;
}) {
  const Icon = item.icon ?? Sparkles;
  const surfaceClass =
    accent === "primary"
      ? "border-cortex-primary/25 bg-cortex-primary/5 hover:border-cortex-primary/50 hover:bg-cortex-primary/10"
      : "border-cortex-border bg-cortex-surface hover:border-cortex-primary/40 hover:bg-cortex-primary/5";

  return (
    <button
      type="button"
      data-testid={testId}
      onClick={onLaunch}
      className={`group flex flex-col justify-between rounded-2xl border p-4 text-left transition ${surfaceClass}`}
    >
      <div>
        <div className="flex items-start justify-between gap-2">
          <span className="flex items-center gap-2 text-sm font-semibold text-cortex-text-main">
            <Icon className="h-4 w-4 flex-shrink-0 text-cortex-primary" />
            {item.label}
          </span>
          {item.badge ? (
            <span className="rounded-full border border-cortex-primary/30 bg-cortex-primary/10 px-2 py-0.5 text-[10px] font-mono text-cortex-primary">
              {item.badge}
            </span>
          ) : null}
        </div>
        <p className="mt-2 text-xs leading-5 text-cortex-text-muted">
          {item.detail || item.summary}
        </p>
      </div>
      <span className="mt-4 inline-flex items-center gap-1 text-xs font-medium text-cortex-primary opacity-85 transition group-hover:opacity-100">
        Launch in Soma
        <ArrowRight className="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" />
      </span>
    </button>
  );
}
