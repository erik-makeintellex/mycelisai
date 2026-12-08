"use client";

import { useState } from "react";
import Link from "next/link";
import { AlertTriangle, ChevronDown, ChevronRight, ExternalLink, Sparkles } from "lucide-react";
import type { ChatMessage } from "@/store/useCortexStore";
import { deriveSomaCausalPhase } from "./SomaCausalSummary";
import { humanizeManifestationLabel } from "./workspaceState";

export function SomaInlineActivity({
  messages,
  teams = ["Soma"],
}: {
  messages: ChatMessage[];
  teams?: string[];
}) {
  const [expanded, setExpanded] = useState(false);
  const { phase, user, reply } = deriveSomaCausalPhase(messages);

  if (phase === "idle") {
    return null;
  }

  const failed = phase === "failed";
  const runId = reply?.run_id || reply?.delivery_package?.run_id || reply?.execution_summary?.run_id;
  const action = user?.content?.replace(/^\[BROADCAST\]\s*/i, "").trim() || "—";

  const summaryLine =
    phase === "pending"
      ? "Working through your intent…"
      : failed
        ? "Blocked — inspect details to recover"
        : reply?.delivery_package || reply?.execution_summary
          ? "Deliverable package verified"
          : reply?.proposal
            ? reply.proposal_status === "executed"
              ? "Approved plan executed"
              : "Proposal ready for your decision"
            : reply?.consultations?.length
              ? `Consulted ${reply.consultations.map((c) => humanizeManifestationLabel(c.member)).join(", ")}`
              : `Handled directly by ${teams.map(humanizeManifestationLabel).join(", ")}`;

  const produced = reply?.artifacts?.length
    ? reply.artifacts.map((a) => a.title || a.type || "artifact").join(", ")
    : reply?.delivery_package?.title || "Response in conversation";

  return (
    <div
      data-testid="soma-contextual-activity"
      data-phase={phase}
      className={`mx-auto mt-1 max-w-3xl rounded-xl border px-3 py-2 text-xs transition-colors ${
        failed
          ? "border-cortex-danger/35 bg-cortex-danger/10 text-cortex-danger"
          : "border-cortex-border/70 bg-cortex-surface/50 text-cortex-text-muted"
      }`}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <button
          type="button"
          data-testid="soma-contextual-activity-toggle"
          aria-expanded={expanded}
          onClick={() => setExpanded((prev) => !prev)}
          className="inline-flex items-center gap-1.5 text-left font-medium transition-colors hover:text-cortex-text-main"
        >
          {failed ? (
            <AlertTriangle className="h-3.5 w-3.5 text-cortex-danger" />
          ) : (
            <Sparkles className="h-3.5 w-3.5 text-cortex-primary" />
          )}
          <span className={failed ? "text-cortex-danger" : "text-cortex-text-main"}>{summaryLine}</span>
          {expanded ? <ChevronDown className="h-3.5 w-3.5" /> : <ChevronRight className="h-3.5 w-3.5" />}
        </button>

        {runId ? (
          <Link
            href={`/runs/${runId}`}
            data-testid="soma-contextual-run-link"
            className="inline-flex items-center gap-1 font-mono text-[11px] text-cortex-primary hover:underline"
          >
            Inspect run
            <ExternalLink className="h-3 w-3" />
          </Link>
        ) : null}
      </div>

      {expanded ? (
        <div
          data-testid="soma-contextual-activity-details"
          className="mt-2.5 grid gap-2 border-t border-cortex-border/60 pt-2.5 sm:grid-cols-3"
        >
          <div>
            <p className="text-[10px] font-mono uppercase tracking-[0.14em] text-cortex-text-muted">Intent</p>
            <p className="mt-0.5 line-clamp-2 text-xs text-cortex-text-main">{action}</p>
          </div>
          <div>
            <p className="text-[10px] font-mono uppercase tracking-[0.14em] text-cortex-text-muted">Coordinated</p>
            <p className="mt-0.5 text-xs text-cortex-text-main">{teams.map(humanizeManifestationLabel).join(", ")}</p>
          </div>
          <div>
            <p className="text-[10px] font-mono uppercase tracking-[0.14em] text-cortex-text-muted">Outcome</p>
            <p className="mt-0.5 line-clamp-2 text-xs text-cortex-text-main">
              {failed ? reply?.content || "Request did not complete" : produced}
            </p>
          </div>
        </div>
      ) : null}
    </div>
  );
}
