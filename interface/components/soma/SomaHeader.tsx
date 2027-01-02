"use client";

import { useEffect, useRef, useState } from "react";
import { Activity, ChevronDown, ShieldCheck, Sparkles } from "lucide-react";
import { useCortexStore } from "@/store/useCortexStore";
import {
  CORE_RECOVERY_HINT,
  CORE_UNREACHABLE_TITLE,
  selectCoreReachability,
  type CoreReachability,
} from "@/lib/coreReachability";
import type { SomaWorkspaceState } from "./workspaceState";

const STATUS_COPY: Record<CoreReachability, string> = {
  online: "Ready",
  degraded: "Degraded",
  unreachable: CORE_UNREACHABLE_TITLE,
  unknown: "Checking…",
};

const POSTURE_COPY: Record<Exclude<CoreReachability, "online">, string> = {
  degraded: "Some supporting services are offline — actions may be limited",
  unreachable: "Actions unavailable until Core is reachable",
  unknown: "Checking service connection and approval settings",
};

const WORKSPACE_STATE_LABEL: Record<Exclude<SomaWorkspaceState, "intent_formation">, string> = {
  collaborative_understanding: "Planning",
  governed_manifestation: "Active Workspace",
};

export function SomaHeader({
  organizationName,
  status,
  activeMode,
  governancePosture = "Approvals required for changes",
  quickActions,
  contextSelector,
  manifestationToggle,
  workspaceState,
}: {
  organizationName?: string | null;
  status?: string;
  activeMode?: string | null;
  governancePosture?: string;
  quickActions?: React.ReactNode;
  contextSelector?: React.ReactNode;
  manifestationToggle?: React.ReactNode;
  workspaceState?: SomaWorkspaceState;
}) {
  const assistantName = useCortexStore((s) => s.assistantName) || "Soma";
  const reachability = useCortexStore(selectCoreReachability);
  const setStatusDrawerOpen = useCortexStore((s) => s.setStatusDrawerOpen);
  const [statusOpen, setStatusOpen] = useState(false);
  const statusRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!statusOpen) return;
    const onPointerDown = (event: MouseEvent) => {
      if (statusRef.current && !statusRef.current.contains(event.target as Node)) {
        setStatusOpen(false);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setStatusOpen(false);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [statusOpen]);

  const coreDown = reachability === "unreachable";
  const isIntentFormation = workspaceState === "intent_formation";
  const statusLabel = status ?? STATUS_COPY[reachability];
  const posture = reachability === "online" ? governancePosture : POSTURE_COPY[reachability];
  const dotClass =
    reachability === "online"
      ? "bg-cortex-success"
      : reachability === "degraded"
        ? "bg-cortex-warning"
        : reachability === "unreachable"
          ? "bg-cortex-danger"
          : "bg-cortex-text-muted";

  return (
    <header
      className={`flex flex-col gap-3 px-4 sm:px-5 ${
        isIntentFormation ? "py-2" : "border-b border-cortex-border/70 py-3.5"
      }`}
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex min-w-0 flex-wrap items-center gap-2.5">
          {!isIntentFormation ? (
            <div className="inline-flex items-center gap-1.5 rounded-full border border-cortex-primary/25 bg-cortex-primary/10 px-2.5 py-1 text-[11px] font-mono uppercase tracking-[0.18em] text-cortex-primary">
              <Sparkles className="h-3 w-3" />
              {assistantName}
            </div>
          ) : null}

          {contextSelector}

          {!isIntentFormation ? (
            <h1 className="truncate text-base font-semibold tracking-tight text-cortex-text-main sm:text-lg">
              What do you want to accomplish?
            </h1>
          ) : null}

          {workspaceState && workspaceState !== "intent_formation" ? (
            <span
              data-testid="soma-workspace-state-badge"
              className="hidden rounded-full border border-cortex-border bg-cortex-bg px-2.5 py-0.5 text-[11px] text-cortex-text-muted sm:inline-flex"
            >
              {WORKSPACE_STATE_LABEL[workspaceState]}
            </span>
          ) : null}
        </div>

        <div className="flex items-center gap-2">
          {manifestationToggle}

          <div ref={statusRef} className="relative" data-testid="soma-header-status" data-reachability={reachability}>
            <button
              type="button"
              data-testid="soma-operational-status-toggle"
              aria-expanded={statusOpen}
              onClick={() => setStatusOpen((prev) => !prev)}
              className={`inline-flex items-center gap-2 rounded-full border px-3 py-1.5 text-xs font-medium transition-colors ${
                coreDown
                  ? "border-cortex-danger/45 bg-cortex-danger/10 text-cortex-danger"
                  : "border-cortex-border/80 bg-cortex-bg/80 text-cortex-text-muted hover:border-cortex-primary/35 hover:text-cortex-text-main"
              }`}
            >
              <span className={`h-2 w-2 rounded-full ${dotClass}`} />
              <span>{statusLabel}</span>
              <ChevronDown className={`h-3.5 w-3.5 transition-transform ${statusOpen ? "rotate-180" : ""}`} />
            </button>

            {statusOpen ? (
              <div
                data-testid="soma-operational-status-popover"
                className="absolute right-0 top-full z-40 mt-2 w-80 rounded-2xl border border-cortex-border bg-cortex-surface p-4 text-xs shadow-xl"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-mono text-[10px] uppercase tracking-[0.18em] text-cortex-text-muted">
                    Operational status
                  </span>
                  <span className={`inline-flex items-center gap-1.5 font-medium ${coreDown ? "text-cortex-danger" : "text-cortex-text-main"}`}>
                    <span className={`h-2 w-2 rounded-full ${dotClass}`} />
                    {statusLabel}
                  </span>
                </div>
                <p className="mt-2.5 flex items-start gap-2 leading-5 text-cortex-text-muted">
                  <ShieldCheck className={`mt-0.5 h-4 w-4 flex-shrink-0 ${reachability === "online" ? "text-cortex-primary" : "text-cortex-text-muted"}`} />
                  <span>{posture}</span>
                </p>
                {organizationName ? (
                  <p className="mt-2 text-cortex-text-muted">
                    Context: <span className="font-medium text-cortex-text-main">{organizationName}</span>
                  </p>
                ) : null}
                {activeMode ? (
                  <p className="mt-1 text-cortex-text-muted">
                    Active scope: <span className="font-medium text-cortex-text-main">{activeMode}</span>
                  </p>
                ) : null}
                {coreDown ? (
                  <p className="mt-2 rounded-xl border border-cortex-danger/30 bg-cortex-danger/10 px-2.5 py-2 text-cortex-danger">
                    {CORE_RECOVERY_HINT}
                  </p>
                ) : null}
                <button
                  type="button"
                  onClick={() => {
                    setStatusOpen(false);
                    setStatusDrawerOpen?.(true);
                  }}
                  className="mt-3 inline-flex w-full items-center justify-center gap-1.5 rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 font-medium text-cortex-text-main transition-colors hover:border-cortex-primary/40 hover:text-cortex-primary"
                >
                  <Activity className="h-3.5 w-3.5" />
                  Open service diagnostics
                </button>
              </div>
            ) : null}
          </div>
        </div>
      </div>

      {quickActions ? (
        <div className="flex flex-wrap items-center gap-2">{quickActions}</div>
      ) : null}
    </header>
  );
}
